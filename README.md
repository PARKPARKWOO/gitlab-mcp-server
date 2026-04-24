# gitlab-mcp-server

**A lightweight, self-hostable MCP server for GitLab** — works with Community Edition, brings GitLab into Claude Code, Cursor, and any MCP-compatible client.

[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE)
[![MCP](https://img.shields.io/badge/MCP-compatible-8A2BE2)](https://modelcontextprotocol.io)

> GitLab의 공식 MCP 서버는 **Premium/Ultimate + 18.6+** 만 지원합니다.
> 이 프로젝트는 **CE 포함 15.0+ 모든 GitLab 인스턴스**에서 동작하며, REST API 위에서 얇게 돕니다.

---

## Features

- 다중 사용자 HTTP 서버 — 각 사용자가 **본인 Personal Access Token**으로 접근
- 토큰은 서버에 저장되지 않음 (stateless, audit는 GitLab에 남음)
- 단일 바이너리 배포 (Go) — Node.js/런타임 불필요
- Streamable HTTP 전송 지원 (MCP 최신 스펙)
- 처음 연결한 사용자에게 **셋업 가이드를 자동으로 안내**

### 제공 도구 (MVP)

| Tool | 설명 | 필요 scope |
|------|------|-----------|
| `whoami` | 현재 토큰 소유자/scope/만료일 확인 | `read_api` |
| `list_projects` / `get_project` | 프로젝트 조회 | `read_api` |
| `list_issues` / `get_issue` / `create_issue` | 이슈 조회·생성 | `read_api` / `api` |
| `list_merge_requests` / `get_merge_request` / `get_merge_request_diffs` | MR 조회 | `read_api` |
| `create_merge_request` | MR 생성 | `api` |
| `get_file` / `search_code` | 레포 파일/코드 검색 | `read_api` |
| `list_pipelines` / `get_pipeline` / `retry_pipeline` | 파이프라인 | `read_api` / `api` |
| `create_note` | 이슈·MR 댓글 | `api` |

---

## Quick Start

### Docker

```bash
docker run --rm -p 8080:8080 \
  -e GITLAB_URL=https://gitlab.example.com \
  ghcr.io/PARKPARKWOO/gitlab-mcp-server:latest
```

### From source

```bash
git clone https://github.com/PARKPARKWOO/gitlab-mcp-server.git
cd gitlab-mcp-server
make build
GITLAB_URL=https://gitlab.example.com ./bin/gitlab-mcp-server
```

서버가 `http://localhost:8080` 에 뜹니다. `/health` 로 확인.

---

## User Setup (사용자가 Claude Code에 등록)

### 1. GitLab에서 Personal Access Token 발급

`https://gitlab.example.com/-/user_settings/personal_access_tokens`

| Scope | 언제 필요 |
|-------|----------|
| `api` | 이슈/MR 생성, 댓글 등 **쓰기 포함** |
| `read_api` | 조회만 할 거면 충분 |

만료일 **90일** 권장.

### 2. Claude Code에 등록

```bash
claude mcp add --transport http gitlab \
  https://mcp.example.com/mcp \
  --header "Authorization: Bearer <PAT>"
```

또는 `~/.claude.json` 직접 편집:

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

### 3. 확인

```bash
claude mcp list
# gitlab: https://mcp.example.com/mcp (HTTP) - ✓ Connected
```

Claude Code 안에서 `/mcp` 로 도구 목록 확인.

> 토큰 없이 연결하면 서버가 **셋업 가이드를 에러 메시지로 돌려줍니다** — 별도 문서 없이도 온보딩 가능.

자세한 내용은 [docs/USER_SETUP.md](docs/USER_SETUP.md).

---

## Configuration

환경변수로 구성:

| Variable | Default | 설명 |
|----------|---------|------|
| `GITLAB_URL` | *(required)* | GitLab 인스턴스 URL (예: `https://gitlab.example.com`) |
| `MCP_ADDR` | `:8080` | 서버 바인딩 주소 |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `DOCS_URL` | `""` | 에러 가이드에 포함할 사내 문서 링크 (선택) |
| `RATE_LIMIT` | `120` | 토큰당 허용 요청 수 (0 이하면 비활성화) |
| `RATE_LIMIT_WINDOW` | `1m` | rate limit 윈도우 (Go duration: `30s`, `5m`) |
| `GITLAB_CA_CERT` | `""` | 사내 CA 인증서 PEM 파일 경로 (시스템 trust store 에 추가) |
| `GITLAB_INSECURE_SKIP_VERIFY` | `false` | ⚠ 개발 전용. TLS 검증 끄기 |

서버 자체는 GitLab PAT을 **보관하지 않습니다** — 매 요청의 `Authorization` 헤더를 GitLab으로 그대로 전달합니다.

---

## Deployment

운영용 배포 가이드는 [docs/DEPLOY.md](docs/DEPLOY.md).

포함된 예시:

- `deploy/docker/Dockerfile` — distroless 기반 최소 이미지
- `deploy/systemd/` — VM 에 systemd 유닛으로 올리기
- `deploy/caddy/` — 사내 TLS 리버스 프록시

---

## Compatibility

| GitLab | 동작 |
|--------|------|
| 15.0+ CE / EE | ✅ 완전 동작 |
| 14.x | 🟡 대부분 동작, 일부 API 제한 |
| < 14.0 | ❌ 지원 안 함 |

공식 GitLab MCP 서버 (18.6+, Premium/Ultimate 전용) 와 달리 **라이선스·버전 제약이 거의 없습니다**.

---

## Development

```bash
make run          # 로컬 실행
make test         # 테스트
make lint         # go vet + golangci-lint
make build        # 바이너리 빌드 → bin/gitlab-mcp-server
```

프로젝트 구조:

```
gitlab-mcp-server/
├── cmd/server/          # main
├── internal/
│   ├── auth/            # PAT 추출
│   ├── config/          # 환경변수 로드
│   ├── gitlab/          # GitLab REST 클라이언트
│   ├── logging/         # 구조화 로그 (토큰 마스킹)
│   ├── resources/       # gitlab://guide/* MCP resources
│   ├── server/          # HTTP + MCP 라우팅
│   └── tools/           # MCP 도구 구현
├── deploy/              # Dockerfile, systemd, Caddy
├── docs/                # 배포/사용자 가이드
└── examples/            # 참고용 예시 (GitLab self-hosted 등)
```

---

## Contributing

PR 환영합니다. 시작 전 [CONTRIBUTING.md](./CONTRIBUTING.md) 를 확인해주세요.

취약점 제보는 [SECURITY.md](./SECURITY.md) 를 참고.

---

## License

[MIT](./LICENSE)
