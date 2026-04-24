package tools

import (
	"context"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerNotes(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("create_note",
			mcp.WithDescription("이슈 또는 MR 에 댓글(note)을 작성합니다. `api` scope 필요."),
			mcp.WithString("project", mcp.Required()),
			mcp.WithString("target", mcp.Required(),
				mcp.Description("대상 종류: issue | merge_request"),
				mcp.Enum("issue", "merge_request")),
			mcp.WithNumber("iid", mcp.Required(), mcp.Description("이슈/MR 의 IID")),
			mcp.WithString("body", mcp.Required(), mcp.Description("댓글 본문 (마크다운)")),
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
			target, err := requireString(req, "target")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}
			iid, err := req.RequireInt("iid")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}
			body, err := requireString(req, "body")
			if err != nil {
				return mcp.NewToolResultErrorFromErr("bad args", err), nil
			}

			var sub string
			switch target {
			case "issue":
				sub = "issues"
			case "merge_request":
				sub = "merge_requests"
			default:
				return mcp.NewToolResultErrorf("target must be 'issue' or 'merge_request', got %q", target), nil
			}

			path := "/projects/" + gitlab.EncodeProjectID(proj) + "/" + sub + "/" +
				strconv.Itoa(iid) + "/notes"

			var note gitlab.Note
			if err := r.gl.Do(ctx, tok, "POST", path, nil, map[string]any{"body": body}, &note); err != nil {
				return gitlabError(err), nil
			}
			return jsonResult(note)
		},
	)
}
