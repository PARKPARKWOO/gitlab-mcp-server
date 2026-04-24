package server

import "fmt"

// authGuide는 사용자가 MCP에 처음 붙을 때 토큰이 없거나 잘못됐을 때
// 에러 응답 본문에 함께 실어 보내는 온보딩 가이드다.
func authGuide(gitlabURL, docsURL string) string {
	tokensURL := gitlabURL + "/-/user_settings/personal_access_tokens"
	extra := ""
	if docsURL != "" {
		extra = fmt.Sprintf("\n추가 문서: %s", docsURL)
	}
	return fmt.Sprintf(`GitLab MCP 인증이 필요합니다.

1단계. Personal Access Token 발급
  %s
  - Scope: api (쓰기 포함) 또는 read_api (조회 전용)
  - 만료일: 90일 권장

2단계. Claude Code에 등록
  claude mcp add --transport http gitlab \
    <이 서버의 URL>/mcp \
    --header "Authorization: Bearer <발급한 PAT>"

3단계. 확인
  claude mcp list

토큰이 만료되었거나 scope 가 부족하면 같은 메시지가 다시 나옵니다.%s`, tokensURL, extra)
}
