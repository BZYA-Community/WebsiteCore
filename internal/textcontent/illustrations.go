package textcontent

import (
	"regexp"
	"strconv"
)

// A reference is local only when its slot belongs to the submission under
// review. Never strip arbitrary URLs or nested markup during media detection.
var illustration = regexp.MustCompile(`!\[[^\[\]<>\r\n]*\]\(#asset-([1-9][0-9]{0,4})\)`)

// WithoutIllustrations removes internal image markers from card summaries.
// For the media check, keep every marker whose attachment cannot be verified.
func WithoutIllustrations(markdown string, allowed func(int) bool) string {
	if allowed == nil {
		return illustration.ReplaceAllString(markdown, "")
	}
	return illustration.ReplaceAllStringFunc(markdown, func(marker string) string {
		match := illustration.FindStringSubmatch(marker)
		slot, err := strconv.Atoi(match[1])
		if err == nil && allowed(slot) {
			return ""
		}
		return marker
	})
}
