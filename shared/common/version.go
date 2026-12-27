package common

import (
	"slices"
	"strconv"
	"strings"
)

// ParseVersion reads MAJOR.MINOR.PATCH (a leading v is fine). Anything else, "dev" among it, is no release.
func ParseVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// NewerVersion says that a is a later release than b. Of two that are not both releases neither is newer.
func NewerVersion(a, b string) bool {
	x, okA := ParseVersion(a)
	y, okB := ParseVersion(b)
	return okA && okB && slices.Compare(x[:], y[:]) > 0
}
