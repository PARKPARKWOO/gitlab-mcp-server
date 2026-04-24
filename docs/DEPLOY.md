# 배포 가이드

운영 환경에서 gitlab-mcp-server 를 띄우는 방법입니다.

## 아키텍처

```
  사용자 Claude Code
        │ HTTPS (Bearer PAT)
        ▼
  [Caddy / nginx]  ← TLS 종료 + rate limit
        │ HTTP (localhost:8080)
        ▼
  [gitlab-mcp-server]
        │ HTTPS
        ▼
  [GitLab 인스턴스]
```

- **TLS 필수** (사내망이어도). PAT 가 헤더로 흐릅니다.
- MCP 서버는 **127.0.0.1 에만 바인딩**. 외부 노출은 프록시가 담당.
- 서버는 **stateless** — 세션/DB 불필요.

## 옵션 A. systemd (단일 VM)

### 1. 바이너리 설치

Releases 에서 받거나 소스에서 빌드:

```bash
make build
sudo install -m 0755 bin/gitlab-mcp-server /usr/local/bin/
```

### 2. 전용 유저 생성

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin gitlab-mcp
```

### 3. 환경 파일

```bash
sudo mkdir -p /etc/gitlab-mcp-server
sudo cp deploy/systemd/env.example /etc/gitlab-mcp-server/env
sudo chown root:gitlab-mcp /etc/gitlab-mcp-server/env
sudo chmod 0640 /etc/gitlab-mcp-server/env
sudo vi /etc/gitlab-mcp-server/env
```

### 4. systemd 유닛

```bash
sudo cp deploy/systemd/gitlab-mcp-server.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now gitlab-mcp-server
sudo systemctl status gitlab-mcp-server
```

### 5. Caddy 리버스 프록시

```bash
sudo cp deploy/caddy/Caddyfile /etc/caddy/Caddyfile
# 도메인/인증서 경로 수정
sudo systemctl reload caddy
```

헬스체크:
```bash
curl -k https://mcp.example.com/health
# {"status":"ok"}
```

## 옵션 B. Docker / docker-compose

```bash
cp .env.example .env
vi .env   # GITLAB_URL 설정
docker compose up -d
```

프로덕션에서는 앞단에 Caddy/nginx 를 두어 TLS 를 종료하세요.

## 옵션 C. Kubernetes

`deploy/k8s/` (추가 예정). Deployment + Service + Ingress(TLS) 구조.
각 사용자가 자기 PAT을 직접 헤더로 보내므로 Secret 관리 불필요.

## 운영 체크리스트

- [ ] TLS 인증서 (사내 CA 또는 Let's Encrypt)
- [ ] MCP 서버는 127.0.0.1 바인딩
- [ ] 리버스 프록시 access log 에서 `Authorization` 헤더 마스킹
- [ ] Rate limit (프록시 단)
- [ ] 로그 rotate (`journalctl --vacuum-time=30d` 또는 logrotate)
- [ ] 모니터링: `/health`, `/ready` 주기 체크
- [ ] 사용자 가이드 배포 ([USER_SETUP.md](./USER_SETUP.md))

## 업그레이드

```bash
sudo systemctl stop gitlab-mcp-server
sudo install -m 0755 bin/gitlab-mcp-server /usr/local/bin/
sudo systemctl start gitlab-mcp-server
```

서버가 stateless 라 무중단 업그레이드도 rolling (2개 인스턴스 + 프록시) 으로 쉽게 가능합니다.
