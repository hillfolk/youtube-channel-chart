# go-cli-app-template

[한국어](README.md) · **English**

A starting point for new Go CLI applications. It ships with a [Cobra](https://github.com/spf13/cobra)-based command structure, a [Bubble Tea](https://github.com/charmbracelet/bubbletea) progress TUI, and an automatic fallback to plain output when stdout is not a terminal. On top of that it adds a `version` command, unit tests, golangci-lint, GitHub Actions CI, multi-platform releases via [GoReleaser](https://goreleaser.com), and a hardened Docker image — so you can start a production pipeline right after cloning.

## Purpose

This template provides the boilerplate you rebuild for every CLI — command routing, progress reporting, output decoupling, an HTTP client, and signal handling. The core design is the **separation of output from business logic**.

- Work logic depends only on the `progress.Reporter` interface, so it knows nothing about how output is rendered.
- The same logic renders as an interactive TUI in a terminal and as plain logs in CI / pipes.

## Requirements

- Go 1.26 or later

## Build & Install

```bash
# tidy dependencies
go mod tidy

# build with the Makefile (injects version metadata automatically)
make build

# or build directly
go build -o bin/go-cli-app-template .

# or run directly
go run . run
```

Common tasks live in the `Makefile`; run `make help` to list every target.

| Target | Description |
| --- | --- |
| `make build` | Build into `bin/`, injecting version/commit/date via `ldflags` |
| `make test` | Run tests with the race detector |
| `make test-cover` | Write a coverage profile and print the total |
| `make lint` | Run golangci-lint |
| `make release-snapshot` | Build a local GoReleaser snapshot |

## Usage

### `run` — execute a situational sample scenario

`run` executes a **situational sample scenario** with progress reporting. With no argument it runs the default `pipeline` scenario; pass a scenario name to run another. Every scenario depends only on the `progress.Reporter` interface, so the same logic renders as a TUI in a terminal and as plain output in CI, unchanged.

```bash
# list the available scenarios
go-cli-app-template run --list

# run the default scenario (pipeline) as a TUI
go-cli-app-template run

# run a specific scenario
go-cli-app-template run fanout

# force plain output (useful in CI)
go-cli-app-template run migrate --no-tui
```

| Scenario | Situation | Pattern it demonstrates |
| --- | --- | --- |
| `pipeline` | Sequential multi-step work | Four-step pipeline `fetch → transform → validate → publish` |
| `download` | Single long-running task | One step with a large item count (chunked-download style bar) |
| `fanout` | Parallel processing | Many workers advancing **one** shared bar (Reporter is concurrency-safe) |
| `retry` | Transient-failure recovery | Resilient control flow: retry with exponential backoff, then succeed |
| `failure` | The error path | Fails partway, reports `Fail`, surfaces the error with a non-zero exit code |
| `migrate` | Large batch job | Multi-phase ETL `export → transform → load → verify` |

| Flag | Description |
| --- | --- |
| `--list` | List the available scenarios and exit. |
| `--no-tui` | Disable the TUI and force plain output to stderr. |

The output mode is selected automatically:

- **stdout is a terminal** and `--no-tui` is not set → Bubble Tea TUI (spinner · progress bar · per-step checks)
- otherwise (pipe, redirect, CI, `--no-tui`) → plain line output to stderr

You can cancel at any time with `q` / `ctrl-c` / `esc`, or `SIGINT` · `SIGTERM`; the cancellation propagates to the handler through `context`.

### `tui` — interactive terminal-program sample

`tui` is a small, keyboard-driven **to-do program**. Where `run` shows a
**non-interactive** progress TUI driven from the outside, `tui` shows the other
side of Bubble Tea — an **interactive Model-Update-View loop** whose state
changes in response to key presses.

```bash
go-cli-app-template tui
```

| Key | Action |
| --- | --- |
| `↑` / `↓` (or `k` / `j`) | move the cursor |
| `space` / `enter` | toggle the selected task |
| `a` | enter add mode (type a title → `enter` to commit · `esc` to cancel) |
| `d` / `x` | delete the selected task |
| `q` / `esc` / `ctrl+c` | quit |

Being interactive, it needs a **terminal (TTY)** and errors out when stdout is
not one (pipes, redirects, CI). The state transitions (`moveUp`, `toggle`,
`addTask`, …) are pure functions with no `tea` dependency, so the program logic
is unit-tested by injecting key presses without ever starting a terminal
program — see `internal/tui/model_test.go`.

### `growth` — YouTube channel/video growth-story chart (TUI)

`growth` visualises how a specific **YouTube channel or video** has grown over time, right inside the terminal, as a **chart**. It plots metrics (subscribers, views, likes, …) with a Braille line chart and narrates the **growth story** alongside it: when round-number milestones were crossed, the single biggest day, and the average daily gain.

```bash
# Explore immediately with no API key — deterministic sample data
go-cli-app-template growth --demo

# A real channel/video (handle, channel id, video id, or full URL all work)
go-cli-app-template growth @mkbhd
go-cli-app-template growth "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
go-cli-app-template growth UCBJycsmduvYEL83R_U4JriQ @LinusTechTips   # several at once

# Static report instead of the interactive TUI (CI / pipes)
go-cli-app-template growth --demo --no-tui
```

| Key | Action |
| --- | --- |
| `←` / `→` (or `h` / `l`) | switch metric (subscribers ↔ views ↔ …) |
| `tab` / `[` / `]` | switch between targets |
| `1`–`4` or `r` | switch time range (All · 90d · 30d · 7d) |
| `q` / `esc` / `ctrl+c` | quit |

| Flag | Description |
| --- | --- |
| `--demo` | use generated sample data, no API key (auto-on when no target/key is given). |
| `--no-tui` | print a static report instead of the interactive TUI. |
| `--record` | persist each run's snapshot to disk to accumulate a time series. |
| `--metric` | metric to focus first (`subscribers`/`views`/`videos`/`likes`/`comments`). |
| `--api-key` | YouTube Data API key (or set `YOUTUBE_API_KEY`). |
| `--data-dir` | where histories are stored (default: `ytgrowth/` under the user config dir). |

> **About the data source.** The official YouTube Data API only returns *current* statistics, never a historical time series. A real growth history is therefore built up by running with `--record` **once per day over time**, accumulating snapshots (the first run is a single point; later runs fill in the curve). To explore the UI with no key, use `--demo` — it deterministically generates a complete sample history with no network and no key.

`internal/youtube` owns the data source (`Provider`), `internal/chart` owns rendering (Braille canvas, line chart, sparkline), and `internal/growthtui` owns the pure Model-Update-View. Just like `progress.Reporter` separates TUI from plain output, the same chart code draws both demo and live-API data unchanged.

### `version` — print build info

```bash
go-cli-app-template version   # version · commit · build date · Go version · OS/Arch
go-cli-app-template --version # just the version
```

Version values are not baked into the source; they are injected at build time via `ldflags` (`version`/`commit`/`date` in `cmd/version.go`). `make build`, GoReleaser, and the Dockerfile all fill them through the same path, so they always match the git tag and commit.

## Test · Lint · Release

```bash
make test          # go test -race ./...
make lint          # golangci-lint (.golangci.yml)
make release-snapshot   # local GoReleaser snapshot
```

- **Tests:** the `RecordingReporter` in `internal/progress` (an event-recording Reporter) lets you assert a handler's progress events without a terminal. See `app/handler/handler_test.go` for happy-path and cancellation examples.
- **CI:** `.github/workflows/ci.yml` runs build · test · coverage (Codecov) · lint on every push/PR.
- **Release:** pushing a `v*` tag triggers `.github/workflows/release.yml`, which runs GoReleaser to produce multi-platform binaries, `.deb`/`.rpm`/`.apk` packages, and shell completion scripts (`.goreleaser.yaml`). The Homebrew tap is disabled via `skip_upload`; create an `OWNER/homebrew-tap` repo and enable it.
- **Docker:** the `Dockerfile` builds a distroless (`nonroot`) static-binary image.

  ```bash
  docker build -t go-cli-app-template .
  docker run --rm go-cli-app-template version
  ```

## Project Layout

```
.
├── main.go                      # entry point — calls cmd.Execute()
├── cmd/
│   ├── root.go                  # root Cobra command
│   ├── run.go                   # run subcommand + TTY detection / fallback
│   ├── tui.go                   # tui subcommand — interactive TUI entry point
│   ├── growth.go                # growth subcommand — YouTube growth-chart TUI entry point
│   └── version.go               # version subcommand + ldflags build metadata
├── app/
│   ├── app.go                   # app-wide state holder (placeholder)
│   ├── handler/
│   │   ├── handler.go           # SampleHandler — demo pipeline logic
│   │   └── scenarios.go         # situational sample scenario registry + handlers
│   └── client/
│       └── client.go            # resty-based HTTP client wrapper
├── internal/
│   ├── progress/
│   │   ├── reporter.go          # Reporter / Handler interfaces, Step model
│   │   ├── events.go            # Bubble Tea message types
│   │   ├── plain.go             # PlainReporter — plain line output
│   │   ├── tui.go               # Model (MVU) + TUIReporter — Bubble Tea TUI
│   │   └── recording.go         # RecordingReporter — event-recording Reporter for tests
│   ├── tui/                     # interactive terminal-program sample
│   │   ├── model.go             # interactive Model + pure state transitions (tested)
│   │   └── view.go              # lipgloss rendering (View)
│   ├── youtube/                 # YouTube domain — Provider (demo/API), snapshot store, growth analysis
│   │   ├── types.go             # Target/Snapshot/Series/History models
│   │   ├── provider.go          # Provider interface (data-source seam)
│   │   ├── demo.go              # deterministic synthetic data generator (no key)
│   │   ├── api.go               # YouTube Data API v3 client (accumulates snapshots)
│   │   ├── store.go             # per-target history JSON persistence (atomic)
│   │   └── story.go             # growth-story analysis (milestones, biggest jump, per-day)
│   ├── chart/                   # terminal chart renderer (no external deps)
│   │   ├── canvas.go            # Braille dot canvas (2×4 sub-cell, Bresenham lines)
│   │   ├── linechart.go         # line chart with axes and ticks
│   │   ├── sparkline.go         # single-line sparkline
│   │   └── format.go            # number abbreviation (1.2K/3.4M) + delta formatting
│   └── growthtui/               # interactive YouTube growth-chart TUI
│       ├── model.go             # Model + pure state transitions (metric/target/range)
│       └── view.go              # screen rendering + static report (RenderStatic)
├── Makefile                     # build/test/lint/release targets
├── Dockerfile                   # distroless nonroot multi-stage image
├── .goreleaser.yaml             # GoReleaser release config
├── .golangci.yml                # golangci-lint config
└── .github/workflows/           # ci.yml (build·test·lint) · release.yml (GoReleaser)
```

## Architecture

### The Reporter abstraction

Progress reporting is abstracted behind interfaces in `internal/progress/reporter.go`.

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

The `Handler` (work logic) only needs to know the `Reporter` interface. There are two implementations:

- **`TUIReporter`** (`tui.go`): converts events into Bubble Tea messages and delivers them via `Program.Send()`. The handler runs in a separate goroutine while the TUI drives the Model-Update-View loop on the main goroutine.
- **`PlainReporter`** (`plain.go`): translates the same calls into line output to an `io.Writer`, guarded by a mutex for concurrent calls.

`cmd/run.go` picks and injects one of them based on whether stdout is a TTY, so adding a new output style (e.g. JSON logs) is just a matter of implementing `Reporter`.

### Adding your own logic

Use the scenarios in `app/handler/scenarios.go` as a reference: write a handler that only needs to implement `Handle(ctx, Reporter) error`, then add one line to the `scenarios` registry in `scenarios.go` to expose it via `run <name>` / `run --list`. Add a new subcommand under `cmd/` if you need one. If you need to call an external API, use the resty wrapper in `app/client`.

```go
client := client.NewClient("https://api.example.com")
resp, err := client.R().Get("/v1/items")
```

## Key Dependencies

| Package | Purpose |
| --- | --- |
| [spf13/cobra](https://github.com/spf13/cobra) | CLI command structure |
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | TUI framework (Elm/MVU architecture) |
| [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles) | spinner · progress bar components |
| [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) | terminal styling |
| [go-resty/resty](https://github.com/go-resty/resty) | HTTP client |
| [mattn/go-isatty](https://github.com/mattn/go-isatty) | TTY detection |
| [stretchr/testify](https://github.com/stretchr/testify) | test assertions |

## Starting a new project from this template

The module path is set to the placeholder `github.com/OWNER/go-cli-app-template`. Replace `OWNER` (and optionally the repo/binary name) with your real values.

```bash
# Replace OWNER with your real GitHub user/org across the repo
grep -rl 'OWNER/go-cli-app-template' . --exclude-dir=.git | \
  xargs sed -i 's#OWNER/go-cli-app-template#myname/myapp#g'   # macOS: sed -i ''
go mod tidy
```

Replacement targets: `go.mod`, every `.go` import, the `ldflags` package path in `.goreleaser.yaml`/`Dockerfile`/`Makefile`, and the Homebrew tap `owner`.

Then:

1. Update the `Use` / `Short` / `Long` descriptions in `cmd/root.go`.
2. Replace `SampleHandler` with your real work logic.
3. For releases, set up a `CODECOV_TOKEN` secret (optional) and an `OWNER/homebrew-tap` repo if you want Homebrew distribution.
