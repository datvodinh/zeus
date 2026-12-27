package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"example.com/app/e2e/fakes/about"
)

func (f *fake) emit(v any) {
	f.outMu.Lock()
	defer f.outMu.Unlock()
	b, _ := json.Marshal(v)
	_, _ = f.out.Write(append(b, '\n'))
	_ = f.out.Flush()
}

func (f *fake) runTurn(prompt string) {
	select {
	case <-f.interrupt:
	default:
	}
	f.turn++
	_ = f.follow() // a file that is being written: what it said before
	f.record("turn", map[string]any{"prompt": prompt, "model": f.model})
	f.env = map[string]any{}
	lines := strings.Split(prompt, "\n")
	for _, line := range slices.Backward(lines) {
		if l := strings.TrimSpace(line); strings.HasPrefix(l, "{") && json.Unmarshal([]byte(l), &f.env) == nil {
			break
		}
	}
	f.emit(map[string]any{"type": "system", "subtype": "init", "cwd": f.cwd, "session_id": f.session, "model": f.model, "tools": []string{"Bash", "Read", "Write", "Edit"}, "permissionMode": "bypassPermissions"})
	event := about.Event(prompt)
	var rule *Rule
	for i := range f.scen.Rules {
		r := &f.scen.Rules[i]
		if (r.Once && f.used[i]) || (r.Model != "" && r.Model != f.model) {
			continue
		}
		ok := true
		for _, m := range r.Match {
			if !strings.Contains(event, m) {
				ok = false
				break
			}
		}
		if ok {
			f.used[i] = true
			rule = r
			f.capture(r, prompt)
			break
		}
	}
	start := time.Now()
	if rule == nil {
		f.text("I have nothing scripted for this.")
		f.result(start, false, "")
		return
	}
	for _, s := range rule.Steps {
		switch {
		case s.SleepMs > 0:
			select {
			case <-time.After(time.Duration(s.SleepMs) * time.Millisecond):
			case <-f.interrupt:
				f.record("interrupted", map[string]any{})
				f.aborted(start)
				return
			}
		case s.Text != "":
			f.stream("text", f.expand(s.Text), s.ChunkMs)
		case s.Think != "":
			f.stream("thinking", s.Think, s.ChunkMs)
		case s.Tool != "":
			f.tool(s.Tool, f.expandMap(s.Input))
		case s.MCP != "":
			f.callMCP(s.MCP, f.expandMap(s.Args))
		case s.Todo != nil:
			todos := []any{}
			for _, t := range s.Todo {
				todos = append(todos, map[string]any{"content": t["content"], "status": t["status"], "activeForm": t["content"]})
			}
			id := f.toolUse("TodoWrite", map[string]any{"todos": todos})
			f.toolResult(id, "Todos have been modified successfully.", false)
		case s.Usage > 0:
			f.rateLimit("allowed", s.Usage)
		case s.Limit:
			f.rateLimit("rejected", 1)
			f.result(start, true, "Claude usage limit reached. Your limit will reset at 5pm.")
			return
		case s.Reads:
			f.reads()
		case s.Empty:
			f.ends(start, false, "", 0)
			return
		case s.Error != "":
			f.result(start, true, s.Error)
			return
		case s.Fail != "":
			fmt.Fprintln(os.Stderr, s.Fail)
			_ = f.out.Flush()
			os.Exit(1)
		case s.Exit:
			f.result(start, false, "")
			_ = f.out.Flush()
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}
	}
	f.result(start, false, "")
}

func (f *fake) rateLimit(status string, util float64) {
	// FAKE_RESET_S: the limit resets this many seconds from now (an hour when unset).
	in := time.Hour
	if n, err := strconv.Atoi(os.Getenv("FAKE_RESET_S")); err == nil && n > 0 {
		in = time.Duration(n) * time.Second
	}
	reset := time.Now().Add(in).Unix()
	f.emit(map[string]any{"type": "rate_limit_event", "rate_limit_info": map[string]any{
		"status": status, "resetsAt": reset, "rateLimitType": "five_hour",
		"unifiedWindows": map[string]any{"five_hour": map[string]any{"utilization": util, "resetsAt": reset, "status": status}},
	}, "session_id": f.session})
}

func (f *fake) msgID() string {
	f.msgN++
	return fmt.Sprintf("msg_%s_%d", f.session[:8], f.msgN)
}

func (f *fake) stream(kind string, text string, chunkMs int) {
	id := f.msgID()
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "message_start", "message": map[string]any{"id": id}}})
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": kind}}})
	words := strings.SplitAfter(text, " ")
	for i := 0; i < len(words); i += 3 {
		chunk := strings.Join(words[i:min(i+3, len(words))], "")
		delta := map[string]any{"type": "text_delta", "text": chunk}
		if kind == "thinking" {
			delta = map[string]any{"type": "thinking_delta", "thinking": chunk}
		}
		f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_delta", "index": 0, "delta": delta}})
		if chunkMs > 0 {
			time.Sleep(time.Duration(chunkMs) * time.Millisecond)
		}
	}
	block := map[string]any{"type": kind, "text": text}
	if kind == "thinking" {
		block = map[string]any{"type": kind, "thinking": text}
	}
	f.emit(map[string]any{"type": "assistant", "message": map[string]any{"id": id, "content": []any{block}}, "session_id": f.session})
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_stop", "index": 0}})
	f.emit(map[string]any{"type": "stream_event", "event": map[string]any{"type": "message_stop"}})
}

