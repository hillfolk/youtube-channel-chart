package youtube

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dailySeries builds a series with one point per day starting 2026-01-01.
func dailySeries(m Metric, values ...int64) Series {
	pts := make([]Point, len(values))
	for i, v := range values {
		pts[i] = Point{At: day(2026, 1, 1).AddDate(0, 0, i), Value: v}
	}
	return Series{Metric: m, Points: pts}
}

func TestAnalyze_EmptyAndSingle(t *testing.T) {
	assert.False(t, Analyze(Series{}).HasData())
	assert.False(t, Analyze(dailySeries(MetricViews, 5)).HasData(), "one point cannot show growth")
}

func TestAnalyze_GrowthMath(t *testing.T) {
	// 5 daily points: +100 over 4 days = +25/day, +25% from a base of 400.
	st := Analyze(dailySeries(MetricSubscribers, 400, 420, 450, 480, 500))

	require.True(t, st.HasData())
	assert.Equal(t, int64(100), st.TotalGrowth)
	assert.InDelta(t, 25.0, st.GrowthPct, 0.001)
	assert.InDelta(t, 25.0, st.PerDay, 0.001)
	assert.Equal(t, int64(500), st.Peak.Value)
	assert.Equal(t, int64(30), st.BiggestJump.Delta, "the 420→450 step is the biggest")
}

func TestAnalyze_Milestones(t *testing.T) {
	st := Analyze(dailySeries(MetricSubscribers, 200, 900, 1200, 3000, 6000))

	require.NotEmpty(t, st.Milestones)
	got := map[int64]bool{}
	for _, ms := range st.Milestones {
		got[ms.Value] = true
	}
	assert.True(t, got[1000], "crossed 1K")
	assert.True(t, got[2500], "crossed 2.5K")
	assert.True(t, got[5000], "crossed 5K")
	assert.False(t, got[10000], "never reached 10K")

	// 1K is first reached at the 1200 point (index 2 → 2026-01-03).
	for _, ms := range st.Milestones {
		if ms.Value == 1000 {
			assert.Equal(t, day(2026, 1, 3), ms.At)
		}
	}
}

func TestAnalyze_HandlesDecline(t *testing.T) {
	st := Analyze(dailySeries(MetricViews, 100, 80, 60))
	assert.Equal(t, int64(-40), st.TotalGrowth)
	assert.Less(t, st.GrowthPct, 0.0)
	assert.Equal(t, int64(100), st.Peak.Value)
}

func TestMilestoneThresholds(t *testing.T) {
	assert.Equal(t, []int64{1000, 2500, 5000, 10000, 25000}, milestoneThresholds(25000))
	assert.Empty(t, milestoneThresholds(999))
}
