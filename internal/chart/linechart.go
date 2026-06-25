package chart

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// LineChart draws a labelled line chart: a Braille plot of the values with a
// left Y-axis gutter (max/mid/min ticks) and optional X-axis labels beneath.
type LineChart struct {
	Width  int            // total width in characters, including the Y gutter
	Height int            // plot height in character rows (excludes the X label row)
	Color  lipgloss.Color // colour of the plotted line
	XLeft  string         // label under the left edge (e.g. the first date)
	XRight string         // label under the right edge (e.g. the last date)
	Empty  string         // text shown when there is nothing to plot
}

// Render returns the chart as a multi-line string. It never panics on small or
// degenerate input: empty values yield the Empty placeholder, and a constant
// series is drawn as a centred horizontal line.
func (lc LineChart) Render(values []float64) string {
	width := lc.Width
	if width < 16 {
		width = 16
	}
	height := lc.Height
	if height < 2 {
		height = 2
	}
	if len(values) == 0 {
		empty := lc.Empty
		if empty == "" {
			empty = "(no data)"
		}
		return lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(empty)
	}

	min, max := minMax(values)
	gutter, labels := yAxis(min, max, height)
	plotCells := width - gutter - 1
	if plotCells < 4 {
		plotCells = 4
	}

	canvas := NewCanvas(plotCells, height)
	plot(canvas, values, min, max)

	lineStyle := lipgloss.NewStyle().Foreground(lc.Color)
	rows := canvas.Rows()
	var sb strings.Builder
	for i, row := range rows {
		sb.WriteString(labels[i])
		sb.WriteString(" ")
		sb.WriteString(lineStyle.Render(row))
		sb.WriteString("\n")
	}
	sb.WriteString(xAxis(gutter, plotCells, lc.XLeft, lc.XRight))
	return strings.TrimRight(sb.String(), "\n")
}

// plot maps each value to a dot and connects consecutive samples with a line.
func plot(c *Canvas, values []float64, min, max float64) {
	span := max - min
	dw, dh := c.DotWidth(), c.DotHeight()

	dotFor := func(i int) (int, int) {
		x := 0
		if len(values) > 1 {
			x = i * (dw - 1) / (len(values) - 1)
		}
		frac := 0.5 // constant series sits in the middle
		if span > 0 {
			frac = (values[i] - min) / span
		}
		y := int(float64(dh-1) * (1 - frac))
		return x, y
	}

	px, py := dotFor(0)
	c.Set(px, py)
	for i := 1; i < len(values); i++ {
		x, y := dotFor(i)
		c.Line(px, py, x, y)
		px, py = x, y
	}
}

// yAxis builds right-aligned tick labels for each plot row and returns the
// gutter width. Ticks are placed at the top (max), middle (mid), and bottom
// (min) rows; other rows are blank padding of the same width.
func yAxis(min, max float64, height int) (int, []string) {
	mid := (min + max) / 2
	top := HumanizeFloat(max)
	midL := HumanizeFloat(mid)
	bot := HumanizeFloat(min)

	gutter := len(top)
	for _, s := range []string{midL, bot} {
		if len(s) > gutter {
			gutter = len(s)
		}
	}

	axisStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	labels := make([]string, height)
	for i := range labels {
		labels[i] = axisStyle.Render(strings.Repeat(" ", gutter))
	}
	labels[0] = axisStyle.Render(pad(top, gutter))
	labels[height-1] = axisStyle.Render(pad(bot, gutter))
	if height > 2 {
		labels[height/2] = axisStyle.Render(pad(midL, gutter))
	}
	return gutter, labels
}

// xAxis renders the date labels beneath the plot, the left one flush with the
// plot's left edge and the right one flush with its right edge.
func xAxis(gutter, plotCells int, left, right string) string {
	if left == "" && right == "" {
		return ""
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	line := strings.Repeat(" ", gutter+1) + left
	gap := plotCells - len(left) - len(right)
	if gap < 1 {
		gap = 1
	}
	line += strings.Repeat(" ", gap) + right
	return style.Render(line)
}

func minMax(values []float64) (float64, float64) {
	min, max := values[0], values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max
}

// pad right-aligns s within width spaces.
func pad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat(" ", width-len(s)) + s
}
