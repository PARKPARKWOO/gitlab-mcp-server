package resources

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Register 는 MCP 리소스(설정/트러블슈팅 가이드)를 서버에 등록한다.
// 도구 호출이 실패했을 때 LLM 이 자동으로 이 리소스들을 읽어 사용자에게 안내하도록 유도한다.
func Register(s *server.MCPServer, gitlabURL string) {
	add := func(uri, name, description, body string) {
		s.AddResource(
			mcp.NewResource(uri, name,
				mcp.WithResourceDescription(description),
				mcp.WithMIMEType("text/markdown"),
			),
			func(_ context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
				return []mcp.ResourceContents{
					mcp.TextResourceContents{
						URI:      req.Params.URI,
						MIMEType: "text/markdown",
						Text:     body,
					},
				}, nil
			},
		)
	}

	add("gitlab://guide/setup",
		"GitLab MCP Setup Guide",
		"Personal Access Token 발급과 Claude Code 등록 절차.",
		setupGuide(gitlabURL),
	)
	add("gitlab://guide/scopes",
		"GitLab PAT Scope Guide",
		"작업별로 필요한 GitLab PAT scope 안내.",
		scopesGuide(),
	)
	add("gitlab://guide/troubleshoot",
		"GitLab MCP Troubleshooting",
		"자주 발생하는 인증/권한 오류와 대처 방법.",
		troubleshootGuide(),
	)
}

func setupGuide(gitlabURL string) string {
	tokensURL := gitlabURL + "/-/user_settings/personal_access_tokens"
	return fmt.Sprintf(`# GitLab MCP 셋업 가이드

## 1. Personal Access Token 발급
- 발급 페이지: %s
- **Scope**: `+"`api`"+` (쓰기 포함) 또는 `+"`read_api`"+` (조회 전용)
- 만료일 **90일** 권장

## 2. Claude Code 에 등록
`+"```bash"+`
claude mcp add --transport http gitlab \
  <이 서버의 URL>/mcp \
  --header "Authorization: Bearer <PAT>"
`+"```"+`

## 3. 확인
`+"```bash"+`
claude mcp list
`+"```"+`
- `+"`✓ Connected`"+` 이면 성공
- Claude Code 안에서 `+"`/mcp`"+` 로 도구 목록 확인

## 4. 유출 의심 시
1. GitLab Access Tokens 페이지에서 해당 토큰 **Revoke**
2. 새로 발급 후 재등록
3. 운영자에게 알림
`, tokensURL)
}

func scopesGuide() string {
	return `# GitLab PAT Scope 가이드

| Scope | 용도 | 이 MCP 에서 |
|-------|------|------------|
| ` + "`api`" + ` | 전체 API (읽기+쓰기) | 이슈/MR/댓글 생성 등 **쓰기 포함 전부** |
| ` + "`read_api`" + ` | 조회 전용 | 목록/상세 조회만 (기본 권장) |
| ` + "`read_repository`" + ` | 레포 파일 읽기 | ` + "`api`" + ` 있으면 불필요 |
| ` + "`write_repository`" + ` | 레포 쓰기(push 등) | MCP 에서는 **불필요** |

## 권장

- **대부분의 사용자**: ` + "`api`" + ` 하나
- **보수적으로 시작하고 싶은 사용자**: ` + "`read_api`" + ` → 필요 시 ` + "`api`" + `

## 쓰기 scope 없이 쓰기 도구를 호출하면?

GitLab 이 **403 Forbidden** 을 돌려주고, MCP 는 다음과 같이 안내합니다:

> GitLab 403: 토큰 scope 또는 리소스 권한이 부족합니다. 대부분 ` + "`api`" + ` scope 필요.

토큰을 ` + "`api`" + ` scope 로 재발급 후 Claude Code 에 재등록하세요.
`
}

func troubleshootGuide() string {
	return `# GitLab MCP 문제 해결

## 인증 오류

### ` + "`401 missing_or_invalid_token`" + `
- Authorization 헤더 누락
- ` + "`Bearer `" + ` prefix 누락
- 토큰 오타
→ ` + "`gitlab://guide/setup`" + ` 참고해 재등록

### ` + "`GitLab 401`" + ` (도구 호출 결과)
토큰이 GitLab 에서 더 이상 유효하지 않습니다. 만료/수동 revoke 가능성.
→ 새로 발급 + Claude Code 재등록

### ` + "`GitLab 403`" + `
토큰 scope 부족 또는 해당 프로젝트에 대한 권한 없음.
→ scope 부족이면 ` + "`api`" + ` 로 재발급, 권한이면 GitLab 관리자에게 문의

## 도구별

### ` + "`project not found`" + `
- 프로젝트 ID 오타, 또는 ` + "`namespace/project`" + ` 형식 확인
- 비공개 프로젝트인데 토큰 소유자가 멤버가 아닐 가능성

### ` + "`get_merge_request_diffs`" + ` 가 빈 배열
GitLab 15.7 미만 버전. ` + "`/changes`" + ` 엔드포인트 사용 중이며, 동일한 데이터가 반환되어야 함.
→ 여전히 비어있으면 MR 에 실제 변경이 없는지 확인

### 한글 검색이 안 됨
GitLab 검색 인덱싱 설정에 따라 달라집니다. Advanced Search (Elasticsearch) 가 꺼진 인스턴스에서는 기본 검색만 동작.

## 상태 확인

` + "```" + `
whoami
` + "```" + `
를 호출하면 현재 토큰 소유자/scope/만료일이 표시됩니다. 연결이 정상인지 빠르게 확인 가능.
`
}
