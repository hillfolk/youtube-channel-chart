package youtube

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubAPI spins up a fake YouTube Data API and points the package base URL at
// it for the duration of the test.
func stubAPI(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	orig := apiBaseURL
	apiBaseURL = srv.URL
	t.Cleanup(func() { apiBaseURL = orig })
}

func TestNewAPIProvider_RequiresKey(t *testing.T) {
	_, err := NewAPIProvider("", nil, false)
	assert.ErrorIs(t, err, ErrNoAPIKey)
}

func TestAPIResolve_ChannelIDPassThrough(t *testing.T) {
	stubAPI(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("a canonical channel id must not trigger an API call")
	})
	p, err := NewAPIProvider("k", nil, false)
	require.NoError(t, err)

	tgt, err := p.Resolve(context.Background(), "UCBJycsmduvYEL83R_U4JriQ")
	require.NoError(t, err)
	assert.Equal(t, KindChannel, tgt.Kind)
	assert.Equal(t, "UCBJycsmduvYEL83R_U4JriQ", tgt.ID)
}

func TestAPIResolve_HandleViaAPI(t *testing.T) {
	var sawHandle bool
	stubAPI(t, func(w http.ResponseWriter, r *http.Request) {
		// Resolve tries forHandle and forUsername; order is not guaranteed, so
		// just record that the handle form was attempted and always answer.
		if r.URL.Query().Get("forHandle") == "@mkbhd" {
			sawHandle = true
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"UCnewchannelid0000000000","snippet":{"title":"MKBHD"}}]}`))
	})
	p, _ := NewAPIProvider("k", nil, false)

	tgt, err := p.Resolve(context.Background(), "@mkbhd")
	require.NoError(t, err)
	assert.True(t, sawHandle, "resolve should query the @handle form")
	assert.Equal(t, "UCnewchannelid0000000000", tgt.ID)
	assert.Equal(t, "MKBHD", tgt.Title)
}

func TestAPIHistory_FetchesAndRecords(t *testing.T) {
	stubAPI(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/channels", r.URL.Path)
		assert.Equal(t, "UCabc0000000000000000000", r.URL.Query().Get("id"))
		_, _ = w.Write([]byte(`{"items":[{"id":"UCabc0000000000000000000",
			"snippet":{"title":"Chan"},
			"statistics":{"subscriberCount":"1500","viewCount":"900000","videoCount":"42"}}]}`))
	})

	store := NewStore(t.TempDir())
	p, _ := NewAPIProvider("k", store, true)
	p.now = func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }

	tgt := Target{Kind: KindChannel, ID: "UCabc0000000000000000000"}
	h, err := p.History(context.Background(), tgt)
	require.NoError(t, err)

	require.Len(t, h.Snapshots, 1)
	assert.Equal(t, int64(1500), h.Snapshots[0].Metrics[MetricSubscribers])
	assert.Equal(t, "Chan", h.Target.Title)

	// Recording persisted it: a fresh load sees the snapshot.
	reloaded, err := store.Load(tgt)
	require.NoError(t, err)
	assert.Len(t, reloaded.Snapshots, 1)
}

func TestAPIHistory_VideoStatsAndHiddenSubs(t *testing.T) {
	stubAPI(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/videos", r.URL.Path)
		_, _ = w.Write([]byte(`{"items":[{"id":"vid","snippet":{"title":"V"},
			"statistics":{"viewCount":"2000","likeCount":"80"}}]}`))
	})
	p, _ := NewAPIProvider("k", nil, false)
	p.now = func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }

	h, err := p.History(context.Background(), Target{Kind: KindVideo, ID: "vid"})
	require.NoError(t, err)
	require.Len(t, h.Snapshots, 1)
	assert.Equal(t, int64(2000), h.Snapshots[0].Metrics[MetricViews])
	assert.Equal(t, int64(80), h.Snapshots[0].Metrics[MetricLikes])
	_, hasComments := h.Snapshots[0].Metrics[MetricComments]
	assert.False(t, hasComments, "absent commentCount must not be recorded as zero")
}

func TestAPIHistory_FallsBackToStoredOnAPIError(t *testing.T) {
	stubAPI(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "quota exceeded", http.StatusForbidden)
	})
	dir := t.TempDir()
	tgt := Target{Kind: KindChannel, ID: "UCabc0000000000000000000"}

	// Seed a prior history on disk.
	seed := NewStore(dir)
	var prior History
	prior.Target = tgt
	prior.Add(Snapshot{At: day(2026, 5, 1), Metrics: map[Metric]int64{MetricSubscribers: 100}})
	require.NoError(t, seed.Save(prior))

	p, _ := NewAPIProvider("k", NewStore(dir), true)
	h, err := p.History(context.Background(), tgt)
	require.NoError(t, err, "a live API failure should fall back to stored history")
	assert.Len(t, h.Snapshots, 1)
}
