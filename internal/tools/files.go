package tools

import (
	"context"
	"encoding/base64"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerFiles(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("get_file",
			mcp.WithDescription("레포지토리에서 파일 내용을 읽습니다."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithString("path", mcp.Required(), mcp.Description("파일 경로 (예: src/main.go)")),
			mcp.WithString("ref", mcp.Description("브랜치/태그/커밋 (기본: 기본 브랜치)")),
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
			path, err := requireString(req, "path")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			q := url.Values{}
			q.Set("ref", req.GetString("ref", "HEAD"))

			apiPath := "/projects/" + gitlab.EncodeProjectID(proj) +
				"/repository/files/" + url.PathEscape(path)

			var file gitlab.RepoFile
			if err := r.gl.Do(ctx, tok, "GET", apiPath, q, nil, &file); err != nil {
				return gitlabError(err), nil
			}

			// GitLab 은 기본 base64 인코딩으로 content 를 준다. 디코드해서 반환.
			if file.Encoding == "base64" {
				if decoded, err := base64.StdEncoding.DecodeString(file.Content); err == nil {
					file.Content = string(decoded)
					file.Encoding = "utf-8"
				}
			}
			return jsonResult(file)
		},
	)
}
