# Gopher Pet

커밋으로 고퍼에게 간식을 주고 터미널에서 함께 보물을 찾아보세요.

## 설치 및 실행

macOS 또는 Linux에서 Git과 Go 1.22 이상이 필요합니다. macOS에서 Homebrew를 쓴다면 `brew install go git`으로 준비할 수 있습니다.

```sh
git clone https://github.com/atawLee/gopher-pet.git
cd gopher-pet
go build -o gopher-pet ./cmd/gopher-pet
./gopher-pet
```

어느 폴더에서나 실행하려면 아래처럼 설치하세요. 새 터미널에서도 사용하려면 export 줄을 ~/.zshrc 또는 ~/.bashrc에 추가하세요.

```sh
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install ./cmd/gopher-pet
export PATH="$HOME/.local/bin:$PATH"
gopher-pet gallery
```

자동 급식을 원하는 Git 저장소에서 `gopher-pet install`을 실행하세요. 이후 커밋하면 5 XP를 받습니다. 같은 저장소에서 `gopher-pet uninstall`로 해제할 수 있습니다.

## 플레이

빌드 없이 프로젝트 폴더에서 바로 시작할 수도 있습니다.

```sh
go run ./cmd/gopher-pet
```

키를 입력하고 Enter를 누르세요.

| 키 | 행동 | 효과 |
|---|---|---|
| 1 | 밥 주기 | 포만감 +4 |
| 2 | 보물 찾기 | 포만감 2, 에너지 3을 써서 조약돌(2 XP), 네잎클로버(4 XP), 황금 도토리(8 XP) 중 하나를 획득 |
| 3 | 낮잠 | 에너지 10으로 회복 |
| 4 | 커밋 간식 | 현재 Git HEAD 커밋당 한 번, 포만감 최대 회복과 5 XP |
| n | 이름 변경 | 최대 12자 |
| q | 종료 | 다음 실행 때 이어서 플레이 |

10 XP마다 레벨이 오릅니다. 레벨 1에서 시작해 10, 20, …, 100레벨에 새 모습으로 진화합니다. 90 XP에 첫 진화, 990 XP에 최고 레벨에 도달합니다. 이후에는 누적 XP만 늘어납니다. 게임을 꺼 둔 동안에도 3시간마다 포만감이 1씩 줄어요. 배가 고파도 고퍼는 죽지 않습니다.

## 개발 활동에 따른 동료 진화

`./gopher-pet paths`로 레벨 10의 다섯 갈래를 미리 볼 수 있습니다. `gallery`는 기본 복장을 보여 줍니다.

| 활동 | 파일 예시 | 동료 |
|---|---|---|
| 구현 | main.go, app.tsx | 공학 로봇 |
| 테스트 | api_test.go, tests/ | 수호 부엉이 |
| 문서 | README.md, docs/ | 기록 여우 |
| 자동화 | Dockerfile, .github/workflows/ | 배포 드론 |
| 공동 1위 | 두 가지 이상 동률 | 범고래 오르카 |

새 간식을 받을 때 변경 경로로 활동별로 최대 한 표씩 셉니다. 커밋 메시지, 파일명, 코드 본문은 저장하지 않습니다. 매 10레벨에 최다 득표 활동으로 안경과 동료가 정해지고 집계가 초기화됩니다. 표가 없으면 이전 모습을 유지합니다.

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

## 다른 저장소에서 간식 받기

```sh
go build -o gopher-pet ./cmd/gopher-pet
pet="$PWD/gopher-pet"
cd /path/to/your/repo
"$pet"
```

4를 선택하면 로컬에서 현재 커밋 해시를 읽습니다. 모든 저장소에서 한 마리를 함께 키웁니다. 이름, 능력치, 수집품, 보상받은 커밋 해시는 ~/.gopher-pet/pet.json에 자동 저장됩니다. 별도 저장 폴더로 시연하려면 다음처럼 실행하세요.

```sh
GOPHER_HOME="$(mktemp -d)" go run ./cmd/gopher-pet
```

## 개발

[아키텍처 안내](docs/architecture.md)에서 게임 규칙, 포트, 어댑터와 ASCII 아트의 위치를 확인하세요. 실행 진입점은 [cmd/gopher-pet](cmd/gopher-pet/main.go)입니다.

```sh
go test ./...
go vet ./...
```

## 커밋할 때 자동으로 먹이 주기 (macOS · Linux)

프로젝트 폴더에서 한 번 설치하세요.

```sh
go run ./cmd/gopher-pet install
```

이후 Git이 post-commit 훅을 실행하면 포만감이 가득 차고 5 XP를 얻습니다. 게임을 꺼 둬도 동작합니다. 켜 둔 게임에서는 Enter를 누르면 최신 상태가 표시됩니다. 수동 간식과 보상 기록을 공유하므로 같은 해시는 한 번만 인정됩니다. amend로 해시가 바뀌면 새 보상을 받습니다.

다른 저장소에서는 위에서 빌드한 실행 파일의 절대 경로를 사용하세요.

```sh
"$pet" install
"$pet" uninstall
```

설치 시 실행 파일을 ~/.gopher-pet/gopher-pet-hook에 복사합니다. 코드를 업데이트한 뒤 다시 설치하면 같은 저장 폴더를 사용하는 모든 훅의 실행 파일이 갱신됩니다. GOPHER_HOME을 지정했다면 해제할 때도 같은 경로를 지정하세요. 프로젝트에서 `go run ./cmd/gopher-pet uninstall`을 실행하면 해당 저장소의 훅만 삭제됩니다. 게임 기록과 공유 실행 파일은 유지됩니다.

기존 post-commit이나 core.hooksPath가 있으면 설치를 중단합니다. 기존 셸 훅에 직접 연결하려면 아래 예시의 경로를 실제 빌드 결과의 절대 경로로 바꿔 종료 전에 추가하세요. 여러 저장소에서 공유하는 훅이라면 모든 대상 저장소에 적용됩니다.

```sh
"/absolute/path/to/gopher-pet" feed || :
```

## 라이선스

[MIT License](LICENSE)
