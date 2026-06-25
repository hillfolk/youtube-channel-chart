package chart

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanvas_Dimensions(t *testing.T) {
	c := NewCanvas(10, 4)
	assert.Equal(t, 20, c.DotWidth())
	assert.Equal(t, 16, c.DotHeight())

	// Clamped to at least 1×1.
	small := NewCanvas(0, -3)
	assert.Equal(t, 2, small.DotWidth())
	assert.Equal(t, 4, small.DotHeight())
}

func TestCanvas_SetMapsToCorrectBrailleBit(t *testing.T) {
	// Top-left dot (0,0) is Braille bit 0x01 → rune U+2801.
	c := NewCanvas(1, 1)
	c.Set(0, 0)
	assert.Equal(t, "⠁", c.String())

	// Bottom-right dot of a single cell (col 1, row 3) is bit 0x80 → U+2880.
	c2 := NewCanvas(1, 1)
	c2.Set(1, 3)
	assert.Equal(t, "⢀", c2.String())
}

func TestCanvas_SetIgnoresOutOfBounds(t *testing.T) {
	c := NewCanvas(2, 2)
	// None of these should panic or light a dot.
	c.Set(-1, 0)
	c.Set(0, -1)
	c.Set(c.DotWidth(), 0)
	c.Set(0, c.DotHeight())
	assert.Equal(t, strings.Repeat("⠀", 2)+"\n"+strings.Repeat("⠀", 2), c.String())
}

func TestCanvas_LineIsContinuous(t *testing.T) {
	// A diagonal line should light at least one dot in every cell column.
	c := NewCanvas(8, 4)
	c.Line(0, 0, c.DotWidth()-1, c.DotHeight()-1)

	rows := c.Rows()
	require.Len(t, rows, 4)
	for col := 0; col < 8; col++ {
		var lit bool
		for _, row := range rows {
			if []rune(row)[col] != '⠀' {
				lit = true
				break
			}
		}
		assert.True(t, lit, "column %d should have at least one lit dot", col)
	}
}
