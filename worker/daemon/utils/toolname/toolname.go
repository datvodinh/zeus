// Package toolname finds one of our tools in the name that a harness gives a call of it: list_threads,
// mcp__coordinator__list_threads, coordinator_list_threads or "list_threads (coordinator)".
package toolname

import "strings"

// In is the one of these tools that a name stands for, or "".
func In(name string, tools []string) string {
	best := ""
	for _, t := range tools {
		if len(t) > len(best) && names(name, t) {
			best = t
		}
	}
	return best
}

func names(name, tool string) bool {
	for i := 0; ; {
		j := strings.Index(name[i:], tool)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(tool)
		if (start == 0 || !word(name[start-1], false)) && (end == len(name) || !word(name[end], true)) {
			return true
		}
		i = start + 1
	}
}

// word says whether b continues a name; before a tool, '_' separates a prefix such as coordinator_.
func word(b byte, after bool) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || after && b == '_'
}
