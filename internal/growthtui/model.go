// Package growthtui is the interactive Bubble Tea program that tells a YouTube
// growth story. Like internal/tui, its state transitions are pure methods on
// Model so the whole program is unit-testable without a terminal; rendering
// lives in view.go and the data-loading lives entirely in internal/youtube.
package growthtui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/OWNER/go-cli-app-template/internal/youtube"
)

// timeRange is a selectable lookback window. Days <= 0 means "all of history".
type timeRange struct {
	Label string
	Days  int
}

var ranges = []timeRange{
	{"All", 0},
	{"90d", 90},
	{"30d", 30},
	{"7d", 7},
}

// Model is the Bubble Tea model. It holds one or more target histories and the
// indices selecting which target, metric, and time range are on screen.
type Model struct {
	histories []youtube.History
	ti        int // target index
	mi        int // metric index (into metrics() for the current target)
	ri        int // range index
	width     int
	height    int
	quitting  bool
}

// NewModel builds a model over the given histories. Targets with no snapshots
// are kept (the view shows an empty-state) so the caller need not pre-filter.
func NewModel(histories []youtube.History) Model {
	return Model{histories: histories, width: 80, height: 24}
}

// WithSize presets the layout dimensions, used for non-interactive rendering
// where no WindowSizeMsg ever arrives.
func (m Model) WithSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// WithMetric presets the focused metric index (clamped into range).
func (m Model) WithMetric(i int) Model {
	if i >= 0 && i < len(m.metrics()) {
		m.mi = i
	}
	return m
}

func (m Model) Init() tea.Cmd { return nil }

// Update is the pure reducer: key presses move between targets, metrics, and
// ranges; window resizes are remembered for responsive layout.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "esc", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "right", "l":
		return m.nextMetric(), nil
	case "left", "h":
		return m.prevMetric(), nil
	case "tab", "]", "down", "j":
		return m.nextTarget(), nil
	case "shift+tab", "[", "up", "k":
		return m.prevTarget(), nil
	case "r", " ":
		return m.cycleRange(), nil
	case "1", "2", "3", "4":
		return m.setRange(int(key.String()[0] - '1')), nil
	}
	return m, nil
}

func (m Model) nextMetric() Model {
	n := len(m.metrics())
	if n > 0 {
		m.mi = (m.mi + 1) % n
	}
	return m
}

func (m Model) prevMetric() Model {
	n := len(m.metrics())
	if n > 0 {
		m.mi = (m.mi - 1 + n) % n
	}
	return m
}

func (m Model) nextTarget() Model {
	if len(m.histories) > 0 {
		m.ti = (m.ti + 1) % len(m.histories)
		m.mi = 0 // metric set may differ between channel and video targets
	}
	return m
}

func (m Model) prevTarget() Model {
	if len(m.histories) > 0 {
		m.ti = (m.ti - 1 + len(m.histories)) % len(m.histories)
		m.mi = 0
	}
	return m
}

func (m Model) cycleRange() Model {
	m.ri = (m.ri + 1) % len(ranges)
	return m
}

func (m Model) setRange(i int) Model {
	if i >= 0 && i < len(ranges) {
		m.ri = i
	}
	return m
}

// current returns the selected History, or a zero History when there are none.
func (m Model) current() youtube.History {
	if len(m.histories) == 0 {
		return youtube.History{}
	}
	return m.histories[m.ti]
}

// metrics returns the metric set for the current target's kind.
func (m Model) metrics() []youtube.Metric {
	if len(m.histories) == 0 {
		return nil
	}
	return youtube.MetricsFor(m.current().Target.Kind)
}

// metric returns the currently selected metric, clamped into range.
func (m Model) metric() youtube.Metric {
	ms := m.metrics()
	if len(ms) == 0 {
		return youtube.MetricViews
	}
	if m.mi >= len(ms) {
		return ms[0]
	}
	return ms[m.mi]
}

// series returns the current target/metric series filtered to the active range.
func (m Model) series() youtube.Series {
	s := m.current().Series(m.metric())
	return filterRange(s, ranges[m.ri].Days)
}

// filterRange keeps only points within `days` of the most recent point. The
// reference is the last point (not wall-clock) so demo data anchored to a fixed
// date still windows correctly.
func filterRange(s youtube.Series, days int) youtube.Series {
	if days <= 0 || len(s.Points) == 0 {
		return s
	}
	last := s.Points[len(s.Points)-1].At
	cutoff := last.AddDate(0, 0, -days)
	kept := make([]youtube.Point, 0, len(s.Points))
	for _, p := range s.Points {
		if !p.At.Before(cutoff) {
			kept = append(kept, p)
		}
	}
	s.Points = kept
	return s
}
