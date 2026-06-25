package growthtui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OWNER/go-cli-app-template/internal/youtube"
)

func day(i int) time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i)
}

// channelHistory builds a channel history with `n` ascending daily snapshots.
func channelHistory(n int) youtube.History {
	h := youtube.History{Target: youtube.Target{Kind: youtube.KindChannel, ID: "UCx", Title: "Chan"}}
	for i := 0; i < n; i++ {
		h.Snapshots = append(h.Snapshots, youtube.Snapshot{
			At: day(i),
			Metrics: map[youtube.Metric]int64{
				youtube.MetricSubscribers: int64(100 + i*10),
				youtube.MetricViews:       int64(5000 + i*500),
				youtube.MetricVideos:      int64(10 + i),
			},
		})
	}
	return h
}

func videoHistory() youtube.History {
	return youtube.History{
		Target: youtube.Target{Kind: youtube.KindVideo, ID: "vid", Title: "Vid"},
		Snapshots: []youtube.Snapshot{
			{At: day(0), Metrics: map[youtube.Metric]int64{youtube.MetricViews: 1000, youtube.MetricLikes: 40}},
			{At: day(1), Metrics: map[youtube.Metric]int64{youtube.MetricViews: 2000, youtube.MetricLikes: 90}},
		},
	}
}

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func send(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	var model tea.Model = m
	for _, k := range keys {
		model, _ = model.Update(key(k))
	}
	got, ok := model.(Model)
	require.True(t, ok)
	return got
}

func TestMetricNavigation_Wraps(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory(10)})
	require.Equal(t, youtube.MetricSubscribers, m.metric())

	assert.Equal(t, youtube.MetricViews, send(t, m, "l").metric())
	assert.Equal(t, youtube.MetricVideos, send(t, m, "l", "l").metric())
	assert.Equal(t, youtube.MetricSubscribers, send(t, m, "l", "l", "l").metric(), "wraps to first")
	assert.Equal(t, youtube.MetricVideos, send(t, m, "h").metric(), "left from first wraps to last")
}

func TestTargetNavigation_ResetsMetricIndex(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory(10), videoHistory()})

	// Move to the 3rd metric of the channel, then switch target to the video.
	m = send(t, m, "l", "l") // MetricVideos (index 2)
	require.Equal(t, 2, m.mi)

	m = send(t, m, "tab") // → video target
	assert.Equal(t, 1, m.ti)
	assert.Equal(t, 0, m.mi, "metric index resets so it stays valid for the video's metric set")
	assert.Equal(t, youtube.MetricViews, m.metric())
}

func TestRange_CycleAndDirectSelect(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory(10)})
	require.Equal(t, "All", ranges[m.ri].Label)

	assert.Equal(t, "90d", ranges[send(t, m, "r").ri].Label)
	assert.Equal(t, "7d", ranges[send(t, m, "4").ri].Label)
	assert.Equal(t, "All", ranges[send(t, m, "1").ri].Label)
}

func TestFilterRange_KeepsRecentWindow(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory(100)})
	m = send(t, m, "4") // 7d

	s := m.series()
	// Daily points; the 7-day window includes the last 8 points (inclusive bound).
	assert.Len(t, s.Points, 8)
	last, _ := s.Last()
	assert.Equal(t, day(99), last.At)
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []string{"q", "esc", "ctrl+c"} {
		t.Run(k, func(t *testing.T) {
			km := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
			switch k {
			case "esc":
				km = tea.KeyMsg{Type: tea.KeyEscape}
			case "ctrl+c":
				km = tea.KeyMsg{Type: tea.KeyCtrlC}
			}
			model, cmd := NewModel([]youtube.History{channelHistory(3)}).Update(km)
			require.NotNil(t, cmd)
			assert.Equal(t, tea.Quit(), cmd())
			assert.True(t, model.(Model).quitting)
		})
	}
}

func TestWindowResizeIsRemembered(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory(3)})
	model, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	got := model.(Model)
	assert.Equal(t, 120, got.width)
	assert.Equal(t, 40, got.height)
}

func TestView_RendersChartStatsAndStory(t *testing.T) {
	m := NewModel([]youtube.History{channelHistory(30)}).WithSize(90, 30)
	out := m.View()

	assert.Contains(t, out, "Chan", "shows the target title")
	assert.Contains(t, out, "Subscribers", "shows the active metric")
	assert.Contains(t, out, "🎤", "renders the growth story section")
	assert.Contains(t, out, "Growth", "renders the stats line")
}

func TestRenderStatic_NonEmptyAndUnboxed(t *testing.T) {
	m := NewModel([]youtube.History{videoHistory()}).WithSize(90, 30)
	out := m.RenderStatic()
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "Vid")
	assert.NotContains(t, out, "╮", "static output has no rounded border")
}

func TestEmptyModel_DoesNotPanic(t *testing.T) {
	assert.NotPanics(t, func() {
		m := NewModel(nil)
		_ = m.View()
		_ = m.RenderStatic()
		_ = send(t, m, "l", "tab", "r")
	})
}
