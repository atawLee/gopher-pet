# Gopher Pet의 헥사고날 아키텍처

[진입점](../cmd/gopher-pet/main.go)에서 구체적인 어댑터를 선택하고 게임에 전달한다. 아래 화살표는 Go 패키지의 의존 방향을 나타낸다.

```text
cmd/gopher-pet ──┬── adapter/cli ──┬── application ── domain
                │                 └── rendering ── domain, assets
                ├── adapter/llm ───── Google ADK / llama-cli
                ├── adapter/git ───── domain, atomicfile
                └── adapter/storage ─ domain, atomicfile
```

## 개발 활동과 상태 조회

1. Git post-commit 훅이 feed를 실행하면 Game.Claim은 ActivityCollector로 HEAD 해시와 변경 경로를 가져온다.
2. PetRepository.Update는 잠금 안에서 최신 상태를 읽는다. 변경 파일이 있는 새 커밋만 일별 기록과 XP에 반영한다. 활동별 투표 후 레벨 구간이 바뀌면 진화한다.
3. 에이전트 훅은 agent-event 명령에 제공자와 이벤트 이름만 넘긴다. Game.RecordAgent가 별도의 통계를 갱신한다. LLM을 실행하지 않는다.
4. JSON 어댑터는 임시 파일을 원자적으로 교체한다. 기본 명령과 status는 Load로 스냅샷만 읽어 출력하고 종료한다.

## 변경 지점

- 규칙과 진화 조건은 [domain](../internal/domain)에 있다. 파일 시스템, Git 명령, 터미널에 의존하지 않는다.
- [application/ports.go](../internal/application/ports.go)에 저장, 활동 수집, 훅 관리 인터페이스가 있다. 구현은 어댑터에 둔다.
- [assets](../assets)의 텍스트 그림은 go:embed로 실행 파일에 포함된다. 그림을 수정하면 다시 빌드한다. 고퍼 그림의 두 눈은 (o) (o)로 표시하며 마스크의 물음표 자리에 표정이 들어간다.
- [ProfileAnalyzer](../internal/application/analyze.go)는 집계된 기술 단서를 전달받는다. 로컬 어댑터는 ADK llmagent와 인메모리 세션을 생성하고 Runner.Run을 호출한다. model.LLM 구현은 오프라인 llama-cli를 실행하고 직업 JSON만 허용한다.
- 일반 진화는 동기식이다. 커밋 저장이 끝난 뒤 진화 시점에만 분리된 분석 프로세스를 시작한다. 추론 중에 저장 잠금을 잡지 않으며 분석 전후 진화 구간이 바뀌면 결과를 버린다. 분석 잠금은 중복 모델 실행을 막는다.

## 검증

프로젝트 루트에서 `go test -race ./...`와 `go vet ./...`를 실행한다. Git 통합 테스트는 임시 저장소와 독립된 GOPHER_HOME을 사용한다.
