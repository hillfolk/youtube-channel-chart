package youtube

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_LoadMissingReturnsEmptyHistory(t *testing.T) {
	s := NewStore(t.TempDir())
	tgt := Target{Kind: KindChannel, ID: "UC123"}

	h, err := s.Load(tgt)
	require.NoError(t, err, "a missing history file is not an error")
	assert.Empty(t, h.Snapshots)
	assert.Equal(t, tgt, h.Target)
}

func TestStore_SaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	tgt := Target{Kind: KindChannel, ID: "UCabc", Title: "Test"}

	var h History
	h.Target = tgt
	h.Add(Snapshot{At: day(2026, 1, 1), Metrics: map[Metric]int64{MetricSubscribers: 10}})
	h.Add(Snapshot{At: day(2026, 1, 2), Metrics: map[Metric]int64{MetricSubscribers: 20}})
	require.NoError(t, s.Save(h))

	got, err := s.Load(tgt)
	require.NoError(t, err)
	require.Len(t, got.Snapshots, 2)
	assert.Equal(t, "Test", got.Target.Title)
	assert.Equal(t, int64(20), got.Snapshots[1].Metrics[MetricSubscribers])
}

func TestStore_PathIsSanitisedAndKindScoped(t *testing.T) {
	s := NewStore("/base")
	chPath := s.path(Target{Kind: KindChannel, Handle: "@My/Weird Name"})
	vidPath := s.path(Target{Kind: KindVideo, ID: "abc"})

	assert.Equal(t, filepath.Join("/base", "channel-My_Weird_Name.json"), chPath)
	assert.Equal(t, filepath.Join("/base", "video-abc.json"), vidPath)
}

func TestStore_AppendsAcrossReloads(t *testing.T) {
	// Simulates the real accrual pattern: load, add a snapshot, save — twice.
	dir := t.TempDir()
	tgt := Target{Kind: KindVideo, ID: "vid1"}

	for i, v := range []int64{100, 250} {
		s := NewStore(dir)
		h, err := s.Load(tgt)
		require.NoError(t, err)
		h.Target = tgt
		h.Add(Snapshot{At: day(2026, 2, 1).AddDate(0, 0, i), Metrics: map[Metric]int64{MetricViews: v}})
		require.NoError(t, s.Save(h))
	}

	final, err := NewStore(dir).Load(tgt)
	require.NoError(t, err)
	assert.Len(t, final.Snapshots, 2, "each run appended one snapshot")
}
