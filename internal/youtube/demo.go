package youtube

import (
	"context"
	"hash/fnv"
	"math"
	"math/rand"
	"strings"
	"time"
)

// DemoProvider fabricates a complete, believable growth History with no network
// access, so the program is fully functional without a YouTube API key. The
// output is deterministic for a given (input, End, Days): the same target always
// produces the same story, which keeps demos repeatable and tests stable.
type DemoProvider struct {
	// End is the date of the most recent snapshot. Defaults to a fixed date
	// when zero so output stays reproducible.
	End time.Time
	// Days is how many daily snapshots to generate (default 120).
	Days int
}

// Resolve infers the kind from the shape of the input and never fails: the demo
// works for literally any string the user types.
func (DemoProvider) Resolve(_ context.Context, input string) (Target, error) {
	input = strings.TrimSpace(input)
	kind := KindChannel
	if looksLikeVideo(input) {
		kind = KindVideo
	}
	id := extractID(input, kind)
	return Target{
		Kind:   kind,
		ID:     id,
		Handle: input,
		Title:  demoTitle(kind, input),
	}, nil
}

// History generates a synthetic daily series ending at p.End.
func (p DemoProvider) History(_ context.Context, t Target) (History, error) {
	end := p.End
	if end.IsZero() {
		// A fixed anchor keeps demo output identical across runs and machines.
		end = time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	}
	days := p.Days
	if days <= 0 {
		days = 120
	}

	rng := rand.New(rand.NewSource(int64(seedFor(t)))) //nolint:gosec // not security-sensitive
	curve := newGrowthCurve(t.Kind, days, rng)

	snaps := make([]Snapshot, days)
	for i := 0; i < days; i++ {
		at := truncateDay(end).AddDate(0, 0, -(days - 1 - i))
		snaps[i] = Snapshot{At: at, Metrics: curve.at(i)}
	}
	return History{Target: t, Snapshots: snaps}, nil
}

// growthCurve precomputes the primary metric's value for each day and derives
// the secondary metrics from it, so the metrics move together coherently.
type growthCurve struct {
	kind    Kind
	primary []int64 // subscribers (channel) or views (video)
	views   []int64 // channel total views; nil for video
	videos  []int64 // channel video count; nil for video
}

func (c growthCurve) at(i int) map[Metric]int64 {
	if c.kind == KindVideo {
		v := c.primary[i]
		return map[Metric]int64{
			MetricViews:    v,
			MetricLikes:    int64(float64(v) * 0.041),
			MetricComments: int64(float64(v) * 0.0032),
		}
	}
	return map[Metric]int64{
		MetricSubscribers: c.primary[i],
		MetricViews:       c.views[i],
		MetricVideos:      c.videos[i],
	}
}

// newGrowthCurve builds a monotonic S-curve (logistic) with mild daily noise
// and one "viral" acceleration window, which reads as a realistic growth story.
func newGrowthCurve(kind Kind, days int, rng *rand.Rand) growthCurve {
	// Ceiling and steepness vary so different targets look different.
	var ceiling float64
	if kind == KindVideo {
		ceiling = 50_000 + rng.Float64()*5_000_000
	} else {
		ceiling = 5_000 + rng.Float64()*900_000
	}
	steep := 6.0 + rng.Float64()*4.0     // logistic steepness
	midpoint := 0.45 + rng.Float64()*0.2 // where growth is fastest, as a fraction

	// A viral window adds a burst of extra growth over a few consecutive days.
	viralStart := int(float64(days) * (0.3 + rng.Float64()*0.4))
	viralLen := 4 + rng.Intn(8)
	viralGain := 0.05 + rng.Float64()*0.15

	primary := make([]int64, days)
	var prev int64
	var bonus float64
	for i := 0; i < days; i++ {
		x := float64(i) / float64(days-1)
		logistic := 1.0 / (1.0 + math.Exp(-steep*(x-midpoint)))
		if i >= viralStart && i < viralStart+viralLen {
			bonus += viralGain / float64(viralLen)
		}
		noise := 1.0 + (rng.Float64()-0.5)*0.02
		val := int64(ceiling * (logistic + bonus) * noise)
		if val < prev { // enforce monotonic growth — counts only ever climb
			val = prev
		}
		primary[i] = val
		prev = val
	}

	if kind == KindVideo {
		return growthCurve{kind: kind, primary: primary}
	}

	// Channel: total views accrue as a growing multiple of subscribers, and the
	// video count steps up roughly weekly.
	views := make([]int64, days)
	videos := make([]int64, days)
	startVideos := int64(8 + rng.Intn(40))
	for i := 0; i < days; i++ {
		ratio := 60.0 + float64(i)/float64(days)*140.0 // views-per-sub rises over time
		views[i] = int64(float64(primary[i]) * ratio)
		videos[i] = startVideos + int64(i/7)
	}
	return growthCurve{kind: kind, primary: primary, views: views, videos: videos}
}

func looksLikeVideo(s string) bool {
	s = strings.ToLower(s)
	switch {
	case strings.Contains(s, "watch?v="), strings.Contains(s, "youtu.be/"),
		strings.Contains(s, "/shorts/"), strings.HasPrefix(s, "video:"),
		strings.HasPrefix(s, "v:"):
		return true
	}
	// A bare 11-char id with no spaces/handle marker is most likely a video id.
	if !strings.ContainsAny(s, " @/") && len(s) == 11 {
		return true
	}
	return false
}

func extractID(input string, kind Kind) string {
	in := input
	if i := strings.Index(in, "watch?v="); i >= 0 {
		in = in[i+len("watch?v="):]
	} else if i := strings.LastIndex(in, "youtu.be/"); i >= 0 {
		in = in[i+len("youtu.be/"):]
	} else if i := strings.LastIndex(in, "/shorts/"); i >= 0 {
		in = in[i+len("/shorts/"):]
	} else if i := strings.LastIndex(in, "/channel/"); i >= 0 {
		in = in[i+len("/channel/"):]
	}
	for _, p := range []string{"video:", "v:", "channel:", "c:"} {
		in = strings.TrimPrefix(in, p)
	}
	if j := strings.IndexAny(in, "?&/"); j >= 0 {
		in = in[:j]
	}
	in = strings.TrimSpace(in)
	if in == "" {
		return strings.TrimSpace(input)
	}
	return in
}

func demoTitle(kind Kind, input string) string {
	name := strings.TrimPrefix(extractID(input, kind), "@")
	if name == "" {
		name = "demo"
	}
	if kind == KindVideo {
		return "Demo video • " + name
	}
	return "Demo channel • " + name
}

// seedFor hashes the target identity to a stable 32-bit seed.
func seedFor(t Target) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(t.Kind.String()))
	id := t.ID
	if id == "" {
		id = t.Handle
	}
	_, _ = h.Write([]byte(id))
	return h.Sum32()
}
