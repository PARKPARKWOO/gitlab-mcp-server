# GitLab Self-Hosted 예시

로컬/테스트용으로 GitLab 인스턴스를 띄우는 예시입니다.  
**이 프로젝트(`gitlab-mcp-server`)의 배포와는 무관**하며, 개발자가 MCP 서버를 개발할 때 붙일 수 있는 GitLab 샘플을 제공하기 위한 파일입니다.

## 사용

```bash
cp .env.example .env
# .env 편집 후
docker compose up -d
```

초기 루트 비밀번호:
```bash
docker exec gitlab cat /etc/gitlab/initial_root_password
```

## 참고

MCP 서버 자체의 배포는 프로젝트 루트의 `deploy/` 디렉토리를 참고하세요.
