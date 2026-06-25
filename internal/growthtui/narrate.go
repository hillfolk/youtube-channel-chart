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
		case len(ms) == 1:
			label = "🏆 " + label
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

// narrate turns an analysed Story into the caster's spoken narration: a quiet
// opening, the turning point (biggest single-day jump), the climax (most recent
// milestone), and a sign-off whose excitement scales with overall growth.
func narrate(st youtube.Story, m youtube.Metric) narration {
	name := metricLabelKO(m)
	var segs []segment
	plain := func(s string) { segs = append(segs, segment{Text: s}) }
	key := func(s string) { segs = append(segs, segment{Text: s, Key: true}) }

	// Opening: where the story starts.
	plain(fmt.Sprintf("자, %s 중계 들어갑니다! %s, 조용히 ", name, monthDayKO(st.Start.At)))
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
