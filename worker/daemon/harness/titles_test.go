package harness

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAgentToolTitleNamesEachAgentTool(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tool string
		in   map[string]any
		want string
	}{
		{"message_coordinator", nil, "Message the coordinator"},
		{"react", map[string]any{"emoji": "+1"}, "React +1"},
		{"post_progress", nil, "Update the checklist"},
		{"report_output", map[string]any{"name": "report.pdf"}, "Attach report.pdf"},
		{"computer_screenshot", nil, "Look at the screen"},
		{"computer_click", map[string]any{"x": 10, "y": 20}, "Click at 10, 20"},
		{"computer_type", map[string]any{"text": "hello"}, "Type hello"},
		{"computer_key", map[string]any{"keys": "ctrl+c"}, "Press ctrl+c"},
		{"computer_scroll", nil, "Scroll"},
		{"sessions_list", nil, "Look at other threads"},
		{"sessions_describe", nil, "Look at other threads"},
		{"sessions_history", nil, "Look at other threads"},
		{"sessions_send", nil, "Message another thread"},
		{"sessions_spawn", nil, "Start a sub-thread"},
		{"sessions_spawn", map[string]any{"title": "Fix the build"}, "Start a sub-thread: Fix the build"},
		{"sessions_wait", nil, "Wait for sub-threads"},
		{"capability_call", map[string]any{"command": "camera.snap", "node": "phone"}, "Run camera.snap on phone"},
		{"file_propose", map[string]any{"path": "notes/plan.md"}, "Propose notes/plan.md"},
		{"artifact_publish", map[string]any{"path": "artifacts/q4", "title": "Q4 plan"}, "Publish Q4 plan"},
		{"artifact_publish", map[string]any{"path": "artifacts/q4", "artifact": "q4-plan"}, "Publish q4-plan"},
		{"artifact_get", map[string]any{"artifact": "q4-plan"}, "Get q4-plan"},
		{"artifact_list", map[string]any{}, "Look at the artifacts"},
		{"some_new_tool", nil, "some new tool"},
		{"", nil, ""},
	}
	for _, c := range cases {
		if got := AgentToolTitle(c.tool, c.in); got != c.want {
			t.Errorf("AgentToolTitle(%q, %v) = %q, want %q", c.tool, c.in, got, c.want)
		}
	}
}

func TestCoordToolTitleNamesEachCoordinatorTool(t *testing.T) {
	t.Parallel()
	cases := []struct {
		tool string
		in   map[string]any
		want string
	}{
		{"start_thread", nil, "Start a thread"},
		{"start_thread", map[string]any{"title": "Ship it"}, "Start a thread: Ship it"},
		{"start_thread", map[string]any{"title": 4}, "Start a thread"},
		{"message_thread", nil, "Message a thread"},
		{"forward_message", nil, "Forward your message to a thread"},
		{"react", map[string]any{"emoji": "eyes"}, "React eyes"},
		{"list_threads", nil, "Look at the threads"},
		{"read_thread", nil, "Read a thread"},
		{"request_decision", nil, "Ask you to decide"},
		{"set_thread_model", nil, "Change a thread's model"},
		{"resolve_thread", nil, "Resolve a thread"},
		{"reopen_thread", nil, "Reopen a thread"},
		{"merge_pull_request", nil, "Merge a pull request"},
		{"pull_request_files", nil, "Read a pull request's files"},
		{"files_review", nil, "Review proposed files"},
		{"resume_thread", nil, "Resume a thread"},
		{"memory_read", nil, "Read project memory"},
		{"memory_write", nil, "Save to project memory"},
		{"usage", nil, "Check usage"},
		{"fleet", nil, "Check the computers"},
		{"connections", nil, "Check the connections"},
		{"schedule_create", nil, "Create a schedule"},
		{"schedule_update", nil, "Change a schedule"},
		{"schedule_list", nil, "Look at the schedules"},
		{"schedule_runs", nil, "Look at the schedules"},
		{"schedule_run_now", nil, "Run a schedule now"},
		{"schedule_pause", nil, "Pause a schedule"},
		{"brand_new_tool", nil, "brand new tool"},
	}
	for _, c := range cases {
		if got := CoordToolTitle(c.tool, c.in); got != c.want {
			t.Errorf("CoordToolTitle(%q, %v) = %q, want %q", c.tool, c.in, got, c.want)
		}
	}
}

func TestToolTitlesOfAsciiInputAreValidText(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"computer_type", "sessions_spawn", "react", "unknown_tool"} {
		got := AgentToolTitle(tool, map[string]any{"text": strings.Repeat("x", 500), "title": strings.Repeat("y", 500), "emoji": "ok"})
		if !utf8.ValidString(got) {
			t.Errorf("%s: title is not valid UTF-8: %q", tool, got)
		}
	}
}
