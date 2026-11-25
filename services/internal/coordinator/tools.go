package coordinator

import (
	m "example.com/app/services/internal/common/mcpstdio"
)

// Tools are the coordinator's MCP tools. The coordinator holds no secrets and cannot approve anything.
func Tools() []m.Tool {
	needs := m.Obj(map[string]any{
		"kind":    m.Str("computer | code | capability"),
		"os":      m.Str("macos | linux | windows, empty for any"),
		"apps":    m.Arr(m.Str("app"), "apps the computer must have"),
		"env":     m.Str("dev | staging | prod"),
		"repo":    m.Str("repository name"),
		"secrets": m.Arr(m.Str("secret name"), "secrets the work needs"),
		"prefer":  m.Arr(m.Str("machine name"), "preferred computers, e.g. from an @mention"),
	})
	schedule := map[string]any{
		"id":        m.Str("schedule id (update only)"),
		"name":      m.Str("short name, e.g. Nightly invoice sync"),
		"kind":      m.Str("script | agent"),
		"cron":      m.Str("5-field cron in tz, e.g. 0 2 * * * (one of cron, every, at)"),
		"every":     m.Str("interval like 15m or 6h"),
		"at":        m.Str("RFC 3339 time for a single run"),
		"tz":        m.Str("IANA zone; default the workspace zone"),
		"run":       m.Str("script: the command or script path, run in the repo"),
		"goal":      m.Str("agent: the brief for each run's thread"),
		"env":       m.Str("dev | staging | prod"),
		"machine":   m.Str("pin to a machine name (optional)"),
		"secrets":   m.Arr(m.Str("credential name"), "secrets the run may lease"),
		"egress":    m.Arr(m.Str("host glob"), "hosts it may reach"),
		"commands":  m.Arr(m.Str("command"), "commands it may run"),
		"overlap":   m.Str("skip | queue | replace | allow (default skip)"),
		"catchup":   m.Str("none | latest:1h | all:6h (default latest:1h)"),
		"retries":   m.Num("retries on infrastructure failure (default 2)"),
		"timeout_s": m.Num("time limit in seconds (default 600)"),
		"runtime":   m.Str("scripts: sandbox or host (default: a sandbox where the computer has one)"),
		"notify":    m.Str("always | on_failure | never | digest (default on_failure)"),
	}
	return []m.Tool{
		{Name: "post_message", Description: "Post a message in the project chat that points at threads (thread_refs). Your plain text is already your reply.",
			Schema: m.Obj(map[string]any{"text": m.Str("markdown"), "thread_refs": m.Arr(m.Str("thread id"), "threads this message is about")}, "text")},
		{Name: "start_thread", Description: "Start a thread for a piece of work. The broker picks the computer from needs; you never pick one.",
			Schema: m.Obj(map[string]any{"title": m.Str("3-6 words, verb first"), "goal": m.Str("the full brief for the worker"), "needs": needs,
				"harness": m.Str("optional harness, e.g. claude-code"), "model": m.Str("optional model"), "parent": m.Str("parent thread id for a sub-thread")}, "title", "goal")},
		{Name: "message_thread", Description: "Send a thread a message. Between turns it wakes the thread; a resolved thread reopens. steer puts it into the running turn now.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id"), "text": m.Str("message"), "steer": map[string]any{"type": "boolean", "description": "interrupt the running turn with this message"}}, "thread", "text")},
		{Name: "list_threads", Description: "List the project's threads with state and latest line.",
			Schema: m.Obj(map[string]any{"state": m.Str("optional filter: working | needs_you | review_ready | done | failed | paused")})},
		{Name: "read_thread", Description: "Read a thread's messages, tools and checklist.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id"), "since": m.Num("only after this seq")}, "thread")},
		{Name: "request_decision", Description: "Put a choice in front of the person as a card. Recommend one option.",
			Schema: m.Obj(map[string]any{"question": m.Str("question"), "options": m.Arr(m.Str("option"), "2-4 options"), "recommended": m.Num("index of the recommended option")}, "question", "options")},
		{Name: "set_thread_model", Description: "Change a thread's model within its provider.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id"), "model": m.Str("model")}, "thread", "model")},
		{Name: "resolve_thread", Description: "Mark a thread done when its goal is met and nothing is left for anyone. Its process closes.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id")}, "thread")},
		{Name: "reopen_thread", Description: "Reopen a resolved thread; the next message to it resumes from where it stopped.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id")}, "thread")},
		{Name: "resume_thread", Description: "Place a paused or failed thread again.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id")}, "thread")},
		{Name: "memory_read", Description: "Read project memory. Without path, lists files.",
			Schema: m.Obj(map[string]any{"path": m.Str("file name")})},
		{Name: "memory_write", Description: "Write a project memory file (one subject per file).",
			Schema: m.Obj(map[string]any{"path": m.Str("file name"), "text": m.Str("content")}, "path", "text")},
		{Name: "usage", Description: "Subscription and API usage, limits and spend.", Schema: m.Obj(map[string]any{})},
		{Name: "fleet", Description: "The project's computers: role, environment, online, busy.", Schema: m.Obj(map[string]any{})},
		{Name: "schedule_create", Description: "Create a schedule that runs a script or an agent thread on a trigger. It waits for the person's approval in the Inbox, showing exactly what it may do.",
			Schema: m.Obj(schedule, "name", "kind")},
		{Name: "schedule_update", Description: "Change a schedule. Widening what it may do needs approval again.",
			Schema: m.Obj(schedule, "id")},
		{Name: "schedule_list", Description: "List the project's schedules with their last run.", Schema: m.Obj(map[string]any{})},
		{Name: "schedule_runs", Description: "A schedule's run history with exit codes and logs.",
			Schema: m.Obj(map[string]any{"id": m.Str("schedule id")}, "id")},
		{Name: "schedule_run_now", Description: "Run a schedule now.", Schema: m.Obj(map[string]any{"id": m.Str("schedule id")}, "id")},
		{Name: "schedule_pause", Description: "Pause a schedule. Only the person can delete one.", Schema: m.Obj(map[string]any{"id": m.Str("schedule id")}, "id")},
	}
}

// ToolNames are the allowed tool names for the host harness.
func ToolNames() []string {
	var out []string
	for _, t := range Tools() {
		out = append(out, "mcp__coordinator__"+t.Name)
	}
	return out
}
