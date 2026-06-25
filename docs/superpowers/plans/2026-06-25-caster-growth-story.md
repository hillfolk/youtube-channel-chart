# 캐스터 성장 중계 (Caster Growth Story) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** YouTube 성장 스토리 TUI의 건조한 영어 불릿을, 한국어 중계 캐스터 서사 한 단락 + 마일스톤 여정 타임라인으로 교체한다.

**Architecture:** 분석 계층(`internal/youtube`)은 변경 없음 — `Analyze()`가 이미 모든 사실을 제공한다. 표현 계층(`internal/growthtui`)에만 순수 서사 빌더(`narrate.go`)를 새로 추가하고, `view.go`의 `storyBlock()`이 그 결과에 lipgloss 스타일을 입혀 렌더한다. 서사 생성과 스타일링을 분리해 터미널 없이 단위 테스트한다.

**Tech Stack:** Go, Bubble Tea, lipgloss. 기존 헬퍼 `internal/chart`(Humanize/Signed/HumanizeFloat)와 `internal/youtube`(Story/Analyze) 재사용.

## Global Constraints

- 모듈 경로 import 접두사: `github.com/OWNER/go-cli-app-template` (기존 파일과 동일하게 사용).
- 출력 언어: 캐스터 서사·타임라인은 한국어 고정. 주변 UI 라벨(`Now`/`Growth`/`Range`/footer)은 영어 유지 — 건드리지 않는다.
- `internal/youtube` 패키지는 수정 금지 (분석 계층 무변경).
- 새 export API를 늘리지 않는다 — 패키지 내부 타입/함수는 소문자.
- 숫자 표기는 반드시 `internal/chart`의 `Humanize`/`Signed`/`HumanizeFloat`를 통한다 (직접 포매팅 금지).
- 커밋 메시지 마지막 줄: `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`
- 각 작업 종료 시 `gofmt -w`로 포맷하고 `go build ./...` 통과 확인.

## File Structure

| 파일 | 책임 |
| --- | --- |
| `internal/growthtui/narrate.go` (신규) | 순수 서사/타임라인 빌더. lipgloss import 금지. `narrate()`, `timeline()`, 한국어 지표명, 흥분도 사인오프. |
| `internal/growthtui/narrate_test.go` (신규) | `narrate()`/`timeline()` 단위 테스트 + 렌더 스모크 테스트. |
| `internal/growthtui/view.go` (수정) | `storyBlock()` 재작성, `hypeStyle` 추가, `renderTimeline()` 헬퍼 추가. |

---

### Task 1: 캐스터 서사 빌더 (narrate)

**Files:**
- Create: `internal/growthtui/narrate.go`
- Test: `internal/growthtui/narrate_test.go`

**Interfaces:**
- Consumes: `youtube.Story`, `youtube.Metric`, `youtube.Point`, `youtube.Jump`, `youtube.Milestone` (전부 기존 export); `chart.Humanize`, `chart.Signed` (기존).
- Produces:
  - `type segment struct { Text string; Key bool }`
  - `type narration struct { segments []segment }` 및 `func (n narration) PlainText() string`
  - `func narrate(st youtube.Story, m youtube.Metric) narration`
  - `func signOffKO(st youtube.Story) string`, `func monthDayKO(t time.Time) string`, `func metricLabelKO(m youtube.Metric) string`

- [ ] **Step 1: Write the failing tests**

Create `internal/growthtui/narrate_test.go`:

