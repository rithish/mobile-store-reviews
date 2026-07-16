package play

import "strings"

// titleFromBody derives a display title when the store provides none.
// Uses the first line of the review text, capped at 120 runes.
func titleFromBody(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	if idx := strings.IndexByte(body, '\n'); idx >= 0 {
		body = strings.TrimSpace(body[:idx])
	}
	const maxLen = 120
	if len(body) <= maxLen {
		return body
	}
	return strings.TrimSpace(body[:maxLen]) + "…"
}
