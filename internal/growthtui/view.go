package growthtui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/OWNER/go-cli-app-template/internal/chart"
	"github.com/OWNER/go-cli-app-template/internal/youtube"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	metaStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	hintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
	headStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	goodStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	badStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	hypeStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11")) // bright yellow: key numbers
	boxStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("12")).
			Padding(0, 2)
)

// metricColors gives each metric a distinct line colour so switching metrics is
// visually obvious.
var metricColors = map[youtube.Metric]lipgloss.Color{
	youtube.MetricSubscribers: "12", // blue
	youtube.MetricViews:       "13", // magenta
	youtube.MetricVideos:      "6",  // cyan
	youtube.MetricLikes:       "9",  // red
	youtube.MetricComments:    "3",  // yellow
}

// View renders the whole screen as a pure function of the model.
func (m Model) View() string {
	if m.quitting {
		return ""
	}
	if len(m.histories) == 0 {
		return boxStyle.Render(metaStyle.Render("No targets to display."))
	}
	return boxStyle.Render(m.body())
}

// RenderStatic returns the current state as a plain (unboxed) block, suitable
// for one-shot, non-interactive output. The interactive View wraps the same
// body in a border.
func (m Model) RenderStatic() string {
	if len(m.histories) == 0 {
		return "No targets to display."
	}
	return m.body()
}

func (m Model) body() string {
	chartW := m.width - 6
	if chartW < 20 {
		chartW = 20
	}
	chartH := m.height - 15
	switch {
	case chartH < 4:
		chartH = 4
	case chartH > 16:
		chartH = 16
	}

	sections := []string{
		m.header(),
		"",
		m.chartBlock(chartW, chartH),
		"",
		m.statsLine(),
		"",
		m.storyBlock(),
		"",
		m.footer(),
	}
	return strings.Join(sections, "\n")
}

func (m Model) header() string {
	t := m.current().Target
	title := t.Title
	if title == "" {
		title = t.Handle
	}
	if title == "" {
		title = t.ID
	}

	pos := fmt.Sprintf("%s · %d of %d", t.Kind, m.ti+1, len(m.histories))
	line1 := lipgloss.JoinHorizontal(lipgloss.Top,
		titleStyle.Render("📈 "+title),
		"   ",
		metaStyle.Render(pos),
	)

	ms := m.metrics()
	tabs := make([]string, len(ms))
	for i, mm := range ms {
		if i == m.mi {
			tabs[i] = lipgloss.NewStyle().Foreground(metricColors[mm]).Bold(true).Render("[" + mm.Label() + "]")
		} else {
			tabs[i] = metaStyle.Render(mm.Label())
		}
	}
	line2 := lipgloss.JoinHorizontal(lipgloss.Top,
		strings.Join(tabs, " "),
		metaStyle.Render("    Range: "),
		headStyle.Render(ranges[m.ri].Label),
	)
	return line1 + "\n" + line2
}

func (m Model) chartBlock(w, h int) string {
	s := m.series()
	values := seriesValues(s)

	lc := chart.LineChart{
		Width:  w,
		Height: h,
		Color:  metricColors[m.metric()],
		Empty:  "(no data yet — run with --record over several days to build history)",
	}
	if len(s.Points) > 0 {
		lc.XLeft = s.Points[0].At.Format("Jan 02")
		lc.XRight = s.Points[len(s.Points)-1].At.Format("Jan 02")
	}
	return lc.Render(values)
}

func (m Model) statsLine() string {
	st := youtube.Analyze(m.series())
	if !st.HasData() {
		if last, ok := m.series().Last(); ok {
			return metaStyle.Render("Now ") + headStyle.Render(chart.Humanize(last.Value)) +
				metaStyle.Render("   (need ≥2 days of data for growth stats)")
		}
		return metaStyle.Render("No data.")
	}

	growth := chart.Signed(st.TotalGrowth)
	growthStyled := goodStyle.Render(growth)
	if st.TotalGrowth < 0 {
		growthStyled = badStyle.Render(growth)
	}

	days := int(st.Span.Hours()/24 + 0.5)
	return strings.Join([]string{
		metaStyle.Render("Now ") + headStyle.Render(chart.Humanize(st.End.Value)),
		metaStyle.Render("Growth ") + growthStyled + " " + metaStyle.Render("("+chart.Percent(st.GrowthPct)+")"),
		metaStyle.Render("~") + headStyle.Render(chart.HumanizeFloat(st.PerDay)) + metaStyle.Render("/day"),
		metaStyle.Render(fmt.Sprintf("over %d days", days)),
	}, metaStyle.Render("   ·   "))
}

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

func (m Model) footer() string {
	return hintStyle.Render("h/l metric · tab target · 1-4/r range · q quit")
}

// seriesValues projects a series onto the float slice the chart consumes.
func seriesValues(s youtube.Series) []float64 {
	out := make([]float64, len(s.Points))
	for i, p := range s.Points {
		out[i] = float64(p.Value)
	}
	return out
}

func lastN[T any](s []T, n int) []T {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
