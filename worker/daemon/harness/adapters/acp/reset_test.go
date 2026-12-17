package acp

import (
	"testing"
	"time"
)

func TestResetOfReadsWhenALimitResets(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		msg  string
		want time.Duration
	}{
		{"", time.Hour},
		{"rate limit reached", time.Hour},
		{"Rate limit exceeded, retry after 120", 2 * time.Minute},
		{`{"error":"limited","retry_after": 30}`, 30 * time.Second},
		{"Retry-After: 7", 7 * time.Second},
		{"retryafter=90", 90 * time.Second},
		{"retry after 0", time.Hour},
		{"retry after soon", time.Hour},
		{"retry after 99999999999999999999999", time.Hour},
		{"usage limit reached, try again in 2h30m", 150 * time.Minute},
		{"Try again in 5 hours", 5 * time.Hour},
		{"try again in 45 minutes", 45 * time.Minute},
		{"limit resets in 3h 15min", 195 * time.Minute},
		{"try again in a while", time.Hour},
		{"quota resets at 2026-03-01T18:00:00Z", 6 * time.Hour},
		{`{"resets_at":"2026-03-01T14:30:00+01:00"}`, 90 * time.Minute},
		{"resets at 2026-02-28T00:00:00Z", time.Hour},
		{"resets at 2026-13-45T99:99:99Z", time.Hour},
		{"retry after 60, resets at 2026-03-01T18:00:00Z", time.Minute},
	}
	for _, c := range cases {
		if got := resetOf(c.msg, now).Sub(now); got != c.want {
			t.Errorf("resetOf(%q) = now + %v, want now + %v", c.msg, got, c.want)
		}
	}
}
