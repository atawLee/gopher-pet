# Gopher Pet

개발하면서 커밋하면 고퍼가 자랍니다. 터미널에서 고퍼의 모습과 이번 주 개발 기록을 확인하세요.

## 설치 및 실행

macOS 또는 Linux에서 Git과 Go 1.26.11 이상이 필요합니다. macOS에서 Homebrew를 쓴다면 `brew install go git`으로 준비할 수 있습니다.

```sh
git clone https://github.com/atawLee/gopher-pet.git
cd gopher-pet
go build -o gopher-pet ./cmd/gopher-pet
./gopher-pet
```

## Google ADK로 로컬 직업 분석하기 (선택)

[Google ADK for Go](https://adk.dev/get-started/go/)의 에이전트가 [llama.cpp](https://github.com/ggml-org/llama.cpp)로 [Qwen2.5-Coder 1.5B Instruct](https://huggingface.co/Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF)를 한 번 실행합니다. API 키와 상시 서버가 필요 없습니다. 아래 명령은 AI 코딩 도구의 글로벌 훅 설정과 독립적으로 동작합니다.

```sh
./gopher-pet ai setup
./gopher-pet ai status
./gopher-pet analyze --demo
./gopher-pet analyze
```

- `ai setup` 또는 `setup --ai`는 llama-cli가 없으면 Homebrew로 llama.cpp를 설치합니다. Homebrew가 없다면 먼저 llama-cli를 설치하세요. Q4_K_M 모델 약 1.12 GB를 저장 폴더의 models/에 내려받아 SHA-256을 검증합니다.
- `analyze --demo`는 시연용 통계로 실제 모델을 실행합니다. 고퍼의 기록은 바뀌지 않습니다.
- `analyze`는 활성화 이후 보상받은 최근 20개 커밋을 분석합니다. 기록이 전혀 없으면 현재 Git HEAD 한 건을 사용합니다. 단서가 없는 경우 기존 직업을 유지합니다. 자동 분석을 위해 기존 Git 훅도 최신 바이너리로 갱신하세요. 연결된 저장소에서 새 실행 파일로 install을 다시 실행하면 됩니다.
- 10, 20, …, 100레벨에 도달하면 기존 규칙대로 먼저 진화하고, 별도 프로세스에서 직업을 분석합니다. 추론은 최대 90초이며 모델 실행에 실패해도 경험치와 동료를 유지합니다. 일반 상태 조회와 AI 코딩 도구 이벤트는 추론을 시작하지 않습니다.
- `ai off`는 분석을 끕니다. 기존 프로필과 내려받은 모델은 유지합니다.

변경 경로와 지원 언어의 추가 코드(diff 앞 256 KiB 이내)에서 정해진 기술 단서만 추출합니다. 파일명, 코드, 프롬프트 원문은 모델에 전달하거나 저장하지 않습니다. 최근 단서와 직업은 pet.json 안에 저장합니다. 여러 연동 저장소의 기록이 합쳐지며 사용자별로 구분하지 않습니다.

분류 후보는 프론트엔드, 백엔드, 풀스택, DevOps, AI 엔지니어, AI 오케스트레이터입니다. UI와 서버 단서가 모두 있고 양쪽의 가장 높은 빈도가 두 배 이내라면 풀스택을 후보로 사용합니다. AI 오케스트레이터에는 에이전트 구성 코드 단서가 필요합니다. 로컬 규칙으로 후보를 좁히고 모델이 그 안에서 고릅니다. 결과는 최근 작업을 반영하는 게임용 추정입니다.

## AI 도구의 글로벌 훅 자동 설치

```sh
./gopher-pet hooks status
./gopher-pet setup
```

`setup`은 실행 파일을 `~/.local/bin/gopher-pet`에 설치합니다. 기존 기본 Git 급식용 실행 파일이 있으면 함께 갱신합니다. 이후 아래 도구 중 설정 파일이 있거나 PATH에서 실행할 수 있는 도구에만 글로벌 훅을 추가합니다. 특정 도구 하나만 등록하려면 전체 설치 대신 `./gopher-pet setup claude`처럼 실행하세요. 사용자 지정 설정 경로는 지원하지 않습니다.

| 도구 | 기본 설정 파일 | 집계하는 이벤트 |
|---|---|---|
| [Codex](https://developers.openai.com/codex/hooks/) | ~/.codex/hooks.json | Stop, PostToolUse, SubagentStop |
| [Claude Code](https://code.claude.com/docs/en/hooks) | ~/.claude/settings.json | Stop, PostToolUse, SubagentStop |
| [Gemini CLI](https://geminicli.com/docs/hooks/reference/) | ~/.gemini/settings.json | AfterAgent, AfterTool |

도구를 다시 시작하고 Codex에서는 `/hooks`로 추가된 명령을 검토한 뒤 신뢰할 훅을 선택하세요. `hooks status`는 설정 파일의 등록 개수를 보여줍니다. 실제 실행 여부는 상태 화면에 표시되는 도구별 횟수로 확인하세요.

설정 파일을 변경하기 전 같은 폴더에 숨김 백업 `.파일명.gopher-pet-*.bak`을 만듭니다. 원래 설정이 포함돼 있으니 백업은 공개하지 마세요. 기존 훅을 유지하고 고퍼의 동일한 등록은 건너뜁니다. 설치 시 JSON 서식과 키 순서는 바뀔 수 있습니다. 표준 JSON이 아닌 설정이나 심볼릭 링크를 만나면 해당 설정을 변경하지 않습니다.

모든 프로젝트에서 발생한 이벤트를 집계합니다. 고퍼는 에이전트의 표준 입력을 읽지 않고 도구별 횟수만 로컬 저장 파일에 누적합니다. 응답, 도구 사용, 하위 에이전트 종료 횟수는 XP나 직군 판정에 반영하지 않습니다. API 키가 필요하지 않습니다.

```sh
# ~/.local/bin이 PATH에 없다면 아래 줄을 셸 설정에도 추가하세요.
export PATH="$HOME/.local/bin:$PATH"
gopher-pet hooks status
gopher-pet
```

`gopher-pet hooks remove gemini`는 Gemini CLI의 고퍼 훅만 해제합니다. `gopher-pet hooks remove`는 세 도구에서 고퍼 훅을 해제하고 실행 파일, 게임 데이터, Git 훅은 유지합니다.

## 커밋으로 키우기

연동할 Git 저장소에서 `gopher-pet install`을 한 번 실행합니다. 게임을 켜 둘 필요가 없습니다. AI 도구를 쓰지 않아도 Git 훅만으로 성장합니다.

| 명령 | 동작 |
|---|---|
| `gopher-pet` 또는 `gopher-pet status` | 고퍼, 커밋 기록, 다음 진화까지 남은 커밋 수를 출력하고 종료 |
| `gopher-pet rename 콩이` | 이름 변경 (1~12자) |
| `gopher-pet feed` | 훅이 놓친 현재 HEAD 한 건만 확인 |
| `gopher-pet uninstall` | 현재 저장소의 자동 급식 해제 |

파일 변경이 확인된 커밋마다 5 XP를 받습니다. 같은 해시는 한 번만 세며 빈 커밋과 기본 diff-tree에 변경 경로가 나오지 않는 병합 커밋은 제외합니다. amend로 해시가 달라지면 별도 커밋으로 셉니다. 10 XP마다 한 레벨씩 오르며 90 XP에 처음 진화하고 990 XP에 최고 레벨 100에 도달합니다. 쉬는 동안 경험치는 줄지 않습니다.

모든 연동 저장소가 한 고퍼를 키웁니다. ~/.gopher-pet/pet.json에 해시, 일별 집계와 성장 상태를 저장합니다. 최근 7일에는 오늘이 포함됩니다. 연속 기록은 오늘 첫 커밋 전까지 어제 기준으로 표시합니다. 날짜는 보상을 받은 PC의 현지 날짜입니다. 기존 XP와 누적 커밋은 유지하고 일별 기록은 업데이트 이후부터 집계합니다.

## 개발 활동에 따른 동료 진화

`./gopher-pet paths`로 레벨 10의 다섯 갈래를 미리 볼 수 있습니다. `gallery`는 기본 복장을 보여 줍니다.

| 활동 | 파일 예시 | 동료 |
|---|---|---|
| 구현 | main.go, app.tsx | 공학 로봇 |
| 테스트 | api_test.go, tests/ | 수호 부엉이 |
| 문서 | README.md, docs/ | 기록 여우 |
| 자동화 | Dockerfile, .github/workflows/ | 배포 드론 |
| 공동 1위 | 두 가지 이상 동률 | 범고래 오르카 |

커밋마다 변경 경로로 활동별로 최대 한 표씩 셉니다. 커밋 메시지, 파일명, 코드 본문은 저장하지 않습니다. 매 10레벨에 최다 득표 활동으로 안경과 동료가 정해지고 집계가 초기화됩니다. 표가 없으면 이전 모습을 유지합니다.

Git 워크트리끼리는 보통 훅을 공유합니다. 기존 훅이 있으면 설치 전에 해당 저장소의 설정을 확인하세요.

## 진화 도감

`./gopher-pet gallery`로 저장 데이터를 바꾸지 않고 [전체 그림](assets/gophers)을 볼 수 있습니다.

| 레벨 | 모습 |
|---|---|
| 1–9 | 아기 고퍼 |
| 10–19 | 꼬마 탐험가 |
| 20–29 | 정원사 고퍼 |
| 30–39 | 요리사 고퍼 |
| 40–49 | 선장 고퍼 |
| 50–59 | 기사 고퍼 |
| 60–69 | 마법사 고퍼 |
| 70–79 | 비행사 고퍼 |
| 80–89 | 우주인 고퍼 |
| 90–99 | 용기사 고퍼 |
| 100 | 별의 제왕 |

## 개발

[아키텍처 안내](docs/architecture.md)에서 게임 규칙, 포트, 어댑터와 ASCII 아트의 위치를 확인하세요. 실행 진입점은 [cmd/gopher-pet](cmd/gopher-pet/main.go)입니다.

```sh
go test ./...
go vet ./...
```

## 커밋할 때 자동으로 먹이 주기 (macOS · Linux)

전역 설치 없이 다른 저장소에 연결할 때는 먼저 고퍼 프로젝트 폴더에서 빌드합니다.

```sh
go build -o gopher-pet ./cmd/gopher-pet
pet="$PWD/gopher-pet"
cd /path/to/your/repo
"$pet" install
# 나중에 해제할 때만 실행
# "$pet" uninstall
```

설치 시 실행 파일을 ~/.gopher-pet/gopher-pet-hook에 복사합니다. 코드를 업데이트한 뒤 다시 설치하면 같은 저장 폴더를 사용하는 모든 훅의 실행 파일이 갱신됩니다. GOPHER_HOME을 지정했다면 해제할 때도 같은 경로를 지정하세요. 프로젝트에서 `go run ./cmd/gopher-pet uninstall`을 실행하면 해당 저장소의 훅만 삭제됩니다. 게임 기록과 공유 실행 파일은 유지됩니다.

기존 post-commit이나 core.hooksPath가 있으면 설치를 중단합니다. 기존 셸 훅에 직접 연결하려면 아래 예시의 경로를 실제 빌드 결과의 절대 경로로 바꿔 종료 전에 추가하세요. 여러 저장소에서 공유하는 훅이라면 모든 대상 저장소에 적용됩니다.

```sh
"/absolute/path/to/gopher-pet" feed || :
```

## 라이선스

[MIT License](LICENSE)