```go
package growthtui

import (
	"strings"
	"testing"
	"time"

	"github.com/OWNER/go-cli-app-template/internal/youtube"
)

func ymd(y int, mo time.Month, d int) time.Time {
	return time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
}

// explosiveStory is a channel that 100×'d from 1K to 100K in five months.
func explosiveStory() youtube.Story {
	return youtube.Story{
		Metric:      youtube.MetricSubscribers,
		Start:       youtube.Point{At: ymd(2026, 1, 2), Value: 1000},
		End:         youtube.Point{At: ymd(2026, 6, 2), Value: 100000},
		Span:        ymd(2026, 6, 2).Sub(ymd(2026, 1, 2)),
		TotalGrowth: 99000,
		GrowthPct:   9900,
		PerDay:      660,
		Peak:        youtube.Point{At: ymd(2026, 6, 2), Value: 100000},
		BiggestJump: youtube.Jump{
			From:  youtube.Point{At: ymd(2026, 5, 1), Value: 40000},
			To:    youtube.Point{At: ymd(2026, 5, 2), Value: 45200},
			Delta: 5200,
		},
		Milestones: []youtube.Milestone{
			{Value: 1000, At: ymd(2026, 1, 2)},
			{Value: 100000, At: ymd(2026, 6, 2)},
		},
	}
}

func declineStory() youtube.Story {
	return youtube.Story{
		Metric:      youtube.MetricViews,
		Start:       youtube.Point{At: ymd(2026, 1, 1), Value: 5000},
		End:         youtube.Point{At: ymd(2026, 2, 1), Value: 4000},
		Span:        ymd(2026, 2, 1).Sub(ymd(2026, 1, 1)),
		TotalGrowth: -1000,
		GrowthPct:   -20,
		PerDay:      -32,
	}
}

func TestNarrateExplosiveGrowthHitsTheBeats(t *testing.T) {
	got := narrate(explosiveStory(), youtube.MetricSubscribers).PlainText()
	for _, want := range []string{"구독자", "1월 2일", "+5.2K", "5월 2일", "100K 돌파", "역대급"} {
		if !strings.Contains(got, want) {
			t.Errorf("narration missing %q\n got: %s", want, got)
		}
	}
}

func TestNarrateMarksKeyNumbers(t *testing.T) {
	n := narrate(explosiveStory(), youtube.MetricSubscribers)
	var keys []string
	for _, s := range n.segments {
		if s.Key {
			keys = append(keys, s.Text)
		}
	}
	joined := strings.Join(keys, "|")
	for _, want := range []string{"1K", "+5.2K", "100K", "+99K"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected key number %q, key segs: %v", want, keys)
		}
	}
}

func TestNarrateDeclineGetsWarmSignOff(t *testing.T) {
	got := narrate(declineStory(), youtube.MetricViews).PlainText()
	if !strings.Contains(got, "조회수") {
		t.Errorf("expected Korean metric name, got: %s", got)
	}
	if strings.Contains(got, "역대급") {
		t.Errorf("decline should not be hyped: %s", got)
	}
	if !strings.Contains(got, "반등") {
		t.Errorf("expected warm/comeback sign-off, got: %s", got)
	}
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./internal/growthtui/ -run TestNarrate -v`
Expected: FAIL — `undefined: narrate` (compile error).

- [ ] **Step 3: Write the implementation**

Create `internal/growthtui/narrate.go`:

```go
package growthtui

import (
	"fmt"
	"strings"
	"time"

	"github.com/OWNER/go-cli-app-template/internal/chart"
	"github.com/OWNER/go-cli-app-template/internal/youtube"
)

// metricKO maps a metric to its Korean display name for the caster narration.
// The surrounding TUI labels stay English; only the spoken story is localised.
var metricKO = map[youtube.Metric]string{
	youtube.MetricSubscribers: "구독자",
	youtube.MetricViews:       "조회수",
	youtube.MetricVideos:      "영상",
	youtube.MetricLikes:       "좋아요",
	youtube.MetricComments:    "댓글",
}

func metricLabelKO(m youtube.Metric) string {
	if s, ok := metricKO[m]; ok {
		return s
	}
	return string(m)
}

// segment is one run of caster text. Key marks a number worth emphasising; the
// view renders Key segments bold + bright and plain prose muted.
type segment struct {
	Text string
	Key  bool
}

// narration is the caster's spoken story: an ordered list of segments already
// interleaved with inline emoji but free of any terminal styling, so it can be
// asserted on directly in tests.
type narration struct {
	segments []segment
}

// PlainText flattens the narration into one unstyled string.
func (n narration) PlainText() string {
	var b strings.Builder
	for _, s := range n.segments {
		b.WriteString(s.Text)
	}
	return b.String()
}

// monthDayKO formats a date as "6월 2일" for the caster's play-by-play.
func monthDayKO(t time.Time) string {
	return fmt.Sprintf("%d월 %d일", int(t.Month()), t.Day())
}

// signOffKO is the caster's closing line; its energy scales with how the
// channel actually did — a roar for explosive growth, warmth for a decline.
func signOffKO(st youtube.Story) string {
	switch {
	case st.TotalGrowth < 0:
		return "지금은 숨 고르는 구간입니다. 다음 반등을 노려보죠!"
	case st.GrowthPct >= 100:
		return "이건 역대급입니다!"
	case st.GrowthPct >= 25:
		return "아주 좋은 흐름이에요!"
	default:
		return "꾸준함이 빛나는 경기였습니다."
	}
}

// narrate turns an analysed Story into the caster's spoken narration: a quiet
// opening, the turning point (biggest single-day jump), the climax (most recent
// milestone), and a sign-off whose excitement scales with overall growth.
func narrate(st youtube.Story, m youtube.Metric) narration {
	name := metricLabelKO(m)
	var segs []segment
	plain := func(s string) { segs = append(segs, segment{Text: s}) }
	key := func(s string) { segs = append(segs, segment{Text: s, Key: true}) }

	// Opening: where the story starts.
	plain(fmt.Sprintf("🎤 자, %s 중계 들어갑니다! %s, 조용히 ", name, monthDayKO(st.Start.At)))
	key(chart.Humanize(st.Start.Value))
	plain("에서 출발했는데요—")

	// Turning point: the biggest single-day jump, if there was one.
	if st.BiggestJump.Delta > 0 {
		plain(fmt.Sprintf(" 🔥 %s, 하루 만에 ", monthDayKO(st.BiggestJump.To.At)))
		key(chart.Signed(st.BiggestJump.Delta))
		plain("가 터집니다!")
	}

	// Climax: the most recent milestone crossed.
	if len(st.Milestones) > 0 {
		last := st.Milestones[len(st.Milestones)-1]
		plain(fmt.Sprintf(" 그리고 %s, 🏆 ", monthDayKO(last.At)))
		key(chart.Humanize(last.Value))
		plain(" 돌파!")
	}

	// Sign-off: total growth plus an excitement adjective scaled to the result.
	days := int(st.Span.Hours()/24 + 0.5)
	plain(fmt.Sprintf(" %d일 만에 ", days))
	key(chart.Signed(st.TotalGrowth))
	plain(", " + signOffKO(st))

	return narration{segments: segs}
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gofmt -w internal/growthtui/narrate.go internal/growthtui/narrate_test.go && go test ./internal/growthtui/ -run TestNarrate -v`
Expected: PASS (3 tests).

