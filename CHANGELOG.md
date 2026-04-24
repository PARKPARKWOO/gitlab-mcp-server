# Changelog

All notable changes to this project will be documented in this file.

본 프로젝트는 [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) 포맷과
[Semantic Versioning](https://semver.org/) 을 따릅니다.

## [Unreleased]

### Added (second commit)
- **TLS 옵션**: `GITLAB_CA_CERT` (사내 CA PEM), `GITLAB_INSECURE_SKIP_VERIFY` (개발 전용)
- `.dockerignore` — 이미지 빌드 컨텍스트 최소화
- `.golangci.yml` — errcheck/gosec/revive 등 린터 구성
- `.github/dependabot.yml` — Go/GitHub Actions/Docker 주간 업데이트

### Added
- 프로젝트 스캐폴딩, Go 1.23, MIT 라이선스
- HTTP 서버 (`/health`, `/ready`, `/mcp`)
- 토큰 누락 시 한글 온보딩 가이드를 401 본문으로 반환
- 구조화 로깅 + Authorization 헤더 마스킹
- MCP Streamable HTTP 전송 (`mark3labs/mcp-go` v0.48.0, stateless)
- GitLab REST API 클라이언트 (요청마다 사용자 PAT 주입)
- 도구: `whoami`, `list_projects`, `get_project`,
  `list_issues`, `get_issue`, `create_issue`,
  `list_merge_requests`, `get_merge_request`, `get_merge_request_diffs`,
  `create_merge_request`, `get_file`, `search_code`,
  `list_pipelines`, `get_pipeline`, `retry_pipeline`, `create_note`
- MCP 리소스: `gitlab://guide/setup`, `gitlab://guide/scopes`, `gitlab://guide/troubleshoot`
- 토큰별 rate limit 미들웨어 (`RATE_LIMIT`, `RATE_LIMIT_WINDOW` 환경변수)
- 요청별 구조화 로그 (user_key 해시, status, duration)
- 단위 테스트: auth / gitlab client / server / tools
- Dockerfile (distroless), systemd unit, Caddy 예시, Makefile, GitHub Actions (CI + Release)