func (f *fake) text(t string) { f.stream("text", t, 0) }

func (f *fake) toolUse(name string, input map[string]any) string {
	f.toolN++
	id := fmt.Sprintf("toolu_%s_%d", f.session[:8], f.toolN)
	f.emit(map[string]any{"type": "assistant", "message": map[string]any{"id": f.msgID(), "content": []any{map[string]any{"type": "tool_use", "id": id, "name": name, "input": input}}}, "session_id": f.session})
	return id
}

func (f *fake) toolResult(id, content string, isErr bool) {
	f.emit(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "tool_result", "tool_use_id": id, "content": content, "is_error": isErr}}}, "session_id": f.session})
}

// allowed runs the PreToolUse hook like Claude Code does, and takes the input it changed. Only exit code 2 and a no
// block the step: one whose hook failed in another way, or said nothing, is run.
func (f *fake) allowed(name string, input map[string]any, id string) (bool, string) {
	if f.hook == "" {
		return true, ""
	}
	in, _ := json.Marshal(map[string]any{"session_id": f.session, "cwd": f.cwd, "hook_event_name": "PreToolUse", "tool_name": name, "tool_input": input, "tool_use_id": id, "permission_mode": "bypassPermissions"})
	f.record("asks", map[string]any{"tool": name})
	cmd := exec.Command("sh", "-c", f.hook)
	cmd.Stdin = strings.NewReader(string(in))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return cmd.ProcessState.ExitCode() != 2, "hook failed: " + err.Error()
	}
	var res struct {
		H struct {
			Decision string         `json:"permissionDecision"`
			Reason   string         `json:"permissionDecisionReason"`
			Input    map[string]any `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	_ = json.Unmarshal(out, &res)
	if res.H.Decision == "allow" && res.H.Input != nil {
		clear(input)
		maps.Copy(input, res.H.Input)
	}
	f.record("hook", map[string]any{"tool": name, "decision": res.H.Decision, "reason": res.H.Reason})
	return res.H.Decision != "deny", res.H.Reason
}

func (f *fake) tool(name string, input map[string]any) {
	id := f.toolUse(name, input)
	if ok, reason := f.allowed(name, input, id); !ok {
		f.toolResult(id, fmt.Sprintf("PreToolUse:%s hook error: %s", name, reason), true)
		return
	}
	s := func(k string) string { v, _ := input[k].(string); return v }
	switch name {
	case "Bash":
		cmd := exec.Command("bash", "-c", s("command"))
		cmd.Dir = f.cwd
		out, err := cmd.CombinedOutput()
		f.record("exec", map[string]any{"command": s("command"), "ok": err == nil})
		f.toolResult(id, string(out), err != nil)
	case "Write":
		p := s("file_path")
		if !filepath.IsAbs(p) {
			p = filepath.Join(f.cwd, p)
		}
		err := os.WriteFile(p, []byte(s("content")), 0o644)
		if err != nil {
			f.toolResult(id, err.Error(), true)
			return
		}
		f.toolResult(id, "File created successfully at: "+p, false)
	case "Read":
		p := s("file_path")
		if !filepath.IsAbs(p) {
			p = filepath.Join(f.cwd, p)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			f.toolResult(id, err.Error(), true)
			return
		}
		f.toolResult(id, string(b), false)
	default:
		f.toolResult(id, "ok", false)
	}
}

// aborted ends an interrupted turn the way the real CLI does: as an error, with why the loop ended.
func (f *fake) aborted(start time.Time) {
	f.emit(map[string]any{
		"type": "result", "subtype": "error_during_execution", "is_error": true, "terminal_reason": "aborted_tools", "stop_reason": "tool_use",
		"duration_ms": time.Since(start).Milliseconds(), "total_cost_usd": f.cost(), "session_id": f.session,
		"errors": []string{"[ede_diagnostic] result_type=user last_content_type=n/a stop_reason=tool_use"},
		"usage":  map[string]any{"input_tokens": 10, "output_tokens": 20},
	})
}

// cost is a cent for each turn of this program so far: the real CLI says no turn's own cost either.
func (f *fake) cost() float64 { return float64(f.turn) / 100 }

func (f *fake) result(start time.Time, isErr bool, msg string) { f.ends(start, isErr, msg, 20) }

func (f *fake) ends(start time.Time, isErr bool, msg string, tokens int) {
	r := map[string]any{
		"type": "result", "subtype": "success", "is_error": isErr, "duration_ms": time.Since(start).Milliseconds(), "total_cost_usd": f.cost(),
		"session_id": f.session, "terminal_reason": "completed", "result": msg, "usage": map[string]any{"input_tokens": 10, "output_tokens": tokens},
	}
	if isErr {
		r["subtype"] = "error_during_execution"
	}
	f.emit(r)
}
