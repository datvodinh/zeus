package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"example.com/app/e2e/fakes/about"
)

func (f *fake) startTurn(m msg, p map[string]any) {
	var input strings.Builder
	if items, ok := p["input"].([]any); ok {
		for _, it := range items {
			if o, ok := it.(map[string]any); ok {
				if t, _ := o["text"].(string); t != "" {
					input.WriteString(t)
				}
			}
		}
	}
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		f.record("cx_turn_refused", map[string]any{})
		f.fail(m.ID, "a turn is already running")
		return
	}
	f.running = true
	f.turnN++
	f.turnID = fmt.Sprintf("turn_%d", f.turnN)
	f.stop = make(chan struct{}, 1)
	if v, _ := p["model"].(string); v != "" {
		f.model = v
	}
	turn := f.turnID
	f.mu.Unlock()
	f.reply(m.ID, map[string]any{"turn": map[string]any{"id": turn, "status": "inProgress", "items": []any{}}})
	f.note("turn/started", map[string]any{"threadId": f.thread, "turn": map[string]any{"id": turn, "status": "inProgress", "items": []any{}}})
	go f.runTurn(turn, input.String())
}

func (f *fake) item(kind string, fields map[string]any) map[string]any {
	f.mu.Lock()
	f.itemN++
	id := fmt.Sprintf("item_%d", f.itemN)
	f.mu.Unlock()
	it := map[string]any{"type": kind, "id": id}
	maps.Copy(it, fields)
	return it
}

func (f *fake) started(turn string, it map[string]any) {
	f.note("item/started", map[string]any{"threadId": f.thread, "turnId": turn, "item": it, "startedAtMs": time.Now().UnixMilli()})
}

func (f *fake) completed(turn string, it map[string]any) {
	f.note("item/completed", map[string]any{"threadId": f.thread, "turnId": turn, "item": it, "completedAtMs": time.Now().UnixMilli()})
}

func (f *fake) runTurn(turn, input string) {
	f.record("cx_turn", map[string]any{"input": input, "model": f.model, "turn": turn})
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
		f.text(turn, "I have nothing scripted for this.")
		f.end(turn, "completed", nil)
		return
	}
	for _, st := range rule.Steps {
		switch {
		case st.SleepMs > 0:
			select {
			case <-time.After(time.Duration(st.SleepMs) * time.Millisecond):
			case <-f.stop:
				f.record("interrupted", map[string]any{})
				f.end(turn, "interrupted", nil)
				return
			}
		case st.Refresh:
			raw := f.ask("account/chatgptAuthTokens/refresh", map[string]any{"reason": "unauthorized", "previousAccountId": "acct-fake"})
			var r struct {
				Access  string `json:"accessToken"`
				Account string `json:"chatgptAccountId"`
			}
			_ = json.Unmarshal(raw, &r)
			if r.Access != "" {
				f.tokens = r.Access
			}
			f.record("cx_tokens_refreshed", map[string]any{"hash": hashOf(r.Access), "account": r.Account})
		case st.Text != "":
			f.text(turn, f.expand(st.Text))
		case st.Think != "":
			it := f.item("reasoning", map[string]any{"summary": []string{}, "content": []string{}})
			f.started(turn, it)
			f.note("item/reasoning/summaryTextDelta", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"], "delta": st.Think, "summaryIndex": 0})
			it["summary"] = []string{st.Think}
			f.completed(turn, it)
		case st.Cmd != "":
			f.command(turn, f.expand(st.Cmd))
		case st.Write != nil:
			f.write(turn, st.Write["path"], f.expand(st.Write["content"]))
		case st.MCP != "":
			f.callMCP(turn, st.MCP, f.expandMap(st.Args))
		case st.Todo != nil:
			plan := []any{}
			for _, t := range st.Todo {
				status := "pending"
				switch t["status"] {
				case "completed":
					status = "completed"
				case "in_progress":
					status = "inProgress"
				}
				plan = append(plan, map[string]any{"step": t["content"], "status": status})
			}
			f.note("turn/plan/updated", map[string]any{"threadId": f.thread, "turnId": turn, "explanation": nil, "plan": plan})
		case st.Usage > 0:
			f.rateLimits(st.Usage*100, false)
		case st.Limit:
			f.rateLimits(100, true)
			f.end(turn, "failed", map[string]any{"message": "You've hit your usage limit.", "codexErrorInfo": "usageLimitExceeded"})
			return
		case st.Fail != "":
			fmt.Fprintln(os.Stderr, st.Fail)
			os.Exit(1)
		case st.Exit:
			f.end(turn, "completed", nil)
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}
	}
	f.end(turn, "completed", nil)
}

