package youtube

import (
	"math"
	"time"
)

// Story is a narrative summary of a metric's growth, derived purely from a
// Series. It turns a list of numbers into the handful of facts a viewer
// actually cares about: how much it grew, how fast, when it accelerated, and
// which round-number milestones it crossed along the way.
type Story struct {
	Metric      Metric
	Start       Point
	End         Point
	Span        time.Duration
	TotalGrowth int64   // End.Value - Start.Value (can be negative)
	GrowthPct   float64 // percentage change relative to the start value
	PerDay      float64 // average growth per day over the span
	Peak        Point   // highest value observed
	BiggestJump Jump    // largest single day-over-day increase
	Milestones  []Milestone
}

// Jump is the largest increase between two consecutive samples.
type Jump struct {
	From  Point
	To    Point
	Delta int64
}

// Milestone records when the metric first crossed a notable round number.
type Milestone struct {
	Value int64
	At    time.Time
}

// HasData reports whether the story was built from at least two points, i.e.
// whether growth could be measured at all.
func (s Story) HasData() bool {
	return !s.Start.At.IsZero() && !s.End.At.IsZero() && !s.Start.At.Equal(s.End.At)
}

// Analyze derives a Story from a series. It tolerates short series: zero points
// yields a zero Story, one point yields start==end with no growth.
func Analyze(s Series) Story {
	st := Story{Metric: s.Metric}
	if len(s.Points) == 0 {
		return st
	}

	st.Start = s.Points[0]
	st.End = s.Points[len(s.Points)-1]
	st.Peak = s.Points[0]
	st.Span = st.End.At.Sub(st.Start.At)
	st.TotalGrowth = st.End.Value - st.Start.Value

	if st.Start.Value != 0 {
		st.GrowthPct = float64(st.TotalGrowth) / math.Abs(float64(st.Start.Value)) * 100
	}
	if days := st.Span.Hours() / 24; days > 0 {
		st.PerDay = float64(st.TotalGrowth) / days
	}

	for i, p := range s.Points {
		if p.Value > st.Peak.Value {
			st.Peak = p
		}
		if i == 0 {
			continue
		}
		if d := p.Value - s.Points[i-1].Value; d > st.BiggestJump.Delta {
			st.BiggestJump = Jump{From: s.Points[i-1], To: p, Delta: d}
		}
	}

	st.Milestones = milestones(s.Points)
	return st
}

// milestoneThresholds are the round numbers worth calling out as the metric
// climbs: every order of magnitude plus its 2.5/5 partials (1k, 2.5k, 5k, 10k…).
func milestoneThresholds(max int64) []int64 {
	var out []int64
	for mag := int64(1000); mag <= max; mag *= 10 {
		for _, tenths := range []int64{10, 25, 50} { // ×1, ×2.5, ×5 of the magnitude
			if v := mag * tenths / 10; v <= max {
				out = append(out, v)
			}
		}
	}
	return out
}

// milestones finds, for each threshold the series reaches, the first sample at
// or above it — the moment the channel/video "hit" that number.
func milestones(pts []Point) []Milestone {
	if len(pts) == 0 {
		return nil
	}
	max := pts[len(pts)-1].Value
	for _, p := range pts {
		if p.Value > max {
			max = p.Value
		}
	}

	var out []Milestone
	for _, th := range milestoneThresholds(max) {
		for _, p := range pts {
			if p.Value >= th {
				out = append(out, Milestone{Value: th, At: p.At})
				break
			}
		}
	}
	return out
}
