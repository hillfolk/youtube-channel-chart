package chart

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLineChart_EmptyShowsPlaceholder(t *testing.T) {
	out := LineChart{Width: 40, Height: 6}.Render(nil)
	assert.Contains(t, out, "no data")

	out2 := LineChart{Width: 40, Height: 6, Empty: "nothing here"}.Render(nil)
	assert.Contains(t, out2, "nothing here")
}

func TestLineChart_RowCountMatchesHeight(t *testing.T) {
	// No x-axis labels → exactly Height rows.
	out := LineChart{Width: 40, Height: 5}.Render([]float64{1, 2, 3, 4, 5})
	assert.Len(t, strings.Split(out, "\n"), 5)

	// With x-axis labels → one extra row beneath the plot.
	out2 := LineChart{Width: 40, Height: 5, XLeft: "Jan 01", XRight: "Mar 01"}.
		Render([]float64{1, 2, 3, 4, 5})
	lines := strings.Split(out2, "\n")
	require.Len(t, lines, 6)
	assert.Contains(t, lines[5], "Jan 01")
	assert.Contains(t, lines[5], "Mar 01")
}

func TestLineChart_ShowsAxisExtremes(t *testing.T) {
	out := LineChart{Width: 50, Height: 6}.Render([]float64{1000, 5000, 12300})
	assert.Contains(t, out, "12.3K", "top tick shows the maximum")
	assert.Contains(t, out, "1K", "bottom tick shows the minimum")
}

func TestLineChart_ConstantSeriesDoesNotPanic(t *testing.T) {
	assert.NotPanics(t, func() {
		out := LineChart{Width: 30, Height: 4}.Render([]float64{7, 7, 7, 7})
		assert.NotEmpty(t, out)
	})
}

func TestLineChart_SinglePointDoesNotPanic(t *testing.T) {
	assert.NotPanics(t, func() {
		_ = LineChart{Width: 30, Height: 4}.Render([]float64{42})
	})
}
