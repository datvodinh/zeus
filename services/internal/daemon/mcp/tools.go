package mcp

import (
	m "example.com/app/services/internal/common/mcpstdio"
)

// AgentTools are the tools every worker session gets as the "agent" MCP server.
func AgentTools(computer bool) []m.Tool {
	ts := []m.Tool{
		{Name: "message_coordinator", Description: "Send the project's coordinator a message: a result, a blocker, or a question for the person (set question=true and keep working on what you can).",
			Schema: m.Obj(map[string]any{"text": m.Str("the message"), "question": m.Bool("true when you need the person to answer")}, "text")},
		{Name: "post_progress", Description: "Replace this thread's checklist. States: done, now, todo. Post it when you start and update it as steps finish.",
			Schema: m.Obj(map[string]any{"checklist": m.Arr(m.Obj(map[string]any{"text": m.Str("step"), "state": m.Str("done | now | todo")}, "text", "state"), "the whole checklist")}, "checklist")},
		{Name: "open_pull_request", Description: "Open a pull request for a branch you pushed. The person approves it in their Inbox first. Head defaults to the checked-out branch, repo to origin, base to the default branch.",
			Schema: m.Obj(map[string]any{"title": m.Str("title"), "body": m.Str("description in Markdown"), "head": m.Str("branch you pushed"),
				"base": m.Str("branch to merge into"), "repo": m.Str("owner/name"), "draft": m.Bool("open as a draft")}, "title")},
		{Name: "report_output", Description: "Attach an output to this thread: a file you made, a pull request, or a link.",
			Schema: m.Obj(map[string]any{"kind": m.Str("file | pr | link | screenshot"), "name": m.Str("short name"), "url": m.Str("link or path")}, "name")},
	}
	if computer {
		ts = append(ts,
			m.Tool{Name: "computer_screenshot", Description: "Look at the computer's screen. Returns a JPEG.", Schema: m.Obj(map[string]any{})},
			m.Tool{Name: "computer_click", Description: "Click at a screen position.",
				Schema: m.Obj(map[string]any{"x": m.Num("x in pixels"), "y": m.Num("y in pixels"), "button": m.Str("left | right | double"), "why": m.Str("what this click does")}, "x", "y")},
			m.Tool{Name: "computer_type", Description: "Type text at the focus.", Schema: m.Obj(map[string]any{"text": m.Str("text to type"), "why": m.Str("what this does")}, "text")},
			m.Tool{Name: "computer_key", Description: "Press keys, e.g. enter or ctrl+s.", Schema: m.Obj(map[string]any{"keys": m.Str("keys joined with +"), "why": m.Str("what this does")}, "keys")},
			m.Tool{Name: "computer_scroll", Description: "Scroll at a position.", Schema: m.Obj(map[string]any{"x": m.Num("x"), "y": m.Num("y"), "dy": m.Num("lines, positive scrolls down")}, "dy")},
		)
	}
	return ts
}
