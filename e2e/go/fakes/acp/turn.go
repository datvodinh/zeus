package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"example.com/app/e2e/fakes/about"
)

func (f *fake) prompt(m msg, p map[string]any) {
	var text strings.Builder
	if items, ok := p["prompt"].([]any); ok {
		for _, it := range items {
			if o, ok := it.(map[string]any); ok {
				if t, _ := o["text"].(string); t != "" {
					text.WriteString(t)
				}
			}
		}
	}
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		f.record("acp_prompt_refused", map[string]any{})
		f.fail(m.ID, "a prompt is already running")
		return
	}
	f.running = true
	f.stop = make(chan struct{}, 1)
	f.mu.Unlock()
	go func() {
		stop := f.runPrompt(text.String())
		f.mu.Lock()
		f.running = false
		f.mu.Unlock()
		if stop == "limit" {
			f.fail(m.ID, "You've reached your usage limit for this plan. Try again in 2h30m.")
			return
		}
		f.reply(m.ID, map[string]any{"stopReason": stop})
	}()
}

func (f *fake) runPrompt(input string) string {
	f.record("acp_prompt", map[string]any{"input": input, "model": f.model})
	f.remember("user", input)
	f.env = map[string]any{}
	lines := strings.Split(input, "\n")
	for _, line := range slices.Backward(lines) {
		if l := strings.TrimSpace(line); strings.HasPrefix(l, "{") && json.Unmarshal([]byte(l), &f.env) == nil {
			break
		}
	}
	event := about.Event(input)
	var rule *Rule
	for i := range f.scen.Rules {
		r := &f.scen.Rules[i]
		if (r.Once && f.used[i]) || (r.Model != "" && r.Model != f.model) {
			continue
		}
		ok := true
		for _, mt := range r.Match {
			if !strings.Contains(event, mt) {
				ok = false
				break
			}
		}
		if ok {
			f.used[i] = true
			rule = r
			break
		}
	}
	if rule == nil {
		f.text("I have nothing scripted for this.")
		return "end_turn"
	}
	for _, st := range rule.Steps {
		switch {
		case st.SleepMs > 0:
			select {
			case <-time.After(time.Duration(st.SleepMs) * time.Millisecond):
			case <-f.stop:
				f.record("interrupted", map[string]any{})
				return "cancelled"
			}
		case st.Text != "":
			f.text(f.expand(st.Text))
		case st.Think != "":
			f.update(map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]any{"type": "text", "text": st.Think}})
		case st.Cmd != "":
			f.command(f.expand(st.Cmd))
		case st.Write != nil:
			f.write(st.Write["path"], f.expand(st.Write["content"]))
		case st.MCP != "":
			f.callMCP(st.MCP, f.expandMap(st.Args))
		case st.Todo != nil:
			entries := []any{}
			for _, t := range st.Todo {
				entries = append(entries, map[string]any{"content": t["content"], "status": t["status"], "priority": "medium"})
			}
			f.update(map[string]any{"sessionUpdate": "plan", "entries": entries})
		case st.Fail != "":
			fmt.Fprintln(os.Stderr, st.Fail)
			os.Exit(1)
		case st.Limit:
			return "limit"
		case st.Exit:
			go func() {
				time.Sleep(300 * time.Millisecond)
				os.Exit(0)
			}()
			return "end_turn"
		}
	}
	return "end_turn"
}

func (f *fake) text(t string) {
	words := strings.SplitAfter(t, " ")
	for i := 0; i < len(words); i += 3 {
		f.update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": strings.Join(words[i:min(i+3, len(words))], "")}})
	}
	f.remember("agent", t)
}

func (f *fake) toolID() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.toolN++
	return fmt.Sprintf("call_%d", f.toolN)
}

func (f *fake) permit(tc map[string]any) bool {
	res := f.ask("session/request_permission", map[string]any{"sessionId": f.session, "toolCall": tc, "options": []any{
		map[string]any{"optionId": "once", "name": "Allow once", "kind": "allow_once"},
		map[string]any{"optionId": "always", "name": "Always allow", "kind": "allow_always"},
		map[string]any{"optionId": "reject", "name": "Reject", "kind": "reject_once"},
	}})
	var r struct {
		Outcome struct {
			Outcome  string `json:"outcome"`
			OptionID string `json:"optionId"`
		} `json:"outcome"`
	}
	_ = json.Unmarshal(res, &r)
	f.record("acp_permission", map[string]any{"title": tc["title"], "kind": tc["kind"], "outcome": r.Outcome.Outcome, "option": r.Outcome.OptionID})
	return r.Outcome.Outcome == "selected" && (r.Outcome.OptionID == "once" || r.Outcome.OptionID == "always")
}

func (f *fake) command(command string) {
	id := f.toolID()
	tc := map[string]any{"toolCallId": id, "title": command, "kind": "execute", "status": "pending", "rawInput": map[string]any{"command": command, "description": "run it"}}
	f.update(merge(map[string]any{"sessionUpdate": "tool_call"}, tc))
	if !f.permit(map[string]any{"toolCallId": id, "title": command, "kind": "execute", "rawInput": map[string]any{"command": command}}) {
		f.update(map[string]any{
			"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed",
			"content": []any{map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": "The user rejected permission to use this tool"}}},
		})
		return
	}
	f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "in_progress"})
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = f.cwd
	out, err := cmd.CombinedOutput()
	f.record("exec", map[string]any{"command": command, "ok": err == nil})
	status := "completed"
	if err != nil {
		status = "failed"
	}
	f.update(map[string]any{
		"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status, "rawOutput": map[string]any{"output": string(out)},
		"content": []any{map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": string(out)}}},
	})
}

func (f *fake) write(path, content string) {
	full := path
	if !filepath.IsAbs(full) {
		full = filepath.Join(f.cwd, path)
	}
	id := f.toolID()
	f.update(map[string]any{
		"sessionUpdate": "tool_call", "toolCallId": id, "title": "write", "kind": "edit", "status": "pending",
		"rawInput": map[string]any{"filePath": full, "content": content}, "locations": []any{map[string]any{"path": full}},
	})
	if !f.permit(map[string]any{"toolCallId": id, "title": "write", "kind": "edit", "rawInput": map[string]any{"filePath": full}}) {
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": id, "status": "failed"})
		return
	}
	status := "completed"
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		status = "failed"
	}
	f.update(map[string]any{
		"sessionUpdate": "tool_call_update", "toolCallId": id, "status": status,
		"content": []any{map[string]any{"type": "diff", "path": full, "oldText": nil, "newText": content}},
	})
}
