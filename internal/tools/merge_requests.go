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

func (r *registrar) registerMergeRequests(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("list_merge_requests",
			mcp.WithDescription("프로젝트의 MR 목록을 조회합니다."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithString("state", mcp.Description("opened | closed | merged | all (기본 opened)")),
			mcp.WithString("labels"),
			mcp.WithString("search"),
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

			var mrs []gitlab.MergeRequest
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/merge_requests"
			if err := r.gl.Do(ctx, tok, "GET", path, q, nil, &mrs); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(mrs)
		},
	)

	s.AddTool(
		mcp.NewTool("get_merge_request",
			mcp.WithDescription("MR 상세 정보를 조회합니다."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithNumber("iid", mcp.Required(), mcp.Description("MR IID")),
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

			var mr gitlab.MergeRequest
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/merge_requests/" + strconv.Itoa(iid)
			if err := r.gl.Do(ctx, tok, "GET", path, nil, nil, &mr); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(mr)
		},
	)

	s.AddTool(
		mcp.NewTool("get_merge_request_diffs",
			mcp.WithDescription("MR 의 파일 변경/diff 를 조회합니다."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithNumber("iid", mcp.Required()),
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

			// /merge_requests/:iid/diffs 는 GitLab 15.7+, 이전 버전은 changes 엔드포인트 사용.
			// 호환을 위해 changes 를 기본으로 쓴다.
			path := "/projects/" + gitlab.EncodeProjectID(proj) +
				"/merge_requests/" + strconv.Itoa(iid) + "/changes"

			var resp struct {
				Changes []gitlab.MergeRequestDiff `json:"changes"`
			}
			if err := r.gl.Do(ctx, tok, "GET", path, nil, nil, &resp); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(resp.Changes)
		},
	)

	s.AddTool(
		mcp.NewTool("create_merge_request",
			mcp.WithDescription("새 MR 을 생성합니다. `api` scope 필요."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithString("source_branch", mcp.Required()),
			mcp.WithString("target_branch", mcp.Required()),
			mcp.WithString("title", mcp.Required()),
			mcp.WithString("description"),
			mcp.WithString("labels"),
			mcp.WithBoolean("draft", mcp.Description("true 면 Draft 로 생성")),
			mcp.WithBoolean("remove_source_branch", mcp.Description("머지 후 source 브랜치 삭제")),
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
			src, err := requireString(req, "source_branch")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}
			tgt, err := requireString(req, "target_branch")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}
			title, err := requireString(req, "title")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			if req.GetBool("draft", false) && !strings.HasPrefix(title, "Draft:") {
				title = "Draft: " + title
			}

			body := map[string]any{
				"source_branch": src,
				"target_branch": tgt,
				"title":         title,
			}
			if v := req.GetString("description", ""); v != "" {
				body["description"] = v
			}
			if v := req.GetString("labels", ""); v != "" {
				body["labels"] = v
			}
			if req.GetBool("remove_source_branch", false) {
				body["remove_source_branch"] = true
			}

			var mr gitlab.MergeRequest
			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/merge_requests"
			if err := r.gl.Do(ctx, tok, "POST", path, nil, body, &mr); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(mr)
		},
	)
}
