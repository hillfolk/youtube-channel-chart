// Package youtube models the growth history of a YouTube channel or video and
// the data sources that supply it.
//
// The official YouTube Data API only exposes *current* statistics — a single
// snapshot of subscriber/view/like counts at the moment of the call. There is
// no public endpoint for historical time series. This package therefore treats
// a growth story as an ordered list of snapshots that is *accumulated over
// time*: every fetch appends one dated snapshot to a local History, and charts
// are drawn from that History. A deterministic demo Provider fabricates a full
// History up front so the program is fully usable without any API key.
package youtube

import (
	"sort"
	"time"
)

// Kind distinguishes the two things this tool can chart.
type Kind int

const (
	// KindChannel is a YouTube channel (subscribers, views, video count).
	KindChannel Kind = iota
	// KindVideo is a single YouTube video (views, likes, comments).
	KindVideo
)

func (k Kind) String() string {
	if k == KindVideo {
		return "video"
	}
	return "channel"
}

// Metric is a single countable quantity tracked over time.
type Metric string

const (
	MetricSubscribers Metric = "subscribers"
	MetricViews       Metric = "views"
	MetricVideos      Metric = "videos"
	MetricLikes       Metric = "likes"
	MetricComments    Metric = "comments"
)

// Label returns a short human-facing name for the metric.
func (m Metric) Label() string {
	switch m {
	case MetricSubscribers:
		return "Subscribers"
	case MetricViews:
		return "Views"
	case MetricVideos:
		return "Videos"
	case MetricLikes:
		return "Likes"
	case MetricComments:
		return "Comments"
	default:
		return string(m)
	}
}

// MetricsFor returns the metrics that apply to a target of the given kind, in
// display order. The first entry is the natural default to chart.
func MetricsFor(k Kind) []Metric {
	if k == KindVideo {
		return []Metric{MetricViews, MetricLikes, MetricComments}
	}
	return []Metric{MetricSubscribers, MetricViews, MetricVideos}
}

// Target identifies the channel or video a History belongs to.
type Target struct {
	Kind   Kind   `json:"kind"`
	ID     string `json:"id"`               // canonical YouTube id (UC… for channels)
	Handle string `json:"handle,omitempty"` // @handle or raw user input, if known
	Title  string `json:"title,omitempty"`  // display title, filled on fetch
}

// Snapshot is the full set of metric values observed at a single instant.
type Snapshot struct {
	At      time.Time        `json:"at"`
	Metrics map[Metric]int64 `json:"metrics"`
}

// Point is one (time, value) sample of a single metric.
type Point struct {
	At    time.Time
	Value int64
}

// Series is one metric's values over time, oldest first.
type Series struct {
	Target Target
	Metric Metric
	Points []Point
}

// Last returns the most recent point and whether the series is non-empty.
func (s Series) Last() (Point, bool) {
	if len(s.Points) == 0 {
		return Point{}, false
	}
	return s.Points[len(s.Points)-1], true
}

// History is the persisted record for one target: its identity plus every
// snapshot ever recorded, kept sorted oldest-first with one snapshot per day.
type History struct {
	Target    Target     `json:"target"`
	Snapshots []Snapshot `json:"snapshots"`
}

// Series extracts a single metric as a time series, oldest first. Snapshots
// missing the metric are skipped so a video History and a channel History can
// share the same storage shape without emitting zero-valued noise.
func (h History) Series(m Metric) Series {
	pts := make([]Point, 0, len(h.Snapshots))
	for _, s := range h.Snapshots {
		v, ok := s.Metrics[m]
		if !ok {
			continue
		}
		pts = append(pts, Point{At: s.At, Value: v})
	}
	return Series{Target: h.Target, Metric: m, Points: pts}
}

// Add inserts a snapshot, keeping snapshots sorted by time and collapsing any
// that fall on the same UTC calendar day (the latest wins). Accumulating at
// most one point per day keeps a long-running history compact and makes the
// "per day" growth math in the story analysis well defined.
func (h *History) Add(s Snapshot) {
	day := truncateDay(s.At)
	for i := range h.Snapshots {
		if truncateDay(h.Snapshots[i].At).Equal(day) {
			h.Snapshots[i] = s
			h.sort()
			return
		}
	}
	h.Snapshots = append(h.Snapshots, s)
	h.sort()
}

func (h *History) sort() {
	sort.Slice(h.Snapshots, func(i, j int) bool {
		return h.Snapshots[i].At.Before(h.Snapshots[j].At)
	})
}

func truncateDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
