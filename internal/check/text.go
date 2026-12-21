package check

import "strings"

// summarize returns the first non-empty line of s, trimmed and shortened to at
// most limit runes, so tool output can never flood a report line.
func summarize(s string, limit int) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if runes := []rune(line); len(runes) > limit {
			return string(runes[:limit]) + "…"
		}

		return line
	}

	return ""
}
