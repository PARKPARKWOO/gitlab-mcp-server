package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/auth"
	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/config"
	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/resources"
	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/tools"
)

type Server struct {
	cfg      *config.Config
	mux      *http.ServeMux
	mcpHTTP  *mcpserver.StreamableHTTPServer
	gitlabCl *gitlab.Client
}

func New(cfg *config.Config) (*Server, error) {
	glc, err := gitlab.NewWithOptions(cfg.GitLabURL, gitlab.Options{
		CACertFile:         cfg.CACertFile,
		InsecureSkipVerify: cfg.InsecureSkipVerify,
	})
	if err != nil {
		return nil, fmt.Errorf("init gitlab client: %w", err)
	}
	if cfg.InsecureSkipVerify {
		slog.Warn("GITLAB_INSECURE_SKIP_VERIFY is enabled — do not use in production")
	}

	mcp := mcpserver.NewMCPServer(
		"gitlab-mcp-server",
		"dev",
		mcpserver.WithToolCapabilities(false),
		mcpserver.WithResourceCapabilities(false, false),
		mcpserver.WithRecovery(),
	)

	tools.Register(mcp, glc)
	resources.Register(mcp, cfg.GitLabURL)

	streamable := mcpserver.NewStreamableHTTPServer(
		mcp,
		mcpserver.WithEndpointPath("/mcp"),
		mcpserver.WithStateLess(true),
		mcpserver.WithHTTPContextFunc(func(ctx context.Context, r *http.Request) context.Context {
			if token, ok := auth.Extract(r); ok {
				return auth.WithToken(ctx, token)
			}
			return ctx
		}),
	)

	s := &Server{
		cfg:      cfg,
		mux:      http.NewServeMux(),
		mcpHTTP:  streamable,
		gitlabCl: glc,
	}
	s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.health)
	s.mux.HandleFunc("GET /ready", s.ready)

	// 요청 파이프라인: accessLog -> auth -> rateLimit -> MCP
	// accessLog 를 가장 바깥에 둬서 401/429 도 로그로 남긴다.
	var mcpHandler http.Handler = s.mcpHTTP
	mcpHandler = rateLimitMiddleware(s.cfg.RateLimit, s.cfg.RateLimitWindow, mcpHandler)
	mcpHandler = s.authMiddleware(mcpHandler)
	mcpHandler = accessLogMiddleware(mcpHandler)
	s.mux.Handle("/mcp", mcpHandler)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// authMiddleware 는 /mcp 로 들어오는 요청에 Bearer 토큰이 있는지 검사한다.
// 없으면 MCP 핸들러에 도달하기 전에 온보딩 가이드와 함께 401 을 반환.
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.Extract(r); !ok {
			writeAuthGuide(w, s.cfg.GitLabURL, s.cfg.DocsURL)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func writeAuthGuide(w http.ResponseWriter, gitlabURL, docsURL string) {
	guide := authGuide(gitlabURL, docsURL)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("WWW-Authenticate", `Bearer realm="gitlab-mcp-server"`)
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "missing_or_invalid_token",
		"guide": guide,
	})
}
