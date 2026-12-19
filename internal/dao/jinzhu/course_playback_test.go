package jinzhu

import (
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

func TestVideoCoverage(t *testing.T) {
	for _, test := range []struct {
		name              string
		from, to, elapsed int64
		ended, ok         bool
	}{
		{"complete", 0, 24000, 24000, true, true},
		{"faster playback", 0, 24000, 3000, true, true},
		{"time rounding", 80, 23920, 24000, true, true},
		{"seek to end", 23000, 24000, 24000, true, false},
		{"unfinished", 0, 20000, 24000, true, false},
		{"not ended", 0, 24000, 24000, false, false},
		{"overrun", 0, 25000, 24000, true, false},
		{"negative offset", -1, 24000, 24000, true, false},
		{"no elapsed time", 0, 24000, 0, true, false},
		{"future start", 0, 24000, -1, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			v := core.WatchedVideo{FromMS: test.from, ToMS: test.to, DurationMS: 24000, Ended: test.ended}
			if coversVideo(v, test.elapsed) != test.ok {
				t.Errorf("coverage %+v elapsed %d ms, expected %t", v, test.elapsed, test.ok)
			}
		})
	}
}
