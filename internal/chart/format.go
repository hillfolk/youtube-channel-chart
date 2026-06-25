package chart

import (
	"fmt"
	"math"
	"strconv"
)

// Humanize renders a count compactly: 950 → "950", 1_234 → "1.23K",
// 12_300_000 → "12.3M". It keeps three significant figures so axis ticks and
// summary numbers stay narrow without losing useful precision.
func Humanize(n int64) string {
	if n < 0 {
		return "-" + Humanize(-n)
	}
	if n < 1000 {
		return strconv.FormatInt(n, 10)
	}
	units := []string{"K", "M", "B", "T"}
	f := float64(n)
	i := -1
	// Divide at 999.5 rather than 1000 so a value that would round up to "1000X"
	// (e.g. 999,999) carries cleanly into the next unit as "1M".
	for f >= 999.5 && i < len(units)-1 {
		f /= 1000
		i++
	}
	return trimZeros(sigFigs(f, 3)) + units[i]
}

// HumanizeFloat formats a float the same way Humanize formats an integer, used
// for axis ticks that fall between samples.
func HumanizeFloat(f float64) string {
	if math.Abs(f) < 1000 {
		return trimZeros(sigFigs(f, 3))
	}
	return Humanize(int64(math.Round(f)))
}

// sigFigs formats f with enough decimals to show `figs` significant digits.
func sigFigs(f float64, figs int) string {
	if f == 0 {
		return "0"
	}
	digits := int(math.Floor(math.Log10(math.Abs(f)))) + 1
	dec := figs - digits
	if dec < 0 {
		dec = 0
	}
	return strconv.FormatFloat(f, 'f', dec, 64)
}

// trimZeros removes trailing zeros and a dangling decimal point ("1.20" → "1.2").
func trimZeros(s string) string {
	if !contains(s, '.') {
		return s
	}
	end := len(s)
	for end > 0 && s[end-1] == '0' {
		end--
	}
	if end > 0 && s[end-1] == '.' {
		end--
	}
	return s[:end]
}

func contains(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return true
		}
	}
	return false
}

// Signed prefixes a non-negative delta with '+' so growth reads as "+12.3K".
func Signed(n int64) string {
	if n >= 0 {
		return "+" + Humanize(n)
	}
	return Humanize(n)
}

// Percent formats a percentage with one decimal and an explicit sign, e.g. "+18.4%".
func Percent(p float64) string {
	return fmt.Sprintf("%+.1f%%", p)
}
