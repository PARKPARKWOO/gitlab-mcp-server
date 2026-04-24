package tools

import (
	"context"
	"net/url"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerPipelines(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("list_pipelines",
			mcp.WithDescription("프로젝트의 CI/CD 파이프라인 목록을 조회합니다."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithString("ref", mcp.Description("브랜치/태그로 필터")),
			mcp.WithString("status", mcp.Description("running | pending | success | failed | canceled | skipped")),
			mcp.WithNumber("per_page"),
			mcp.WithNumber("page"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			tok, err := token(ctx)
			if err != nil {
				return mcp.NewToolResultErrorFromErr("no token", err), nil
			}
			proj, err := requireString(req, "project")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			q := url.Values{}
			if v := req.GetString("ref", ""); v != "" {
				q.Set("ref", v)
			}
			if v := req.GetString("status", ""); v != "" {
				q.Set("status", v)
			}
			if v := req.GetInt("per_page", 20); v > 0 {
				q.Set("per_page", strconv.Itoa(v))
			}
			if v := req.GetInt("page", 0); v > 0 {
				q.Set("page", strconv.Itoa(v))
			}

			var pipelines []gitlab.Pipeline
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/pipelines"
			if err := r.gl.Do(ctx, tok, "GET", path, q, nil, &pipelines); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(pipelines)
		},
	)

	s.AddTool(
		mcp.NewTool("get_pipeline",
			mcp.WithDescription("파이프라인 상세 정보를 조회합니다."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithNumber("id", mcp.Required(), mcp.Description("파이프라인 ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			tok, err := token(ctx)
			if err != nil {
				return mcp.NewToolResultErrorFromErr("no token", err), nil
			}
			proj, err := requireString(req, "project")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			var p gitlab.Pipeline
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/pipelines/" + strconv.Itoa(id)
			if err := r.gl.Do(ctx, tok, "GET", path, nil, nil, &p); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(p)
		},
	)

	s.AddTool(
		mcp.NewTool("retry_pipeline",
			mcp.WithDescription("실패했거나 취소된 파이프라인을 재시도합니다. `api` scope 필요."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithNumber("id", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			tok, err := token(ctx)
			if err != nil {
				return mcp.NewToolResultErrorFromErr("no token", err), nil
			}
			proj, err := requireString(req, "project")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}
			id, err := req.RequireInt("id")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			var p gitlab.Pipeline
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/pipelines/" + strconv.Itoa(id) + "/retry"
			if err := r.gl.Do(ctx, tok, "POST", path, nil, nil, &p); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(p)
		},
	)
}
