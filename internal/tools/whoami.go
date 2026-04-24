package tools

import (
	"context"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/gitlab"
)

func (r *registrar) registerWhoami(s *server.MCPServer) {
	tool := mcp.NewTool("whoami",
		mcp.WithDescription(
			"현재 사용자의 GitLab Personal Access Token 정보를 반환합니다. "+
				"소유자/scope/만료일을 표시하고, 만료가 임박하면 경고합니다. "+
				"연결이 정상인지 빠르게 확인할 때 사용하세요."),
	)

	s.AddTool(tool, func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tok, err := token(ctx)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("no token", err), nil
		}

		var user gitlab.User
		if err := r.gl.Do(ctx, tok, "GET", "/user", nil, nil, &user); err != nil {
			return gitlabError(err), nil
		}

		// PAT 자체 정보는 GitLab 15.5+ 의 self 엔드포인트에서만 얻을 수 있다.
		// 실패해도 whoami 자체는 성공시킨다.
		var pat gitlab.PersonalAccessToken
		patErr := r.gl.Do(ctx, tok, "GET", "/personal_access_tokens/self", nil, nil, &pat)

		type response struct {
			User           gitlab.User `json:"user"`
			Scopes         []string    `json:"scopes,omitempty"`
			TokenName      string      `json:"token_name,omitempty"`
			ExpiresAt      string      `json:"expires_at,omitempty"`
			DaysUntilExpiry *int       `json:"days_until_expiry,omitempty"`
			Warning        string      `json:"warning,omitempty"`
			Note           string      `json:"note,omitempty"`
		}

		res := response{User: user}
		if patErr == nil {
			res.Scopes = pat.Scopes
			res.TokenName = pat.Name
			if pat.ExpiresAt != nil {
				res.ExpiresAt = pat.ExpiresAt.Format("2006-01-02")
				days := int(time.Until(*pat.ExpiresAt).Hours() / 24)
				res.DaysUntilExpiry = &days
				switch {
				case days < 0:
					res.Warning = "토큰이 만료되었습니다. 즉시 재발급하세요."
				case days <= 7:
					res.Warning = "토큰 만료까지 7일 이내. 곧 재발급이 필요합니다."
				}
			}
		} else {
			res.Note = "토큰 scope 정보는 GitLab 15.5+ 에서만 조회 가능합니다."
		}

		return jsonResult(res)
	})
}
