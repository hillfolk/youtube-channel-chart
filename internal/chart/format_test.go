package chart

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHumanize(t *testing.T) {
	cases := map[int64]string{
		0:             "0",
		999:           "999",
		1000:          "1K",
		1234:          "1.23K",
		12_300:        "12.3K",
		999_999:       "1M", // rounds up across the boundary
		1_500_000:     "1.5M",
		12_300_000:    "12.3M",
		2_000_000_000: "2B",
	}
	for in, want := range cases {
		assert.Equal(t, want, Humanize(in), "Humanize(%d)", in)
	}
	assert.Equal(t, "-1.5K", Humanize(-1500))
}

func TestSigned(t *testing.T) {
	assert.Equal(t, "+1.2K", Signed(1200))
	assert.Equal(t, "+0", Signed(0))
	assert.Equal(t, "-500", Signed(-500))
}

func TestPercent(t *testing.T) {
	assert.Equal(t, "+18.4%", Percent(18.42))
	assert.Equal(t, "-5.0%", Percent(-5))
}

func TestHumanizeFloat(t *testing.T) {
	assert.Equal(t, "91.3", HumanizeFloat(91.34))
	assert.Equal(t, "1.5K", HumanizeFloat(1500))
}
