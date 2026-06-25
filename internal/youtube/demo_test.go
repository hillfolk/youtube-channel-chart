package youtube

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDemoResolve_InfersKind(t *testing.T) {
	p := DemoProvider{}
	cases := []struct {
		in   string
		want Kind
	}{
		{"@mkbhd", KindChannel},
		{"UCBJycsmduvYEL83R_U4JriQ", KindChannel},
		{"dQw4w9WgXcQ", KindVideo}, // bare 11-char id
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", KindVideo},
		{"https://youtu.be/abcdefghijk", KindVideo},
	}
	for _, c := range cases {
		tgt, err := p.Resolve(context.Background(), c.in)
		require.NoError(t, err)
		assert.Equal(t, c.want, tgt.Kind, "input %q", c.in)
	}
}

func TestDemoResolve_ExtractsVideoID(t *testing.T) {
	tgt, err := DemoProvider{}.Resolve(context.Background(), "https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10s")
	require.NoError(t, err)
	assert.Equal(t, "dQw4w9WgXcQ", tgt.ID)
}

func TestDemoHistory_DeterministicAndMonotonic(t *testing.T) {
	p := DemoProvider{Days: 60}
	tgt, _ := p.Resolve(context.Background(), "@steady")

	h1, err := p.History(context.Background(), tgt)
	require.NoError(t, err)
	h2, err := p.History(context.Background(), tgt)
	require.NoError(t, err)

	require.Len(t, h1.Snapshots, 60)
	assert.Equal(t, h1, h2, "same target yields identical history")

	subs := h1.Series(MetricSubscribers)
	for i := 1; i < len(subs.Points); i++ {
		assert.GreaterOrEqual(t, subs.Points[i].Value, subs.Points[i-1].Value,
			"counts must never decrease")
	}
}

func TestDemoHistory_MetricsMatchKind(t *testing.T) {
	ctx := context.Background()
	p := DemoProvider{Days: 30}

	chTgt, _ := p.Resolve(ctx, "@chan")
	ch, _ := p.History(ctx, chTgt)
	require.NotEmpty(t, ch.Snapshots)
	for _, m := range []Metric{MetricSubscribers, MetricViews, MetricVideos} {
		_, ok := ch.Snapshots[0].Metrics[m]
		assert.True(t, ok, "channel snapshot should carry %s", m)
	}

	vidTgt, _ := p.Resolve(ctx, "dQw4w9WgXcQ")
	vid, _ := p.History(ctx, vidTgt)
	require.NotEmpty(t, vid.Snapshots)
	_, hasSubs := vid.Snapshots[0].Metrics[MetricSubscribers]
	assert.False(t, hasSubs, "a video has no subscriber metric")
	_, hasViews := vid.Snapshots[0].Metrics[MetricViews]
	assert.True(t, hasViews)
}

func TestDemoHistory_EndsOnRequestedDate(t *testing.T) {
	end := time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC)
	p := DemoProvider{Days: 10, End: end}
	tgt, _ := p.Resolve(context.Background(), "@x")

	h, _ := p.History(context.Background(), tgt)
	last := h.Snapshots[len(h.Snapshots)-1].At
	assert.Equal(t, day(2026, 3, 15), last, "history ends on the requested day (UTC-truncated)")
}
