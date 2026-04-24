package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/auth"
	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

// Register 는 모든 MCP 도구를 서버에 등록한다.
func Register(s *server.MCPServer, gl *gitlab.Client) {
	r := &registrar{gl: gl}
	r.registerWhoami(s)
	r.registerProjects(s)
	r.registerIssues(s)
	r.registerMergeRequests(s)
	r.registerFiles(s)
	r.registerPipelines(s)
	r.registerNotes(s)
	r.registerSearch(s)
}

type registrar struct {
	gl *gitlab.Client
}

// token 은 요청 컨텍스트에서 사용자 PAT 을 꺼낸다. 없으면 툴 에러.
func token(ctx context.Context) (string, error) {
	t, ok := auth.TokenFromContext(ctx)
	if !ok {
		return "", errors.New("missing GitLab Personal Access Token (set Authorization: Bearer <PAT>)")
	}
	return t, nil
}

// jsonResult 는 구조체를 MCP 결과(JSON 텍스트)로 만든다.
func jsonResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultErrorf("encode result: %v", err), nil
	}
	return mcp.NewToolResultText(string(b)), nil
}

// gitlabError 는 *gitlab.Error 를 사용자 친화적인 MCP 에러로 변환한다.
func gitlabError(err error) *mcp.CallToolResult {
	var ge *gitlab.Error
	if errors.As(err, &ge) {
		switch {
		case ge.IsUnauthorized():
			return mcp.NewToolResultError("GitLab 401: 토큰이 잘못되었거나 만료되었습니다. 재발급 후 Claude Code 에 재등록하세요.")
		case ge.IsForbidden():
			return mcp.NewToolResultError("GitLab 403: 토큰 scope 또는 리소스 권한이 부족합니다. 대부분 `api` scope 필요.")
		case ge.IsNotFound():
			return mcp.NewToolResultErrorf("GitLab 404: 리소스를 찾을 수 없습니다 (%s)", ge.Message)
		default:
			return mcp.NewToolResultErrorf("GitLab %d: %s", ge.StatusCode, ge.Message)
		}
	}
	return mcp.NewToolResultErrorf("%v", err)
}

// requireString 은 MCP 인자에서 필수 문자열을 꺼낸다.
func requireString(req mcp.CallToolRequest, key string) (string, error) {
	v, err := req.RequireString(key)
	if err != nil {
		return "", fmt.Errorf("missing required arg %q: %w", key, err)
	}
	return v, nil
}