- [ ] **Step 5: Commit**

```bash
git add internal/growthtui/narrate.go internal/growthtui/narrate_test.go
git commit -m "feat(growthtui): add Korean caster narration builder

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 2: 마일스톤 여정 타임라인 빌더 (timeline)

**Files:**
- Modify: `internal/growthtui/narrate.go` (append)
- Test: `internal/growthtui/narrate_test.go` (append)

**Interfaces:**
- Consumes: `youtube.Story.Milestones` ([]youtube.Milestone), 기존 `lastN[T]` 헬퍼 (view.go에 정의됨), `chart.Humanize`.
- Produces:
  - `const maxMilestones = 7`
  - `type timelineRow struct { Markers []string; Dates []string }` 및 `func (t timelineRow) Empty() bool`
  - `func timeline(st youtube.Story) timelineRow`

- [ ] **Step 1: Write the failing tests**

Append to `internal/growthtui/narrate_test.go`:

```go
func TestTimelineKeepsRecentMilestonesWithFlags(t *testing.T) {
	tl := timeline(explosiveStory())
	if tl.Empty() {
		t.Fatal("expected a non-empty timeline")
	}
	if !strings.HasPrefix(tl.Markers[0], "🏁") {
		t.Errorf("first marker should carry the start flag: %q", tl.Markers[0])
	}
	last := tl.Markers[len(tl.Markers)-1]
	if !strings.HasPrefix(last, "🏆") {
		t.Errorf("last marker should carry the trophy: %q", last)
	}
	if len(tl.Dates) != len(tl.Markers) {
		t.Errorf("dates and markers must align 1:1, got %d vs %d", len(tl.Dates), len(tl.Markers))
	}
}

func TestTimelineTruncatesToMostRecent(t *testing.T) {
	var ms []youtube.Milestone
	for i := 1; i <= 10; i++ {
		ms = append(ms, youtube.Milestone{Value: int64(i) * 1000, At: ymd(2026, 1, i)})
	}
	tl := timeline(youtube.Story{Milestones: ms})
	if len(tl.Markers) != maxMilestones {
		t.Errorf("want %d markers, got %d", maxMilestones, len(tl.Markers))
	}
	// Truncation keeps the most recent, so the last value (10000) must survive.
	if !strings.Contains(tl.Markers[len(tl.Markers)-1], "10K") {
		t.Errorf("expected most recent milestone retained: %v", tl.Markers)
	}
}

