package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/auth"
	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

// newTestMCP 는 tools 패키지 전체를 등록한 MCP 서버 + fake GitLab 를 띄운다.
func newTestMCP(t *testing.T) (*mcpserver.MCPServer, *httptest.Server, *fakeRoutes) {
	t.Helper()
	routes := &fakeRoutes{m: map[string]http.HandlerFunc{}}
	gl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"unauthorized"}`))
			return
		}
		// RawPath 가 비어있으면 Path 로 폴백. `group%2Fproj` 같은 인코딩된 경로를 그대로 비교.
		rawPath := r.URL.EscapedPath()
		h, ok := routes.m[r.Method+" "+rawPath]
		if !ok {
			t.Logf("unexpected request to %s %s", r.Method, rawPath)
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
			return
		}
		h(w, r)
	}))
	t.Cleanup(gl.Close)

	cl := gitlab.New(gl.URL)
	s := mcpserver.NewMCPServer("test", "dev")
	Register(s, cl)
	return s, gl, routes
}

type fakeRoutes struct {
	m map[string]http.HandlerFunc
}

func (f *fakeRoutes) on(method, path string, h http.HandlerFunc) {
	f.m[method+" "+path] = h
}

// callTool 은 MCP 서버에 실제 CallTool 요청을 보내서 결과를 돌려준다.
func callTool(t *testing.T, s *mcpserver.MCPServer, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	ctx := auth.WithToken(context.Background(), "test-token")

	req := mcp.CallToolRequest{}
	req.Params.Name = name
	req.Params.Arguments = args

	tool := s.GetTool(name)
	if tool == nil {
		t.Fatalf("tool %q not registered", name)
	}
	res, err := tool.Handler(ctx, req)
	if err != nil {
		t.Fatalf("tool %q returned err: %v", name, err)
	}
	return res
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("empty result content")
	}
	tc, ok := res.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] not TextContent: %T", res.Content[0])
	}
	return tc.Text
}

func TestWhoami(t *testing.T) {
	s, _, routes := newTestMCP(t)
	routes.on("GET", "/api/v4/user", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(gitlab.User{ID: 42, Username: "alice", Name: "Alice"})
	})
	// PAT self 는 404 로 두어 "note" 분기 동작 확인
	routes.on("GET", "/api/v4/personal_access_tokens/self", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"not found"}`))
	})

	res := callTool(t, s, "whoami", nil)
	if res.IsError {
		t.Fatalf("whoami returned error: %s", resultText(t, res))
	}
	txt := resultText(t, res)
	if !strings.Contains(txt, `"username": "alice"`) {
		t.Fatalf("missing username in result: %s", txt)
	}
	if !strings.Contains(txt, "GitLab 15.5+") {
		t.Fatalf("missing note about 15.5+: %s", txt)
	}
}

func TestListIssues(t *testing.T) {
	s, _, routes := newTestMCP(t)
	routes.on("GET", "/api/v4/projects/group%2Fproj/issues", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("state"); got != "opened" {
			t.Errorf("state = %q, want opened", got)
		}
		_ = json.NewEncoder(w).Encode([]gitlab.Issue{{IID: 1, Title: "bug"}})
	})

	res := callTool(t, s, "list_issues", map[string]any{"project": "group/proj"})
	if res.IsError {
		t.Fatalf("list_issues err: %s", resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), `"title": "bug"`) {
		t.Fatalf("unexpected: %s", resultText(t, res))
	}
}

func TestCreateIssue(t *testing.T) {
	s, _, routes := newTestMCP(t)
	routes.on("POST", "/api/v4/projects/1/issues", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["title"] != "hello" {
			t.Errorf("title = %v", body["title"])
		}
		_ = json.NewEncoder(w).Encode(gitlab.Issue{IID: 10, Title: "hello"})
	})

	res := callTool(t, s, "create_issue", map[string]any{
		"project": "1",
		"title":   "hello",
	})
	if res.IsError {
		t.Fatalf("create_issue err: %s", resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), `"iid": 10`) {
		t.Fatalf("unexpected: %s", resultText(t, res))
	}
}

func TestNoToken_ReturnsError(t *testing.T) {
	s, _, _ := newTestMCP(t)
	tool := s.GetTool("whoami")
	if tool == nil {
		t.Fatal("whoami not registered")
	}
	// 토큰이 없는 context
	res, err := tool.Handler(context.Background(), mcp.CallToolRequest{})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError=true without token")
	}
}
