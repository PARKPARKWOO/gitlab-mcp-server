package tools

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerIssues(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("list_issues",
			mcp.WithDescription("프로젝트의 이슈 목록을 조회합니다."),
			mcp.WithString("project", mcp.Required(), mcp.Description("프로젝트 ID 또는 'namespace/project'")),
			mcp.WithString("state", mcp.Description("opened | closed | all (기본 opened)")),
			mcp.WithString("labels", mcp.Description("콤마로 구분된 라벨")),
			mcp.WithString("search", mcp.Description("제목/본문 검색어")),
			mcp.WithNumber("per_page", mcp.Description("페이지당 개수 (기본 20)")),
			mcp.WithNumber("page", mcp.Description("페이지 번호")),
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
			q.Set("state", req.GetString("state", "opened"))
			if v := req.GetString("labels", ""); v != "" {
				q.Set("labels", v)
			}
			if v := req.GetString("search", ""); v != "" {
				q.Set("search", v)
			}
			if v := req.GetInt("per_page", 20); v > 0 {
				q.Set("per_page", strconv.Itoa(v))
			}
			if v := req.GetInt("page", 0); v > 0 {
				q.Set("page", strconv.Itoa(v))
			}

			var issues []gitlab.Issue
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/issues"
			if err := r.gl.Do(ctx, tok, "GET", path, q, nil, &issues); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(issues)
		},
	)

	s.AddTool(
		mcp.NewTool("get_issue",
			mcp.WithDescription("이슈 상세 정보를 조회합니다."),
			mcp.WithString("project", mcp.Required(), mcp.Description("프로젝트 ID 또는 경로")),
			mcp.WithNumber("iid", mcp.Required(), mcp.Description("이슈 IID (프로젝트 내 번호)")),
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
			iid, err := req.RequireInt("iid")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			var issue gitlab.Issue
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/issues/" + strconv.Itoa(iid)
			if err := r.gl.Do(ctx, tok, "GET", path, nil, nil, &issue); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(issue)
		},
	)

	s.AddTool(
		mcp.NewTool("create_issue",
			mcp.WithDescription("새 이슈를 생성합니다. 쓰기 권한(`api` scope)이 필요합니다."),
			mcp.WithString("project", mcp.Required(), mcp.Description("프로젝트 ID 또는 경로")),
			mcp.WithString("title", mcp.Required(), mcp.Description("이슈 제목")),
			mcp.WithString("description", mcp.Description("이슈 본문 (마크다운)")),
			mcp.WithString("labels", mcp.Description("콤마로 구분된 라벨")),
			mcp.WithArray("assignee_ids",
				mcp.Description("할당할 사용자 ID 목록"),
				mcp.WithNumberItems(),
			),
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
			title, err := requireString(req, "title")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			body := map[string]any{"title": strings.TrimSpace(title)}
			if v := req.GetString("description", ""); v != "" {
				body["description"] = v
			}
			if v := req.GetString("labels", ""); v != "" {
				body["labels"] = v
			}
			if v := req.GetIntSlice("assignee_ids", nil); len(v) > 0 {
				body["assignee_ids"] = v
			}

			var issue gitlab.Issue
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/issues"
			if err := r.gl.Do(ctx, tok, "POST", path, nil, body, &issue); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(issue)
		},
	)
}
