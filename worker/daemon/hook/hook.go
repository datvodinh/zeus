package hook

import (
	"encoding/json"
	"net/url"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// Input is what Claude Code sends a PreToolUse hook.
type Input struct {
	Event     string         `json:"hook_event_name"`
	Tool      string         `json:"tool_name"`
	ToolInput map[string]any `json:"tool_input"`
	ToolUseID string         `json:"tool_use_id"`
	Cwd       string         `json:"cwd"`
}

// Ours reports tools that are the session's own agent tools, which the hook allows: they only talk to the broker,
// and the computer tools ask policy themselves when they act, with the label under the action read then.
func Ours(tool string) bool {
	return strings.HasPrefix(tool, "mcp__agent__") || tool == "TodoWrite" || tool == "Task" || tool == "Agent"
}

func s(in map[string]any, k string) string {
	v, _ := in[k].(string)
	return v
}

// Approval normalizes a tool call into an approval request (architecture, Approvals).
func Approval(harness string, in Input) *pb.Approval {
	a := &pb.Approval{Harness: harness, Cwd: in.Cwd}
	ti := in.ToolInput
	switch in.Tool {
	case "Bash":
		a.Action, a.Detail = "shell", s(ti, "command")
		a.Why = s(ti, "description")
		if Pushes(a.Detail) {
			a.Action = "push"
		}
	case "Write", "Edit", "MultiEdit":
		a.Action, a.Detail = "file_write", s(ti, "file_path")
	case "NotebookEdit":
		a.Action, a.Detail = "file_write", s(ti, "notebook_path")
	case "Read", "Grep", "Glob", "LS", "NotebookRead":
		a.Action = "file_read"
		a.Detail = s(ti, "file_path") + s(ti, "path") + s(ti, "pattern")
	case "WebFetch":
		a.Action = "network"
		if u, err := url.Parse(s(ti, "url")); err == nil {
			a.Detail = u.Host
		}
	case "WebSearch":
		a.Action, a.Detail = "network", "search: "+s(ti, "query")
	default:
		if t, ok := strings.CutPrefix(in.Tool, "mcp__agent__computer_"); ok {
			a.Action = "cu_action"
			a.Detail = t
			if txt := s(ti, "text"); txt != "" {
				a.Detail += ": " + txt
			}
			if k := s(ti, "keys"); k != "" {
				a.Detail += ": " + k
			}
			a.Why = s(ti, "why")
		} else {
			b, _ := json.Marshal(ti)
			a.Action, a.Detail = "capability", in.Tool+" "+string(b)
		}
	}
	return a
}

// Output is the hook's answer.
func Output(allow bool, reason string) []byte {
	d := "deny"
	if allow {
		d = "allow"
	}
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "PreToolUse", "permissionDecision": d, "permissionDecisionReason": reason,
	}})
	return b
}

// Rewritten allows the tool call with its input changed, as Claude Code's PreToolUse hook may.
func Rewritten(reason string, input map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "PreToolUse", "permissionDecision": "allow", "permissionDecisionReason": reason, "updatedInput": input,
	}})
	return b
}

// Pushes spots commands that publish work outside the machine.
func Pushes(cmd string) bool {
	for _, p := range []string{"git push", "gh pr merge", "gh release create", "npm publish", "cargo publish"} {
		if strings.Contains(cmd, p) {
			return true
		}
	}
	return false
}
