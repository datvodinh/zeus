package toolname

import "testing"

func TestEveryHarnesssNameForAToolIsThatTool(t *testing.T) {
	t.Parallel()
	tools := []string{"threads", "list_threads", "usage", "read_thread", "thread"}
	for _, tool := range tools {
		for _, name := range []string{tool, "mcp__coordinator__" + tool, "coordinator_" + tool, "coordinator." + tool, tool + " (coordinator MCP Server)"} {
			// "mcp__x__list_threads" ends in the name of another tool too: the longest is meant.
			want := tool
			if got := In(name, tools); got != want {
				t.Errorf("%q stands for %q, want %q", name, got, want)
			}
		}
	}
	for _, name := range []string{"", "other", "Look at the thread_list", "list_threadsx", "xusage", "usage_now", "mcp__github__create_issue"} {
		if got := In(name, tools); got != "" {
			t.Errorf("%q stands for %q", name, got)
		}
	}
}
