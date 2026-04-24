package tools

import (
	"context"
	"net/url"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerProjects(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("list_projects",
			mcp.WithDescription("현재 사용자가 접근 가능한 프로젝트를 나열합니다."),
			mcp.WithString("search", mcp.Description("이름으로 필터링")),
			mcp.WithBoolean("membership", mcp.Description("true 면 내가 속한 프로젝트만. 기본 true")),
			mcp.WithNumber("per_page", mcp.Description("페이지당 개수 (기본 20, 최대 100)")),
			mcp.WithNumber("page", mcp.Description("페이지 번호 (기본 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			tok, err := token(ctx)
			if err != nil {
				return mcp.NewToolResultErrorFromErr("no token", err), nil
			}

			q := url.Values{}
			if v := req.GetString("search", ""); v != "" {
				q.Set("search", v)
			}
			q.Set("membership", strconv.FormatBool(req.GetBool("membership", true)))
			if v := req.GetInt("per_page", 20); v > 0 {
				q.Set("per_page", strconv.Itoa(v))
			}
			if v := req.GetInt("page", 0); v > 0 {
				q.Set("page", strconv.Itoa(v))
			}

			var projects []gitlab.Project
			if err := r.gl.Do(ctx, tok, "GET", "/projects", q, nil, &projects); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(projects)
		},
	)

	s.AddTool(
		mcp.NewTool("get_project",
			mcp.WithDescription("프로젝트 상세 정보를 조회합니다."),
			mcp.WithString("project", mcp.Required(),
				mcp.Description("프로젝트 ID(숫자) 또는 'namespace/project' 경로")),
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

			var p gitlab.Project
			if err := r.gl.Do(ctx, tok, "GET", "/projects/"+gitlab.EncodeProjectID(proj), nil, nil, &p); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(p)
		},
	)
}
