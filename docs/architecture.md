# Gopher Pet의 헥사고날 아키텍처

[진입점](../cmd/gopher-pet/main.go)에서 구체적인 어댑터를 선택하고 게임에 전달한다. 아래 화살표는 Go 패키지의 의존 방향을 나타낸다.

```text
cmd/gopher-pet ──┬── adapter/cli ──┬── application ── domain
                │                 └── rendering ── domain, assets
                ├── adapter/git ───── domain, atomicfile
                └── adapter/storage ─ domain, atomicfile
```

## 한 턴의 처리

1. CLI가 입력을 도메인 행동으로 변환한다. 키 4와 Git 훅의 feed 명령은 모두 같은 Claim 행동을 사용한다.
2. Game.Play는 커밋 보상일 때만 ActivityCollector를 통해 커밋 해시와 변경 경로를 가져온다.
3. PetRepository.Update는 잠금 안에서 최신 상태를 읽고 변경 함수를 실행한다. 게임은 시간 경과를 계산하고 행동을 적용한 뒤 레벨 구간이 바뀌면 진화를 처리한다. 중복 보상 확인도 이 안에서 수행한다.
4. JSON 어댑터는 변경한 상태를 임시 파일에 쓰고 이름을 바꾼 뒤 잠금을 해제한다. CLI는 결과를 메시지와 그림으로 바꾼다. gallery와 paths는 저장소를 열지 않는다.

## 변경 지점

- 규칙과 진화 조건은 [domain](../internal/domain)에 있다. 파일 시스템, Git 명령, 터미널에 의존하지 않는다.
- [application/ports.go](../internal/application/ports.go)에 저장, 활동 수집, 훅 관리 인터페이스가 있다. 구현은 어댑터에 둔다.
- [assets](../assets)의 텍스트 그림은 go:embed로 실행 파일에 포함된다. 그림을 수정하면 다시 빌드한다. 고퍼 그림의 두 눈은 (o) (o)로 표시하며 마스크의 물음표 자리에 표정이 들어간다.
- 외부 모델 분석을 추가할 때는 저장 잠금 밖에서 실행한다. 현재 진화에는 로컬 파일 분류 규칙만 사용한다.

## 검증

프로젝트 루트에서 `go test -race ./...`와 `go vet ./...`를 실행한다. Git 통합 테스트는 임시 저장소와 독립된 GOPHER_HOME을 사용한다.
