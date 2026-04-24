package auth

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestExtract(t *testing.T) {
	cases := []struct {
		name   string
		header string
		want   string
		ok     bool
	}{
		{"empty", "", "", false},
		{"no bearer", "Token foo", "", false},
		{"bearer only", "Bearer ", "", false},
		{"bearer with token", "Bearer glpat-abc123", "glpat-abc123", true},
		{"bearer with trailing spaces", "Bearer   glpat-abc  ", "glpat-abc", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/mcp", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			got, ok := Extract(req)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("Extract(%q) = (%q,%v), want (%q,%v)", tc.header, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestTokenRoundTrip(t *testing.T) {
	ctx := WithToken(context.Background(), "glpat-xyz")
	got, ok := TokenFromContext(ctx)
	if !ok || got != "glpat-xyz" {
		t.Fatalf("TokenFromContext = (%q,%v), want (glpat-xyz,true)", got, ok)
	}

	if _, ok := TokenFromContext(context.Background()); ok {
		t.Fatal("empty context should not have token")
	}
}
