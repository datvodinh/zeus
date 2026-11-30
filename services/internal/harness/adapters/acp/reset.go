package acp

import (
	"regexp"
	"strconv"
	"time"
)

var (
	retryAfter = regexp.MustCompile(`(?i)retry[- _]?after["':=\s]+(\d+)`)
	tryAgainIn = regexp.MustCompile(`(?i)(?:try again|resets?) in\s+(?:(\d+)\s*h(?:ours?)?)?\s*(?:(\d+)\s*m(?:in(?:utes?)?)?)?`)
	resetsAt   = regexp.MustCompile(`(?i)resets?(?:_at| at)?["':=\s]+(\d{4}-\d\d-\d\dT[0-9:.]+(?:Z|[+-]\d\d:\d\d))`)
)

// resetOf reads when a limit resets from the agent's error: a Retry-After in seconds, "try again in 2h30m" or a
// reset time. ACP has no field for it; an hour is assumed when the error says nothing.
func resetOf(msg string, now time.Time) time.Time {
	if m := retryAfter.FindStringSubmatch(msg); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return now.Add(time.Duration(n) * time.Second)
		}
	}
	if m := resetsAt.FindStringSubmatch(msg); m != nil {
		if t, err := time.Parse(time.RFC3339, m[1]); err == nil && t.After(now) {
			return t
		}
	}
	if m := tryAgainIn.FindStringSubmatch(msg); len(m) == 3 && (m[1] != "" || m[2] != "") {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		return now.Add(time.Duration(h)*time.Hour + time.Duration(mi)*time.Minute)
	}
	return now.Add(time.Hour)
}
