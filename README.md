# go-cli-app-template

**한국어** · [English](README.en.md)

새로운 Go CLI 애플리케이션을 빠르게 시작하기 위한 템플릿입니다. [Cobra](https://github.com/spf13/cobra) 기반의 명령어 구조와 [Bubble Tea](https://github.com/charmbracelet/bubbletea) 진행 상황 TUI, 그리고 터미널이 아닐 때 자동으로 평문 출력으로 전환되는 폴백을 기본으로 제공합니다. 여기에 `version` 커맨드·단위 테스트·golangci-lint·GitHub Actions CI·[GoReleaser](https://goreleaser.com) 멀티플랫폼 배포·보안 강화 Docker 이미지까지 갖춰, 복제 직후 바로 프로덕션 파이프라인을 시작할 수 있습니다.

## 목적

CLI 앱을 만들 때마다 반복되는 뼈대 — 명령어 라우팅, 진행 상황 표시, 출력 방식 분리, HTTP 클라이언트, 시그널 처리 — 를 미리 갖춰 둔 출발점입니다. 핵심 설계는 **출력 방식과 비즈니스 로직의 분리**입니다.

- 작업 로직은 `progress.Reporter` 인터페이스에만 의존하므로 출력 방식을 전혀 알 필요가 없습니다.
- 같은 로직이 터미널에서는 인터랙티브 TUI로, CI/파이프에서는 평문 로그로 출력됩니다.

## 요구 사항

- Go 1.26 이상

## 설치 및 빌드

```bash
# 의존성 정리
go mod tidy

# 빌드 (Makefile 사용 — 버전 메타데이터 자동 주입)
make build

# 직접 빌드
go build -o bin/go-cli-app-template .

# 또는 바로 실행
go run . run
```

자주 쓰는 작업은 `Makefile`에 모여 있습니다. `make help`로 전체 타깃을 확인하세요.

| 타깃 | 설명 |
| --- | --- |
| `make build` | `ldflags`로 버전/커밋/빌드일자를 주입해 `bin/`에 빌드 |
| `make test` | 레이스 detector로 테스트 실행 |
| `make test-cover` | 커버리지 프로파일 생성 후 총계 출력 |
| `make lint` | golangci-lint 실행 |
| `make release-snapshot` | GoReleaser 로컬 스냅샷 빌드 |

## 사용법

### `run` — 상황별 샘플 시나리오 실행

`run`은 **상황별 샘플 시나리오**를 진행 상황과 함께 실행합니다. 인자 없이 실행하면 기본 `pipeline` 시나리오가, 시나리오 이름을 주면 해당 시나리오가 실행됩니다. 모든 시나리오는 동일한 `progress.Reporter` 인터페이스만 사용하므로, 같은 로직이 터미널에서는 TUI로 CI에서는 평문으로 그대로 출력됩니다.

```bash
# 사용 가능한 시나리오 목록 보기
go-cli-app-template run --list

# 기본 시나리오(pipeline)를 TUI로 실행
go-cli-app-template run

# 특정 시나리오 실행
go-cli-app-template run fanout

# 평문 출력 강제 (CI 등에서 유용)
go-cli-app-template run migrate --no-tui
```

| 시나리오 | 상황 | 보여주는 패턴 |
| --- | --- | --- |
| `pipeline` | 순차 다단계 작업 | `fetch → transform → validate → publish` 4단계 파이프라인 |
| `download` | 단일 장기 작업 | 큰 단위 수를 가진 하나의 단계(청크 다운로드형 진행 바) |
| `fanout` | 병렬 처리 | 여러 워커가 **하나의** 진행 바를 동시에 갱신(`Reporter`의 동시성 안전성) |
| `retry` | 일시적 실패 복구 | 지수 백오프로 재시도 후 성공하는 회복 제어 흐름 |
| `failure` | 에러 경로 | 중간에 실패해 `Fail` 보고 + 0이 아닌 종료 코드로 에러 표면화 |
| `migrate` | 대량 배치 | 여러 단계에 걸친 ETL(`export → transform → load → verify`) |

| 플래그 | 설명 |
| --- | --- |
| `--list` | 사용 가능한 시나리오 목록을 출력하고 종료합니다. |
| `--no-tui` | TUI를 끄고 stderr로 평문 출력을 강제합니다. |

출력 모드는 자동으로 선택됩니다.

- **stdout이 터미널**이고 `--no-tui`가 없으면 → Bubble Tea TUI (스피너 · 진행 바 · 단계별 체크)
- 그 외(파이프, 리다이렉트, CI, `--no-tui`)에는 → stderr 평문 라인 출력

`q` / `ctrl-c` / `esc` 또는 `SIGINT` · `SIGTERM`으로 언제든 취소할 수 있으며, 취소 시그널은 `context`를 통해 핸들러까지 전파됩니다.

### `tui` — 대화형 터미널 프로그램 샘플

`tui`는 키보드로 조작하는 작은 **대화형 할 일(to-do) 프로그램**입니다. `run`이 외부에서 구동되는 **비대화형** 진행 TUI를 보여준다면, `tui`는 Bubble Tea의 다른 측면 — 키 입력으로 상태가 바뀌는 **대화형 Model-Update-View 루프** — 를 보여줍니다.

```bash
go-cli-app-template tui
```

| 키 | 동작 |
| --- | --- |
| `↑` / `↓` (또는 `k` / `j`) | 커서 이동 |
| `space` / `enter` | 선택한 항목 완료 토글 |
| `a` | 추가 모드 진입(텍스트 입력 → `enter` 확정 · `esc` 취소) |
| `d` / `x` | 선택한 항목 삭제 |
| `q` / `esc` / `ctrl+c` | 종료 |

대화형 프로그램이므로 **터미널(TTY)** 이 필요합니다. 파이프·리다이렉트·CI처럼 stdout이 터미널이 아니면 에러로 종료합니다. 상태 전이 로직(`moveUp`/`toggle`/`addTask` 등)은 `tea` 의존성 없는 순수 함수로 분리되어 있어, 프로그램을 띄우지 않고도 `internal/tui/model_test.go`처럼 키 입력을 주입해 단위 테스트할 수 있습니다.

### `growth` — 유튜브 채널·영상 성장 스토리 차트 (TUI)

`growth`는 특정 **유튜브 채널 또는 영상**의 성장 과정을 터미널 안에서 **차트**로 보여 주는 대화형 프로그램입니다. 구독자·조회수·좋아요 등 지표를 Braille(점자) 라인 차트로 그리고, 그 옆에 **성장 스토리**(마일스톤 돌파 시점, 하루 최대 증가, 일 평균 성장)를 함께 풀어 줍니다.

```bash
# API 키 없이 바로 둘러보기 — 결정론적 샘플 데이터로 동작
go-cli-app-template growth --demo

# 실제 채널/영상 (핸들·채널 ID·영상 ID·전체 URL 모두 허용)
go-cli-app-template growth @mkbhd
go-cli-app-template growth "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
go-cli-app-template growth UCBJycsmduvYEL83R_U4JriQ @LinusTechTips   # 여러 개 동시에

# 인터랙티브 대신 정적 리포트로 출력 (CI·파이프)
go-cli-app-template growth --demo --no-tui
```

| 키 | 동작 |
| --- | --- |
| `←` / `→` (또는 `h` / `l`) | 지표 전환(구독자 ↔ 조회수 ↔ …) |
| `tab` / `[` / `]` | 여러 타깃 간 전환 |
| `1`~`4` 또는 `r` | 기간 전환(All · 90d · 30d · 7d) |
| `q` / `esc` / `ctrl+c` | 종료 |

| 플래그 | 설명 |
| --- | --- |
| `--demo` | API 키 없이 합성 샘플 데이터로 실행(타깃·키가 없으면 자동으로 켜짐). |
| `--no-tui` | 대화형 TUI 대신 정적 리포트를 출력합니다. |
| `--record` | 매 실행마다 현재 스냅샷을 디스크에 누적해 시계열 히스토리를 쌓습니다. |
| `--metric` | 처음 보여 줄 지표(`subscribers`/`views`/`videos`/`likes`/`comments`). |
| `--api-key` | YouTube Data API 키( `YOUTUBE_API_KEY` 환경 변수로도 지정 가능). |
| `--data-dir` | 히스토리 저장 위치(기본: 사용자 설정 디렉터리의 `ytgrowth/`). |

> **데이터 소스에 대하여.** 공식 YouTube Data API는 *현재 시점의 통계*만 제공하고 *과거 시계열*은 주지 않습니다. 따라서 실제 성장 히스토리는 `--record`로 **여러 날에 걸쳐 한 번씩 실행**하며 스냅샷을 누적해 만들어집니다(첫 실행은 점 하나, 이후 실행마다 곡선이 채워짐). 키 없이 UI를 바로 체험하려면 `--demo`를 쓰세요 — 네트워크도 키도 필요 없는 완전한 샘플 히스토리를 결정론적으로 생성합니다.

`internal/youtube`는 데이터 출처(`Provider`)를, `internal/chart`는 렌더링(Braille 캔버스·라인 차트·스파크라인)을, `internal/growthtui`는 순수 함수형 Model-Update-View를 담당합니다. `progress.Reporter`가 TUI/평문을 분리한 것과 같은 철학으로, 동일한 차트 코드가 데모·실 API 데이터 양쪽에 그대로 쓰입니다.

### `version` — 빌드 정보 출력

```bash
go-cli-app-template version   # 버전 · 커밋 · 빌드일자 · Go 버전 · OS/Arch
go-cli-app-template --version # 버전만 간단히
```

버전 값은 소스에 박지 않고 빌드 시점에 `ldflags`로 주입됩니다(`cmd/version.go`의 `version`/`commit`/`date`). `make build`·GoReleaser·Dockerfile이 모두 동일한 경로로 값을 채우므로 git 태그·커밋과 항상 일치합니다.

## 테스트 · 린트 · 배포

```bash
make test          # go test -race ./...
make lint          # golangci-lint (.golangci.yml)
make release-snapshot   # GoReleaser 로컬 스냅샷
```

- **테스트:** `internal/progress`의 `RecordingReporter`(이벤트 기록용 Reporter)를 사용하면 터미널 없이 핸들러의 진행 이벤트를 검증할 수 있습니다. `app/handler/handler_test.go`가 정상 경로와 취소 경로 예시를 담고 있습니다.
- **CI:** `.github/workflows/ci.yml`이 push/PR마다 build·test·coverage(Codecov)·lint를 실행합니다.
- **배포:** `v*` 태그를 push하면 `.github/workflows/release.yml`이 GoReleaser를 돌려 멀티플랫폼 바이너리, `.deb`/`.rpm`/`.apk` 패키지, 셸 완성 스크립트를 만듭니다(`.goreleaser.yaml`). Homebrew tap은 `skip_upload`로 비활성 상태이며, `OWNER/homebrew-tap` 저장소를 만든 뒤 활성화하세요.
- **Docker:** `Dockerfile`은 distroless(`nonroot`) 기반 정적 바이너리 이미지를 만듭니다.

  ```bash
  docker build -t go-cli-app-template .
  docker run --rm go-cli-app-template version
  ```

## 프로젝트 구조

```
.
├── main.go                      # 진입점 — cmd.Execute() 호출
├── cmd/
│   ├── root.go                  # 루트 Cobra 명령어
│   ├── run.go                   # run 서브커맨드 + TTY 감지/폴백 로직
│   ├── tui.go                   # tui 서브커맨드 — 대화형 TUI 진입점
│   ├── growth.go                # growth 서브커맨드 — 유튜브 성장 차트 TUI 진입점
│   └── version.go               # version 서브커맨드 + ldflags 빌드 메타데이터
├── app/
│   ├── app.go                   # 앱 전역 상태 홀더(플레이스홀더)
│   ├── handler/
│   │   ├── handler.go           # SampleHandler — 데모 파이프라인 로직
│   │   └── scenarios.go         # 상황별 샘플 시나리오 레지스트리 + 핸들러들
│   └── client/
│       └── client.go            # resty 기반 HTTP 클라이언트 래퍼
├── internal/
│   ├── progress/
│   │   ├── reporter.go          # Reporter / Handler 인터페이스, Step 모델
│   │   ├── events.go            # Bubble Tea 메시지 타입
│   │   ├── plain.go             # PlainReporter — 평문 라인 출력
│   │   ├── tui.go               # Model(MVU) + TUIReporter — Bubble Tea TUI
│   │   └── recording.go         # RecordingReporter — 테스트용 이벤트 기록 Reporter
│   ├── tui/                     # 대화형 터미널 프로그램 샘플
│   │   ├── model.go             # 대화형 Model + 순수 상태 전이(테스트 대상)
│   │   └── view.go              # lipgloss 렌더링(View)
│   ├── youtube/                 # 유튜브 도메인 — Provider(데모·API)·스냅샷 저장소·성장 분석
│   │   ├── types.go             # Target·Snapshot·Series·History 모델
│   │   ├── provider.go          # Provider 인터페이스(데이터 출처 추상화)
│   │   ├── demo.go              # 결정론적 합성 데이터 생성기(키 불필요)
│   │   ├── api.go               # YouTube Data API v3 클라이언트(스냅샷 누적)
│   │   ├── store.go             # 타깃별 히스토리 JSON 영속화(원자적 저장)
│   │   └── story.go             # 성장 스토리 분석(마일스톤·최대 증가·일 평균)
│   ├── chart/                   # 터미널 차트 렌더러(외부 의존성 없음)
│   │   ├── canvas.go            # Braille 점 캔버스(2×4 서브셀, Bresenham 선)
│   │   ├── linechart.go         # 축·눈금이 있는 라인 차트
│   │   ├── sparkline.go         # 한 줄짜리 스파크라인
│   │   └── format.go            # 숫자 축약(1.2K·3.4M)·증감 포맷
│   └── growthtui/               # 유튜브 성장 차트 대화형 TUI
│       ├── model.go             # Model + 순수 상태 전이(지표·타깃·기간 전환)
│       └── view.go              # 화면 렌더링 + 정적 리포트(RenderStatic)
├── Makefile                     # build/test/lint/release 공통 타깃
├── Dockerfile                   # distroless nonroot 멀티스테이지 이미지
├── .goreleaser.yaml             # GoReleaser 릴리스 설정
├── .golangci.yml                # golangci-lint 설정
└── .github/workflows/           # ci.yml (build·test·lint) · release.yml (GoReleaser)
```

## 아키텍처

### Reporter 추상화

진행 상황 보고는 `internal/progress/reporter.go`의 인터페이스로 추상화되어 있습니다.

```go
type Reporter interface {
    StartStep(name string, total int)
    Advance()
    CompleteStep()
    Fail(err error)
    Done()
}

type Handler interface {
    Handle(ctx context.Context, r Reporter) error
}
```

`Handler`(작업 로직)는 `Reporter` 인터페이스만 알면 됩니다. 구현체는 두 가지입니다.

- **`TUIReporter`** (`tui.go`): 이벤트를 Bubble Tea 메시지로 변환해 `Program.Send()`로 전달합니다. 핸들러는 별도 고루틴에서 실행되고, TUI는 메인 고루틴에서 Model-Update-View 루프를 돕니다.
- **`PlainReporter`** (`plain.go`): 동일한 호출을 `io.Writer`로의 라인 출력으로 변환합니다. 동시 호출에 대비해 뮤텍스로 보호됩니다.

`cmd/run.go`가 TTY 여부에 따라 둘 중 하나를 골라 주입하므로, 새 출력 방식(예: JSON 로그)을 추가하려면 `Reporter`를 새로 구현하기만 하면 됩니다.

### 자신만의 로직 추가하기

`app/handler/scenarios.go`의 시나리오들을 참고해 `Reporter`를 호출하는 핸들러를 작성하세요. 각 핸들러는 `Handle(ctx, Reporter) error`만 구현하면 되고, `scenarios.go`의 `scenarios` 레지스트리에 한 줄 추가하면 곧바로 `run <이름>` / `run --list`에 노출됩니다. 새 서브커맨드가 필요하면 `cmd/`에 추가해 연결하면 됩니다. 외부 API를 호출해야 하면 `app/client`의 resty 래퍼를 사용하세요.

```go
client := client.NewClient("https://api.example.com")
resp, err := client.R().Get("/v1/items")
```

## 주요 의존성

| 패키지 | 용도 |
| --- | --- |
| [spf13/cobra](https://github.com/spf13/cobra) | CLI 명령어 구조 |
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | TUI 프레임워크 (Elm/MVU 아키텍처) |
| [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles) | 스피너 · 진행 바 컴포넌트 |
| [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) | 터미널 스타일링 |
| [go-resty/resty](https://github.com/go-resty/resty) | HTTP 클라이언트 |
| [mattn/go-isatty](https://github.com/mattn/go-isatty) | TTY 감지 |
| [stretchr/testify](https://github.com/stretchr/testify) | 테스트 어서션 |

## 이 템플릿으로 새 프로젝트 시작하기

모듈 경로는 플레이스홀더 `github.com/OWNER/go-cli-app-template`로 설정되어 있습니다. `OWNER`(및 원하면 저장소/바이너리 이름)를 실제 값으로 치환하세요.

```bash
# OWNER 를 실제 GitHub 사용자/조직명으로 일괄 치환
grep -rl 'OWNER/go-cli-app-template' . --exclude-dir=.git | \
  xargs sed -i '' 's#OWNER/go-cli-app-template#myname/myapp#g'   # Linux: sed -i 없이 ''
go mod tidy
```

치환 대상: `go.mod`, 모든 `.go` import, `.goreleaser.yaml`/`Dockerfile`/`Makefile`의 `ldflags` 패키지 경로, Homebrew tap의 `owner`.

그 다음:

1. `cmd/root.go`의 `Use` / `Short` / `Long` 설명을 갱신합니다.
2. `SampleHandler`를 실제 작업 로직으로 교체합니다.
3. 릴리스를 쓰려면 GitHub에 `CODECOV_TOKEN` 시크릿(선택)과, Homebrew 배포 시 `OWNER/homebrew-tap` 저장소를 준비합니다.
