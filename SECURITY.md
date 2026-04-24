# Security Policy

## Supported Versions

최신 릴리즈만 보안 패치를 받습니다.

## 취약점 제보

공개 이슈로 올리지 말고 **비공개**로 제보해주세요.

- 이메일: security@example.com
- 또는 GitHub Security Advisory (`Security → Advisories → Report a vulnerability`)

다음 정보를 포함해주시면 트리아지가 빠릅니다:

- 재현 절차
- 영향 범위 (정보 노출 / 권한 상승 / 토큰 유출 등)
- 가능하다면 PoC

48시간 내 접수 회신, 7일 내 초기 트리아지 결과를 드립니다.

## 설계상 주의사항

이 서버는 사용자의 **GitLab Personal Access Token을 요청 경로로 받습니다**. 운영 시 아래를 반드시 지켜주세요:

1. **TLS 필수** — 사내망이어도. PAT 탈취 방지.
2. **토큰 로깅 금지** — 본 프로젝트의 로거는 `Authorization` 헤더를 마스킹합니다. 별도 미들웨어를 추가할 때도 동일하게.
3. **리버스 프록시 로그 검토** — Caddy/nginx access log 에 헤더가 남지 않도록.
4. **Rate limit** — 프록시 단에서 적용 권장.
