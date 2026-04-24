# Troubleshooting

## 연결 문제

### `Failed to connect`
- MCP 서버 URL/포트 확인
- 사내망이면 VPN/네트워크 접근 확인
- 프록시/방화벽 확인

### `certificate signed by unknown authority`
사내 CA 인증서가 신뢰 저장소에 없습니다.

- macOS: 인증서를 `Keychain Access` 의 `System` 에 추가 후 "Always Trust"
- Linux: `/usr/local/share/ca-certificates/` 에 `.crt` 배치 후 `sudo update-ca-certificates`

## 인증 문제

### `401 missing_or_invalid_token`
- Authorization 헤더 누락
- `Bearer ` prefix 누락 (공백 포함)
- 토큰 오타

응답 본문에 셋업 가이드가 포함되어 있으니 참고.

### `401 token_expired`
GitLab Access Tokens 에서 새로 발급 → Claude Code 재등록.

### `403 insufficient_scope`
토큰에 필요한 scope 가 없습니다. 대부분 `api` 가 필요합니다.

### `403 Forbidden` (특정 도구만)
GitLab 프로젝트/그룹에 대한 사용자 권한 부족. GitLab 에서 해당 리소스에 접근 가능한지 먼저 확인.

## 도구 문제

### `project not found`
- 프로젝트 ID 또는 `namespace/project` 경로 확인
- 해당 프로젝트가 비공개인데 토큰 소유자가 멤버가 아닐 가능성

### `semantic_code_search` 관련 도구가 안 보임
이 프로젝트는 GitLab Duo 의 `semantic_code_search` 를 지원하지 않습니다
(Premium/Ultimate + 18.5+ 필요). 대신 `search_code` (REST API 기반) 사용.

## 서버 운영자용

### 서버가 기동 안 됨
```bash
sudo journalctl -u gitlab-mcp-server -n 100
```
흔한 원인: `GITLAB_URL` 미설정, 8080 포트 사용 중, 권한 오류.

### 모든 요청이 401
서버→GitLab 통신이 막혀 있을 가능성. `curl -I $GITLAB_URL` 로 서버에서 GitLab 에 닿는지 확인.

### 응답이 느림
GitLab 쪽 latency 확인. 서버는 stateless 라 병목은 거의 대부분 GitLab API.
