package tools

import (
	"context"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerSearch(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("search_code",
			mcp.WithDescription("프로젝트 범위 내 코드/파일 내용을 검색합니다 (GitLab REST search API)."),
			mcp.WithString("project", mcp.Required(), mcp.Description("프로젝트 ID 또는 경로")),
			mcp.WithString("query", mcp.Required(), mcp.Description("검색어")),
			mcp.WithString("ref", mcp.Description("브랜치/태그 (기본: 기본 브랜치)")),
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
			query, err := requireString(req, "query")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			q := url.Values{}
			q.Set("scope", "blobs")
			q.Set("search", query)
			if v := req.GetString("ref", ""); v != "" {
				q.Set("ref", v)
			}

			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/search"
			var blobs []gitlab.SearchBlob
			if err := r.gl.Do(ctx, tok, "GET", path, q, nil, &blobs); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(blobs)
		},
	)
}
