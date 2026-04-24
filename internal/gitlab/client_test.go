package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// fakeGitLab 는 테스트용 GitLab API 스텁이다.
// 핸들러는 path → response 맵으로 주입.
type fakeGitLab struct {
	t      *testing.T
	token  string
	routes map[string]http.HandlerFunc
}

func newFakeGitLab(t *testing.T, token string) *fakeGitLab {
	return &fakeGitLab{t: t, token: token, routes: map[string]http.HandlerFunc{}}
}

func (f *fakeGitLab) on(method, path string, h http.HandlerFunc) {
	f.routes[method+" "+path] = h
}

func (f *fakeGitLab) server() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+f.token {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"invalid token"}`))
			return
		}
		key := r.Method + " " + r.URL.Path
		h, ok := f.routes[key]
		if !ok {
			f.t.Logf("unexpected request: %s", key)
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"route not found"}`))
			return
		}
		h(w, r)
	}))
}

func TestClient_Do_Success(t *testing.T) {
	fake := newFakeGitLab(t, "glpat-abc")
	fake.on("GET", "/api/v4/user", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(User{ID: 1, Username: "alice"})
	})
	srv := fake.server()
	defer srv.Close()

	cl := New(srv.URL)
	var u User
	if err := cl.Do(context.Background(), "glpat-abc", "GET", "/user", nil, nil, &u); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if u.Username != "alice" {
		t.Fatalf("got username %q", u.Username)
	}
}

func TestClient_Do_Unauthorized(t *testing.T) {
	fake := newFakeGitLab(t, "real-token")
	srv := fake.server()
	defer srv.Close()

	cl := New(srv.URL)
	err := cl.Do(context.Background(), "wrong-token", "GET", "/user", nil, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var ge *Error
	if !errors.As(err, &ge) {
		t.Fatalf("expected *Error, got %T", err)
	}
	if !ge.IsUnauthorized() {
		t.Fatalf("expected unauthorized, got %d", ge.StatusCode)
	}
	if !strings.Contains(ge.Message, "invalid token") {
		t.Fatalf("unexpected message: %q", ge.Message)
	}
}

func TestClient_Do_Query(t *testing.T) {
	fake := newFakeGitLab(t, "tok")
	fake.on("GET", "/api/v4/projects/1/issues", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != "opened" {
			t.Errorf("missing state param: %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode([]Issue{{IID: 1, Title: "hi"}})
	})
	srv := fake.server()
	defer srv.Close()

	cl := New(srv.URL)
	q := url.Values{"state": []string{"opened"}}
	var issues []Issue
	if err := cl.Do(context.Background(), "tok", "GET", "/projects/1/issues", q, nil, &issues); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if len(issues) != 1 || issues[0].Title != "hi" {
		t.Fatalf("unexpected: %+v", issues)
	}
}

func TestClient_Do_MissingToken(t *testing.T) {
	cl := New("http://unused")
	if err := cl.Do(context.Background(), "", "GET", "/user", nil, nil, nil); err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestNewWithOptions_InvalidCA(t *testing.T) {
	_, err := NewWithOptions("https://unused", Options{CACertFile: "/no/such/file"})
	if err == nil {
		t.Fatal("expected error for missing CA file")
	}
}

func TestNewWithOptions_BadPEM(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "bad*.pem")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("not a pem")
	_ = f.Close()

	_, err = NewWithOptions("https://unused", Options{CACertFile: f.Name()})
	if err == nil {
		t.Fatal("expected error for invalid PEM")
	}
}

func TestEncodeProjectID(t *testing.T) {
	cases := map[string]string{
		"1":              "1",
		"group/proj":     "group%2Fproj",
		"group/sub/proj": "group%2Fsub%2Fproj",
	}
	for in, want := range cases {
		if got := EncodeProjectID(in); got != want {
			t.Errorf("EncodeProjectID(%q) = %q, want %q", in, got, want)
		}
	}
}
