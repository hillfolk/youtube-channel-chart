// Package chart renders numeric series as terminal charts using Unicode Braille
// and block characters. It depends only on lipgloss for colour and is wholly
// decoupled from where the data comes from, mirroring how internal/progress is
// decoupled from the work it reports on.
//
// Braille gives each terminal cell a 2×4 grid of independently addressable dots
// (Unicode block U+2800–U+28FF), so a chart drawn on a Canvas has four times the
// vertical and twice the horizontal resolution of plain block characters.
package chart

import "strings"

// brailleDots maps a sub-cell coordinate (col 0–1, row 0–3) to its Braille bit.
// The standard dot numbering is non-linear in the low byte, which is why this
// is a lookup table rather than a shift.
var brailleDots = [2][4]byte{
	{0x01, 0x02, 0x04, 0x40}, // column 0: dots 1,2,3,7
	{0x08, 0x10, 0x20, 0x80}, // column 1: dots 4,5,6,8
}

// Canvas is a dot-addressable drawing surface backed by a grid of Braille cells.
// A canvas wCells×hCells characters wide exposes a dot grid of (2·wCells) ×
// (4·hCells) points, with the origin (0,0) at the TOP-left.
type Canvas struct {
	wCells, hCells int
	cells          []byte // row-major, len == wCells*hCells
}

// NewCanvas allocates a blank canvas measured in character cells. Non-positive
// dimensions are clamped to 1 so the canvas is always drawable.
func NewCanvas(wCells, hCells int) *Canvas {
	if wCells < 1 {
		wCells = 1
	}
	if hCells < 1 {
		hCells = 1
	}
	return &Canvas{
		wCells: wCells,
		hCells: hCells,
		cells:  make([]byte, wCells*hCells),
	}
}

// DotWidth and DotHeight report the resolution of the dot grid.
func (c *Canvas) DotWidth() int  { return c.wCells * 2 }
func (c *Canvas) DotHeight() int { return c.hCells * 4 }

// Set lights the dot at (x, y) in dot coordinates. Out-of-range points are
// silently ignored so callers can plot without bounds-checking every sample.
func (c *Canvas) Set(x, y int) {
	if x < 0 || y < 0 || x >= c.DotWidth() || y >= c.DotHeight() {
		return
	}
	cellX, cellY := x/2, y/4
	col, row := x%2, y%4
	c.cells[cellY*c.wCells+cellX] |= brailleDots[col][row]
}

// Line draws a straight line between two dot coordinates using Bresenham's
// algorithm, so consecutive data points connect into a continuous curve.
func (c *Canvas) Line(x0, y0, x1, y1 int) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx := step(x0, x1)
	sy := step(y0, y1)
	err := dx + dy
	for {
		c.Set(x0, y0)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// Rows renders the canvas as one string per character row (top to bottom),
// letting callers prepend axis labels per row before joining.
func (c *Canvas) Rows() []string {
	rows := make([]string, c.hCells)
	var sb strings.Builder
	for cy := 0; cy < c.hCells; cy++ {
		sb.Reset()
		for cx := 0; cx < c.wCells; cx++ {
			sb.WriteRune(rune(0x2800 + int(c.cells[cy*c.wCells+cx])))
		}
		rows[cy] = sb.String()
	}
	return rows
}

// String renders the whole canvas as a multi-line block of Braille.
func (c *Canvas) String() string {
	return strings.Join(c.Rows(), "\n")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func step(a, b int) int {
	if a < b {
		return 1
	}
	return -1
}