func TestTimelineEmptyWhenNoMilestones(t *testing.T) {
	if !timeline(youtube.Story{}).Empty() {
		t.Error("expected empty timeline for a story with no milestones")
	}
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./internal/growthtui/ -run TestTimeline -v`
Expected: FAIL — `undefined: timeline`.

- [ ] **Step 3: Write the implementation**

Append to `internal/growthtui/narrate.go`:

```go
// maxMilestones caps how many milestone crossings the journey line shows so a
// long history stays on a single row; the most recent ones win.
const maxMilestones = 7

// timelineRow is the milestone journey: a marker line ("🏁 1K", "100K", …) and
// a date line aligned 1:1 with it. Empty when there are no milestones.
type timelineRow struct {
	Markers []string
	Dates   []string
}

func (t timelineRow) Empty() bool { return len(t.Markers) == 0 }

// timeline builds the journey from a Story's milestones, flagging the first
// crossing with 🏁 and the latest with 🏆.
func timeline(st youtube.Story) timelineRow {
	ms := lastN(st.Milestones, maxMilestones)
	if len(ms) == 0 {
		return timelineRow{}
	}
	row := timelineRow{
		Markers: make([]string, len(ms)),
		Dates:   make([]string, len(ms)),
	}
	for i, m := range ms {
		label := chart.Humanize(m.Value)
		switch {
		case i == 0:
			label = "🏁 " + label
		case i == len(ms)-1:
			label = "🏆 " + label
		}
		row.Markers[i] = label
		row.Dates[i] = fmt.Sprintf("%d/%d", int(m.At.Month()), m.At.Day())
	}
	return row
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gofmt -w internal/growthtui/narrate.go && go test ./internal/growthtui/ -run TestTimeline -v`
Expected: PASS (3 tests).

- [ ] **Step 5: Commit**

```bash
git add internal/growthtui/narrate.go internal/growthtui/narrate_test.go
git commit -m "feat(growthtui): add milestone journey timeline builder

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 3: storyBlock 재작성 — 캐스터 + 타임라인 렌더링

**Files:**
- Modify: `internal/growthtui/view.go` (style vars block; `storyBlock()`; add `renderTimeline()`)
- Test: `internal/growthtui/narrate_test.go` (append render smoke test)

**Interfaces:**
- Consumes: `narrate()`, `timeline()`, `timelineRow` (Task 1·2); 기존 `headStyle`/`metaStyle`/`lastN`/`m.metric()`/`m.series()`; `youtube.Analyze`; `lipgloss`.
- Produces: 새 패키지 변수 `hypeStyle`; 새 함수 `func renderTimeline(t timelineRow) string`; 재작성된 `func (m Model) storyBlock() string`.

- [ ] **Step 1: Write the failing render smoke test**

Append to `internal/growthtui/narrate_test.go`:

```go
// channelHistory builds 30 days of steadily-growing channel snapshots so the
// full render path (Analyze → narrate → timeline → storyBlock) has real data.
func channelHistory() youtube.History {
	h := youtube.History{Target: youtube.Target{Kind: youtube.KindChannel, Title: "Test"}}
	base := ymd(2026, 1, 1)
	for i := 0; i < 30; i++ {
		h.Snapshots = append(h.Snapshots, youtube.Snapshot{
			At: base.AddDate(0, 0, i),
			Metrics: map[youtube.Metric]int64{
				youtube.MetricSubscribers: int64(1000 + i*200),
				youtube.MetricViews:       int64(50000 + i*1000),
				youtube.MetricVideos:      int64(10 + i),
			},
		})
	}
	return h
}

func TestRenderStaticIncludesCasterStory(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory()}).WithSize(80, 30)
	out := m.RenderStatic()
	if !strings.Contains(out, "🎤") {
		t.Errorf("expected caster header in rendered output:\n%s", out)
	}
	if !strings.Contains(out, "구독자") {
		t.Errorf("expected Korean caster narration in output:\n%s", out)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/growthtui/ -run TestRenderStatic -v`
Expected: FAIL — output still contains the old English `Story` block, no "🎤"/"구독자".

- [ ] **Step 3a: Add the `hypeStyle` variable**

In `internal/growthtui/view.go`, inside the `var ( … )` style block (after `badStyle`), add:

```go
	hypeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11")) // bright yellow: key numbers
```

- [ ] **Step 3b: Replace `storyBlock()` and add `renderTimeline()`**

Replace the entire existing `func (m Model) storyBlock() string { … }` in `internal/growthtui/view.go` with:

```go
func (m Model) storyBlock() string {
	st := youtube.Analyze(m.series())
	var b strings.Builder
	b.WriteString(headStyle.Render("🎤 중계"))
	b.WriteString("\n")

	if !st.HasData() {
		b.WriteString(metaStyle.Render("  🎤 아직 중계할 경기가 시작 안 됐어요."))
		return b.String()
	}

	// Caster narration: emphasise the key numbers, wrap to the box width.
	var line strings.Builder
	for _, s := range narrate(st, m.metric()).segments {
		if s.Key {
			line.WriteString(hypeStyle.Render(s.Text))
		} else {
			line.WriteString(metaStyle.Render(s.Text))
		}
	}
	wrapW := m.width - 8
	if wrapW < 20 {
		wrapW = 20
	}
	para := lipgloss.NewStyle().Width(wrapW).Render(line.String())
	b.WriteString("  " + strings.ReplaceAll(para, "\n", "\n  "))

	// Milestone journey timeline.
	if tl := renderTimeline(timeline(st)); tl != "" {
		b.WriteString("\n\n" + tl)
	}

	return strings.TrimRight(b.String(), "\n")
}

// renderTimeline draws the milestone journey as two aligned lines: markers
// joined by arrows, with each date left-padded to sit under its marker.
func renderTimeline(t timelineRow) string {
	if t.Empty() {
		return ""
	}
	const sep = " ─▶ "
	sepW := lipgloss.Width(sep)

	var markerLine, dateLine strings.Builder
	markerLine.WriteString("  ")
	dateLine.WriteString("  ")
	for i, mk := range t.Markers {
		if i > 0 {
			markerLine.WriteString(metaStyle.Render(sep))
			dateLine.WriteString(strings.Repeat(" ", sepW))
		}
		markerLine.WriteString(headStyle.Render(mk))

		date := t.Dates[i]
		if pad := lipgloss.Width(mk) - lipgloss.Width(date); pad > 0 {
			date += strings.Repeat(" ", pad)
		}
		dateLine.WriteString(metaStyle.Render(date))
	}
	return markerLine.String() + "\n" + dateLine.String()
}
```

- [ ] **Step 4: Run the full package tests**

Run: `gofmt -w internal/growthtui/view.go && go test ./internal/growthtui/ -v`
Expected: PASS — all narrate/timeline/render tests plus the existing `model_test.go` tests.

- [ ] **Step 5: Build and sanity-check the whole module**

Run: `go build ./... && go test ./...`
Expected: build succeeds; all packages pass.

- [ ] **Step 6: Commit**

```bash
git add internal/growthtui/view.go internal/growthtui/narrate_test.go
git commit -m "feat(growthtui): render caster story and milestone timeline

Replaces the dry English Story bullets with a Korean sports-caster
narration paragraph and a 🏁…🏆 milestone journey line. Key numbers
are emphasised; both the interactive TUI and static output share the path.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Self-Review

**Spec coverage:**
- 서사형 문장 (캐스터) → Task 1 `narrate()`.
- 톤/캐릭터 + 흥분도 분기 → Task 1 `signOffKO()` (GrowthPct/TotalGrowth tier).
- 한국어 고정 + 한국어 지표명 → Task 1 `metricKO`/`metricLabelKO`.
- 인라인 이모지 (🎤🔥🏆) → Task 1 narrate 문구.
- 마일스톤 여정 타임라인 (🏁…🏆) → Task 2 `timeline()` + Task 3 `renderTimeline()`.
- 핵심 숫자 색/굵기 강조 → Task 1 `segment.Key` + Task 3 `hypeStyle`.
- 폴백 ("아직 중계할 경기가…") → Task 3 `HasData()` 분기.
- 정적·인터랙티브 공유 → Task 3은 `storyBlock()` 한 곳만 고침(`body()` 공유), Task 3 스모크 테스트가 `RenderStatic()` 경로 검증.
- `internal/youtube` 무변경 → 모든 작업이 `internal/growthtui`에만 한정. ✅

**Placeholder scan:** 모든 step에 실제 코드/명령/기대 출력 포함. TODO·"적절히 처리" 류 없음. ✅

**Type consistency:** `narrate()`→`narration{segments []segment}`; `segment.Key`는 Task 1 정의·Task 3 사용 일치. `timeline()`→`timelineRow{Markers,Dates}`·`Empty()`는 Task 2 정의·Task 3 사용 일치. `maxMilestones`, `hypeStyle`, `lastN`(기존 view.go) 명칭 일치. ✅
