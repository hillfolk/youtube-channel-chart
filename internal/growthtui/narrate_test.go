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

// channelHistoryFull builds 30 days of steadily-growing channel snapshots so the
// full render path (Analyze → narrate → timeline → storyBlock) has real data.
func channelHistoryFull() youtube.History {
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

func TestNarrateOpeningHasNoLeadingMic(t *testing.T) {
	// The view header already shows 🎤; the narration must not add a second one.
	got := narrate(explosiveStory(), youtube.MetricSubscribers).PlainText()
	if strings.HasPrefix(got, "🎤") {
		t.Errorf("narration should not start with 🎤 (header already has it), got: %s", got)
	}
	if !strings.HasPrefix(got, "자,") {
		t.Errorf("narration should open with \"자,\", got: %s", got)
	}
}

func TestTimelineSingleMilestoneShowsTrophy(t *testing.T) {
	st := youtube.Story{Milestones: []youtube.Milestone{{Value: 1000, At: ymd(2026, 1, 2)}}}
	tl := timeline(st)
	if len(tl.Markers) != 1 {
		t.Fatalf("want 1 marker, got %d", len(tl.Markers))
	}
	if !strings.HasPrefix(tl.Markers[0], "🏆") {
		t.Errorf("a lone milestone is an achievement and should show 🏆, got: %q", tl.Markers[0])
	}
	if strings.HasPrefix(tl.Markers[0], "🏁") {
		t.Errorf("a lone milestone should not show the start flag 🏁, got: %q", tl.Markers[0])
	}
}

func TestRenderStaticIncludesCasterStory(t *testing.T) {
	m := NewModel([]youtube.History{channelHistoryFull()}).WithSize(80, 30)
	out := m.RenderStatic()
	if !strings.Contains(out, "🎤") {
		t.Errorf("expected caster header in rendered output:\n%s", out)
	}
	if !strings.Contains(out, "구독자") {
		t.Errorf("expected Korean caster narration in output:\n%s", out)
	}
}
