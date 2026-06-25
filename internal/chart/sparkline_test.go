package chart

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSparkline_EmptyOrZeroWidth(t *testing.T) {
	assert.Equal(t, "", Sparkline(nil, 10))
	assert.Equal(t, "", Sparkline([]float64{1, 2}, 0))
}

func TestSparkline_WidthMatchesRequest(t *testing.T) {
	// More values than width → bucketed down to exactly width runes.
	out := Sparkline([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 5)
	assert.Equal(t, 5, len([]rune(out)))

	// Fewer values than width → one rune per value.
	out2 := Sparkline([]float64{1, 2, 3}, 10)
	assert.Equal(t, 3, len([]rune(out2)))
}

func TestSparkline_RisingSeriesEndsHigherThanItStarts(t *testing.T) {
	out := []rune(Sparkline([]float64{1, 2, 3, 4, 5, 6, 7, 8}, 8))
	require.Len(t, out, 8)
	assert.Equal(t, '▁', out[0], "min maps to the lowest block")
	assert.Equal(t, '█', out[len(out)-1], "max maps to the full block")
}

func TestSparkline_FlatSeriesIsStable(t *testing.T) {
	out := Sparkline([]float64{5, 5, 5, 5}, 4)
	assert.Equal(t, "▁▁▁▁", out, "a constant series has no span and renders flat")
}

func TestResample_AveragesBuckets(t *testing.T) {
	got := resample([]float64{0, 0, 10, 10}, 2)
	require.Len(t, got, 2)
	assert.InDelta(t, 0.0, got[0], 0.001)
	assert.InDelta(t, 10.0, got[1], 0.001)
}