func (f *fake) rateLimits(used float64, reached bool) {
	rl := map[string]any{
		"limitId": "codex", "primary": map[string]any{"usedPercent": used, "windowDurationMins": 300, "resetsAt": time.Now().Add(time.Hour).Unix()},
		"secondary": nil, "credits": nil, "planType": "plus", "rateLimitReachedType": nil,
	}
	if reached {
		rl["rateLimitReachedType"] = "primary"
	}
	f.note("account/rateLimits/updated", map[string]any{"rateLimits": rl})
}

func (f *fake) end(turn, status string, err map[string]any) {
	f.note("thread/tokenUsage/updated", map[string]any{"threadId": f.thread, "turnId": turn, "tokenUsage": map[string]any{
		"last":  map[string]any{"totalTokens": 30, "inputTokens": 10, "cachedInputTokens": 0, "cacheWriteInputTokens": 0, "outputTokens": 20, "reasoningOutputTokens": 0},
		"total": map[string]any{"totalTokens": 30, "inputTokens": 10, "cachedInputTokens": 0, "cacheWriteInputTokens": 0, "outputTokens": 20, "reasoningOutputTokens": 0},
	}})
	f.mu.Lock()
	f.running = false
	f.mu.Unlock()
	t := map[string]any{"id": turn, "status": status, "items": []any{}, "error": nil}
	if err != nil {
		t["error"] = err
		f.note("error", map[string]any{"error": err, "willRetry": false, "threadId": f.thread, "turnId": turn})
	}
	f.note("turn/completed", map[string]any{"threadId": f.thread, "turn": t})
}

func (f *fake) text(turn, t string) {
	it := f.item("agentMessage", map[string]any{"text": ""})
	f.started(turn, it)
	words := strings.SplitAfter(t, " ")
	for i := 0; i < len(words); i += 3 {
		f.note("item/agentMessage/delta", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"], "delta": strings.Join(words[i:min(i+3, len(words))], "")})
	}
	it["text"] = t
	f.completed(turn, it)
}

func decision(raw json.RawMessage) string {
	var r struct {
		Decision string `json:"decision"`
	}
	_ = json.Unmarshal(raw, &r)
	return r.Decision
}

func (f *fake) command(turn, command string) {
	it := f.item("commandExecution", map[string]any{
		"command": command, "cwd": f.cwd, "status": "inProgress", "commandActions": []any{},
		"aggregatedOutput": nil, "exitCode": nil, "source": "agent", "processId": nil, "durationMs": nil,
	})
	f.started(turn, it)
	d := decision(f.ask("item/commandExecution/requestApproval", map[string]any{
		"threadId": f.thread, "turnId": turn, "itemId": it["id"],
		"startedAtMs": time.Now().UnixMilli(), "environmentId": nil, "command": command, "cwd": f.cwd, "reason": "run " + command,
	}))
	f.record("cx_approval", map[string]any{"command": command, "decision": d})
	if d != "accept" && d != "acceptForSession" {
		it["status"] = "declined"
		f.completed(turn, it)
		return
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = f.cwd
	out, err := cmd.CombinedOutput()
	code := 0
	ee := &exec.ExitError{}
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		code = 127
	}
	f.record("exec", map[string]any{"command": command, "ok": err == nil})
	it["aggregatedOutput"], it["exitCode"] = string(out), code
	it["status"] = "completed"
	if code != 0 {
		it["status"] = "failed"
	}
	f.completed(turn, it)
}

func (f *fake) write(turn, path, content string) {
	full := path
	if !filepath.IsAbs(full) {
		full = filepath.Join(f.cwd, path)
	}
	var added strings.Builder
	for l := range strings.SplitSeq(strings.TrimSuffix(content, "\n"), "\n") {
		added.WriteString("+" + l + "\n")
	}
	diff := added.String()
	it := f.item("fileChange", map[string]any{"changes": []any{map[string]any{"path": full, "kind": map[string]any{"type": "add"}, "diff": diff}}, "status": "inProgress"})
	f.started(turn, it)
	d := decision(f.ask("item/fileChange/requestApproval", map[string]any{"threadId": f.thread, "turnId": turn, "itemId": it["id"], "startedAtMs": time.Now().UnixMilli(), "reason": nil}))
	f.record("cx_approval", map[string]any{"write": path, "decision": d})
	if d != "accept" && d != "acceptForSession" {
		it["status"] = "declined"
		f.completed(turn, it)
		return
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		it["status"] = "failed"
	} else {
		it["status"] = "completed"
	}
	f.completed(turn, it)
}
