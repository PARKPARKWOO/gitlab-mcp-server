# 사용자 셋업 가이드

gitlab-mcp-server 에 처음 연결하는 사용자를 위한 가이드입니다.

## 1. GitLab Personal Access Token 발급

1. GitLab 접속 → 우측 상단 아바타 → **Preferences**
2. 왼쪽 메뉴 **Access Tokens**
3. 또는 바로: `https://<GITLAB_HOST>/-/user_settings/personal_access_tokens`

### Scope 선택

| Scope | 필요한 작업 |
|-------|-----------|
| `api` | 이슈/MR 생성, 댓글 작성 등 **쓰기 포함** |
| `read_api` | 조회만 (이슈 목록, MR 정보, 파이프라인 상태 등) |

> 보수적으로 가려면 `read_api` 로 시작, 필요 시 `api` 로 바꾸세요.

만료일: **90일 권장** (너무 길면 유출 시 피해 큼).

발급 후 나오는 `glpat-...` 문자열을 **안전한 곳에 복사**해두세요 — 다시 볼 수 없습니다.

## 2. Claude Code 에 등록

CLI 방식 (추천):

```bash
claude mcp add --transport http gitlab \
  https://mcp.example.com/mcp \
  --header "Authorization: Bearer <PAT>"
```

JSON 방식 (`~/.claude.json` 직접 편집):

```json
{
  "mcpServers": {
    "gitlab": {
      "url": "https://mcp.example.com/mcp",
      "headers": {
        "Authorization": "Bearer glpat-xxxxxxxxxxxxxxxxxxxx"
      }
    }
  }
}
```

## 3. 연결 확인

```bash
claude mcp list
# gitlab: https://mcp.example.com/mcp (HTTP) - ✓ Connected
```

Claude Code 세션 안에서 `/mcp` 입력 시 사용 가능한 도구 목록이 보입니다.

## 4. 토큰 관리

### 만료 연장
기존 토큰은 수정 불가합니다. **새로 발급 → 재등록 → 기존 토큰 revoke** 순서.

### 재등록
```bash
claude mcp remove gitlab
claude mcp add --transport http gitlab https://mcp.example.com/mcp \
  --header "Authorization: Bearer <new PAT>"
```

### 유출 의심 시
1. GitLab Access Tokens 페이지에서 **Revoke**
2. 새로 발급 + 재등록
3. 운영자에게 알림

## Troubleshooting

| 증상 | 원인 / 해결 |
|------|------------|
| `✗ Failed to connect` | 서버 URL/포트 확인. 사내망인지 확인 |
| `401 missing_or_invalid_token` | PAT 누락 또는 오타. 응답 본문의 가이드 참고 |
| `403 insufficient_scope` | PAT scope 부족. `api` 로 재발급 |
| `401 token_expired` | 토큰 만료. 재발급 + 재등록 |
| 특정 도구만 실패 | 프로젝트/그룹 권한 부족일 수 있음. GitLab에서 해당 리소스 접근 권한 확인 |

더 자세한 것은 [TROUBLESHOOTING.md](./TROUBLESHOOTING.md).
