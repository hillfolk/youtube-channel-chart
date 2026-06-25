package youtube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

// apiBaseURL is the YouTube Data API v3 root. It is a var so tests can point the
// provider at a stub server.
var apiBaseURL = "https://www.googleapis.com/youtube/v3"

// ErrNoAPIKey is returned by NewAPIProvider when no key is supplied.
var ErrNoAPIKey = errors.New("youtube: API key required (set YOUTUBE_API_KEY or pass --api-key)")

// APIProvider reads current statistics from the YouTube Data API and turns them
// into a growth series by accumulating one dated snapshot per run in a Store.
// The API itself has no history endpoint, so the *first* run shows a single
// point; the series fills in as the command is run over subsequent days.
type APIProvider struct {
	key    string
	store  *Store
	http   *resty.Client
	now    func() time.Time
	record bool
}

// NewAPIProvider builds a provider bound to an API key and a Store. When record
// is true, History persists the freshly fetched snapshot before returning.
func NewAPIProvider(key string, store *Store, record bool) (*APIProvider, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrNoAPIKey
	}
	c := resty.New().
		SetBaseURL(apiBaseURL).
		SetHeader("accept", "application/json").
		SetTimeout(15 * time.Second)
	return &APIProvider{
		key:    key,
		store:  store,
		http:   c,
		now:    time.Now,
		record: record,
	}, nil
}

// statsResponse is the slice of the API payload this tool consumes.
type statsResponse struct {
	Items []struct {
		ID      string `json:"id"`
		Snippet struct {
			Title string `json:"title"`
		} `json:"snippet"`
		Statistics struct {
			SubscriberCount string `json:"subscriberCount"`
			ViewCount       string `json:"viewCount"`
			VideoCount      string `json:"videoCount"`
			LikeCount       string `json:"likeCount"`
			CommentCount    string `json:"commentCount"`
		} `json:"statistics"`
	} `json:"items"`
}

// Resolve classifies the input and, for channel handles/usernames, calls the
// API to obtain the canonical channel id.
func (p *APIProvider) Resolve(ctx context.Context, input string) (Target, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return Target{}, errors.New("youtube: empty target")
	}

	if looksLikeVideo(input) {
		return Target{Kind: KindVideo, ID: extractID(input, KindVideo), Handle: input}, nil
	}

	id := extractID(input, KindChannel)
	if isChannelID(id) {
		return Target{Kind: KindChannel, ID: id, Handle: input}, nil
	}

	// A handle (@name), legacy username, or vanity slug — ask the API to map it
	// to a channel id. forHandle covers modern @handles; forUsername covers the
	// legacy /user/ form.
	handle := id
	if !strings.HasPrefix(handle, "@") {
		handle = "@" + handle
	}
	for param, val := range map[string]string{"forHandle": handle, "forUsername": id} {
		resp, err := p.fetchStats(ctx, "channels", param, val)
		if err == nil && len(resp.Items) > 0 {
			return Target{Kind: KindChannel, ID: resp.Items[0].ID, Handle: input, Title: resp.Items[0].Snippet.Title}, nil
		}
	}
	return Target{}, fmt.Errorf("youtube: could not resolve channel %q", input)
}

// History loads any stored snapshots, fetches the current one, appends it, and
// (when recording) persists the result.
func (p *APIProvider) History(ctx context.Context, t Target) (History, error) {
	var h History
	if p.store != nil {
		loaded, err := p.store.Load(t)
		if err != nil {
			return History{}, err
		}
		h = loaded
	} else {
		h = History{Target: t}
	}

	snap, title, err := p.fetchSnapshot(ctx, t)
	if err != nil {
		// No live data, but stored history may still be chartable.
		if len(h.Snapshots) > 0 {
			return h, nil
		}
		return History{}, err
	}
	if title != "" {
		h.Target.Title = title
		t.Title = title
	}
	h.Target = t
	h.Add(snap)

	if p.record && p.store != nil {
		if err := p.store.Save(h); err != nil {
			return History{}, err
		}
	}
	return h, nil
}

// fetchSnapshot pulls the current statistics for a target into a Snapshot.
func (p *APIProvider) fetchSnapshot(ctx context.Context, t Target) (Snapshot, string, error) {
	endpoint := "channels"
	if t.Kind == KindVideo {
		endpoint = "videos"
	}
	resp, err := p.fetchStats(ctx, endpoint, "id", t.ID)
	if err != nil {
		return Snapshot{}, "", err
	}
	if len(resp.Items) == 0 {
		return Snapshot{}, "", fmt.Errorf("youtube: no %s found for id %q", t.Kind, t.ID)
	}
	it := resp.Items[0]
	st := it.Statistics

	metrics := map[Metric]int64{}
	if t.Kind == KindVideo {
		put(metrics, MetricViews, st.ViewCount)
		put(metrics, MetricLikes, st.LikeCount)
		put(metrics, MetricComments, st.CommentCount)
	} else {
		put(metrics, MetricSubscribers, st.SubscriberCount)
		put(metrics, MetricViews, st.ViewCount)
		put(metrics, MetricVideos, st.VideoCount)
	}
	return Snapshot{At: p.now().UTC(), Metrics: metrics}, it.Snippet.Title, nil
}

// fetchStats performs a single API call with the standard part set. It decodes
// the body explicitly rather than via resty's content-type-gated auto-unmarshal,
// so it is robust regardless of the server's Content-Type header.
func (p *APIProvider) fetchStats(ctx context.Context, endpoint, param, value string) (statsResponse, error) {
	resp, err := p.http.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"part": "snippet,statistics",
			param:  value,
			"key":  p.key,
		}).
		Get("/" + endpoint)
	if err != nil {
		return statsResponse{}, fmt.Errorf("youtube: request %s failed: %w", endpoint, err)
	}
	if resp.IsError() {
		return statsResponse{}, fmt.Errorf("youtube: %s returned %s: %s", endpoint, resp.Status(), strings.TrimSpace(string(resp.Body())))
	}
	var out statsResponse
	if err := json.Unmarshal(resp.Body(), &out); err != nil {
		return statsResponse{}, fmt.Errorf("youtube: decode %s response: %w", endpoint, err)
	}
	return out, nil
}

// put parses a string count and records it only when present and valid, so a
// hidden subscriber count (absent field) simply doesn't appear in the metrics.
func put(m map[Metric]int64, key Metric, raw string) {
	if raw == "" {
		return
	}
	if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
		m[key] = v
	}
}

// isChannelID reports whether s is already a canonical channel id (UC + 22).
func isChannelID(s string) bool {
	return strings.HasPrefix(s, "UC") && len(s) == 24
}
