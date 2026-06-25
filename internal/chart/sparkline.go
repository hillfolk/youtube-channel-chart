package chart

import "strings"

// sparkBlocks are the eight lower-block glyphs from ▁ (lowest) to █ (full),
// giving a sparkline three bits of vertical resolution per character.
var sparkBlocks = []rune("▁▂▃▄▅▆▇█")

// Sparkline renders values as a single-line bar strip of width characters.
// When there are more values than width, they are bucketed by averaging so the
// overall shape is preserved; when there are fewer, each value maps to one cell.
func Sparkline(values []float64, width int) string {
	if len(values) == 0 || width <= 0 {
		return ""
	}
	buckets := resample(values, width)

	min, max := buckets[0], buckets[0]
	for _, v := range buckets {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	var sb strings.Builder
	span := max - min
	for _, v := range buckets {
		idx := 0
		if span > 0 {
			idx = int((v - min) / span * float64(len(sparkBlocks)-1))
		}
		if idx < 0 {
			idx = 0
		}
		if idx >= len(sparkBlocks) {
			idx = len(sparkBlocks) - 1
		}
		sb.WriteRune(sparkBlocks[idx])
	}
	return sb.String()
}

// resample reduces (or passes through) values to exactly n points by averaging
// each contiguous bucket. With len(values) <= n the input is returned as-is.
func resample(values []float64, n int) []float64 {
	if len(values) <= n {
		return values
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		start := i * len(values) / n
		end := (i + 1) * len(values) / n
		if end <= start {
			end = start + 1
		}
		var sum float64
		for _, v := range values[start:end] {
			sum += v
		}
		out[i] = sum / float64(end-start)
	}
	return out
}
