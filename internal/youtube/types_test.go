package youtube

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestHistoryAdd_DedupsByDayKeepingLatestAndSorts(t *testing.T) {
	var h History
	h.Add(Snapshot{At: day(2026, 1, 3), Metrics: map[Metric]int64{MetricViews: 30}})
	h.Add(Snapshot{At: day(2026, 1, 1), Metrics: map[Metric]int64{MetricViews: 10}})
	// Same calendar day as the first add but a later wall-clock time: must replace.
	h.Add(Snapshot{At: day(2026, 1, 3).Add(6 * time.Hour), Metrics: map[Metric]int64{MetricViews: 99}})

	require.Len(t, h.Snapshots, 2, "same-day snapshots collapse to one")
	assert.True(t, h.Snapshots[0].At.Before(h.Snapshots[1].At), "snapshots stay sorted oldest-first")
	assert.Equal(t, int64(10), h.Snapshots[0].Metrics[MetricViews])
	assert.Equal(t, int64(99), h.Snapshots[1].Metrics[MetricViews], "latest same-day value wins")
}

func TestHistorySeries_SkipsSnapshotsMissingTheMetric(t *testing.T) {
	h := History{Snapshots: []Snapshot{
		{At: day(2026, 1, 1), Metrics: map[Metric]int64{MetricViews: 5, MetricLikes: 1}},
		{At: day(2026, 1, 2), Metrics: map[Metric]int64{MetricViews: 8}}, // no likes
	}}

	views := h.Series(MetricViews)
	require.Len(t, views.Points, 2)
	assert.Equal(t, int64(8), views.Points[1].Value)

	likes := h.Series(MetricLikes)
	require.Len(t, likes.Points, 1, "snapshot without the metric is skipped, not zero-filled")
	assert.Equal(t, int64(1), likes.Points[0].Value)
}

func TestSeriesLast(t *testing.T) {
	_, ok := Series{}.Last()
	assert.False(t, ok)

	s := Series{Points: []Point{{Value: 1}, {Value: 7}}}
	last, ok := s.Last()
	require.True(t, ok)
	assert.Equal(t, int64(7), last.Value)
}

func TestMetricsFor(t *testing.T) {
	assert.Equal(t, MetricSubscribers, MetricsFor(KindChannel)[0])
	assert.Equal(t, MetricViews, MetricsFor(KindVideo)[0])
	assert.NotContains(t, MetricsFor(KindVideo), MetricSubscribers)
}
