// Package text holds small text helpers shared by the services.
package text

import "strings"

// OneLine folds s to one line of at most n characters, ending in an ellipsis when it was cut.
func OneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// NonNil is v, or an empty list when v is nil, so it encodes as [] and not null.
func NonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}
