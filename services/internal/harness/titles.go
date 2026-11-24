package harness

import (
	"fmt"
	"strings"
)

// AgentToolTitle is the line a call to one of the session's own agent tools shows, for every harness.
func AgentToolTitle(t string, in map[string]any) string {
	str := func(in map[string]any, k string) string {
		v, _ := in[k].(string)
		return v
	}
	truncate := func(s string, n int) string {
		if len(s) <= n {
			return s
		}
		return s[:n] + "…"
	}
	switch t {
	case "message_coordinator":
		return "Message the coordinator"
	case "post_progress":
		return "Update the checklist"
	case "report_output":
		return "Attach " + str(in, "name")
	case "computer_screenshot":
		return "Look at the screen"
	case "computer_click":
		return fmt.Sprintf("Click at %v, %v", in["x"], in["y"])
	case "computer_type":
		return "Type " + truncate(str(in, "text"), 40)
	case "computer_key":
		return "Press " + str(in, "keys")
	case "computer_scroll":
		return "Scroll"
	case "sessions_list", "sessions_describe", "sessions_history":
		return "Look at other threads"
	case "sessions_send":
		return "Message another thread"
	case "sessions_spawn":
		if v := str(in, "title"); v != "" {
			return "Start a sub-thread: " + truncate(v, 50)
		}
		return "Start a sub-thread"
	case "sessions_wait":
		return "Wait for sub-threads"
	case "capability_call":
		return "Run " + str(in, "command") + " on " + str(in, "node")
	}
	return strings.ReplaceAll(t, "_", " ")
}
