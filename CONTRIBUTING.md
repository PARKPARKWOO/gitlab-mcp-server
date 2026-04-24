# Contributing

고맙습니다! 아래 가이드를 참고해 주세요.

## 개발 환경

- Go 1.22+
- Docker (선택, 통합 테스트용)
- golangci-lint (선택, `make lint` 에 사용)

```bash
git clone https://github.com/PARKPARKWOO/gitlab-mcp-server.git
cd gitlab-mcp-server
make test
```

## PR 체크리스트

- [ ] `make test` 통과
- [ ] `make lint` 경고 없음
- [ ] 관련 문서/README 업데이트
- [ ] 커밋 메시지가 변경의 "왜"를 설명

## 커밋 메시지 스타일

[Conventional Commits](https://www.conventionalcommits.org/) 권장:

```
feat(tools): add create_merge_request tool
fix(auth): handle tokens with trailing whitespace
docs(readme): clarify scope requirements
```

## 새 MCP 도구 추가 시

1. `internal/tools/` 밑에 파일 추가
2. `internal/gitlab/` 에 필요한 API 래퍼 추가 (없으면)
3. `README.md` 의 도구 표 업데이트
4. 테스트 포함

## 이슈 제보

버그는 [버그 리포트 템플릿](./.github/ISSUE_TEMPLATE/bug_report.md)을 사용해 주세요.
기능 제안은 [기능 요청 템플릿](./.github/ISSUE_TEMPLATE/feature_request.md).

취약점 제보는 이슈로 올리지 말고 [SECURITY.md](./SECURITY.md) 의 절차를 따라주세요.
