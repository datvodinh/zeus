package codex

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestRateLimitsBecomeAUsageSampleOfTheFullestWindow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, params   string
		window, status string
		util           float64
		resets         int64
	}{
		{"secondary fuller", `{"rateLimits":{"primary":{"usedPercent":50,"resetsAt":100},"secondary":{"usedPercent":80,"resetsAt":200}}}`, "secondary", "allowed", 0.8, 200_000},
		{"primary fuller", `{"rateLimits":{"primary":{"usedPercent":90,"resetsAt":100},"secondary":{"usedPercent":10,"resetsAt":200}}}`, "primary", "allowed", 0.9, 100_000},
		{"only primary, no reset time", `{"rateLimits":{"primary":{"usedPercent":25}}}`, "primary", "allowed", 0.25, 0},
		{"a full window is limited", `{"rateLimits":{"primary":{"usedPercent":100,"resetsAt":7},"secondary":{"usedPercent":20}}}`, "primary", "limited", 1, 7000},
		{"a full window that is not the fullest still limits", `{"rateLimits":{"primary":{"usedPercent":100},"secondary":{"usedPercent":150}}}`, "secondary", "limited", 1.5, 0},
		{"reached type limits", `{"rateLimits":{"primary":{"usedPercent":10},"rateLimitReachedType":"primary"}}`, "primary", "limited", 0.1, 0},
		{"null reached type does not", `{"rateLimits":{"primary":{"usedPercent":10},"rateLimitReachedType":null}}`, "primary", "allowed", 0.1, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := feed(t, noted{"account/rateLimits/updated", c.params})
			if len(s.items) != 1 || s.items[0].Usage == nil {
				t.Fatalf("got %v", s.items)
			}
			u := s.items[0].Usage
			if u.GetProvider() != "openai" || u.GetWindow() != c.window || u.GetStatus() != c.status || u.GetUtilization() != c.util || u.GetResetsMs() != c.resets {
				t.Errorf("usage = %v", u)
			}
		})
	}
}

func TestRateLimitsWithoutAWindowGiveNoSample(t *testing.T) {
	t.Parallel()
	for _, params := range []string{``, `{}`, `{"rateLimits":{}}`, `{"rateLimits":{"primary":null,"secondary":null}}`, `{"rateLimits":"x"}`, `{"rateLimits":{"primary":`, `[]`} {
		if s := feed(t, noted{"account/rateLimits/updated", params}); len(s.items) != 0 {
			t.Errorf("%s gave %v", params, s.items)
		}
	}
}

func TestMalformedAndTruncatedNotificationsDoNotPanicOrInventItems(t *testing.T) {
	t.Parallel()
	whole := `{"item":{"type":"commandExecution","id":"c1","command":"ls","changes":[{"path":"a"}],"result":{"content":[{"type":"text","text":"x"}]}}}`
	bad := []string{"", "not json", "[]", `"text"`, "42", `{"item":`, `{"item":"x"}`, `{"item":{"type":7}}`, `{"item":{"changes":"x"}}`, "\x00\xff"}
	for i := 1; i < len(whole); i += 5 {
		bad = append(bad, whole[:i])
	}
	for _, method := range []string{"item/started", "item/completed"} {
		var notes []noted
		for _, b := range bad {
			notes = append(notes, noted{method, b})
		}
		if s := feed(t, notes...); len(s.items) != 0 {
			t.Errorf("%s: got %d items, first %v", method, len(s.items), s.items[0])
		}
	}
	// These carry no item of their own: bad params must not stop the mapper, whatever state event they still send.
	for _, method := range []string{
		"turn/started", "turn/completed", "turn/plan/updated", "thread/tokenUsage/updated", "error",
		"item/agentMessage/delta", "item/reasoning/textDelta", "item/reasoning/summaryTextDelta", "account/rateLimits/updated",
	} {
		var notes []noted
		for _, b := range bad {
			notes = append(notes, noted{method, b})
		}
		for _, ev := range feed(t, notes...).events() {
			if ev.GetToolCall() != nil || ev.GetAgentMessage().GetText() != "" || ev.GetThought().GetText() != "" {
				t.Errorf("%s: bad params made %v", method, ev)
			}
		}
	}
}

func TestUnknownNotificationsAndItemTypesAreIgnored(t *testing.T) {
	t.Parallel()
	s := feed(
		t,
		noted{"thread/somethingNew", `{"a":1}`},
		noted{"", `{}`},
		noted{"error", `{"error":{"message":"retrying"},"willRetry":true}`},
		itemNote(t, false, map[string]any{"type": "userMessage", "id": "u"}),
		itemNote(t, true, map[string]any{"type": "somethingNew", "id": "n"}),
	)
	if len(s.items) != 0 {
		t.Fatalf("got %v", s.items)
	}
}

func TestOversizedOutputAndDiffsAreCutBeforeTheyAreSent(t *testing.T) {
	t.Parallel()
	big := strings.Repeat("x", 3<<20)
	got := feed(
		t,
		itemNote(t, true, map[string]any{"type": "commandExecution", "id": "c", "command": big, "aggregatedOutput": big}),
		itemNote(t, true, map[string]any{"type": "fileChange", "id": "f", "changes": []any{map[string]any{"path": "a", "diff": big}}}),
		itemNote(t, false, map[string]any{"type": "mcpToolCall", "id": "m1", "server": "s", "tool": "t", "arguments": map[string]any{"blob": big}}),
		itemNote(t, true, map[string]any{"type": "mcpToolCall", "id": "m2", "server": "s", "tool": "t", "result": map[string]any{"content": []any{map[string]any{"type": "text", "text": big}}}}),
		itemNote(t, true, map[string]any{"type": "webSearch", "id": "w", "query": big}),
	).events()
	if len(got) != 5 {
		t.Fatalf("got %d events", len(got))
	}
	cmd, file, mcpIn, mcpOut, web := got[0].GetToolCall(), got[1].GetToolCall(), got[2].GetToolCall(), got[3].GetToolCall(), got[4].GetToolCall()
	limits := []struct {
		what string
		n    int
		max  int
	}{
		{"command title", len(cmd.GetTool().GetTitle()), 90},
		{"command output", len(cmd.GetOutput()), 16100},
		{"terminal text", len(cmd.GetContent()[0].GetText()), 16100},
		{"diff", len(file.GetContent()[0].GetDiff()), 16100},
		{"mcp input", len(mcpIn.GetTool().GetInputJson()), 8100},
		{"mcp output", len(mcpOut.GetOutput()), 16100},
		{"search title", len(web.GetTool().GetTitle()), 100},
	}
	for _, l := range limits {
		if l.n > l.max || l.n == 0 {
			t.Errorf("%s is %d bytes, want 1..%d", l.what, l.n, l.max)
		}
	}
}

func TestCommandAndPathsOfAStartedItemAreKeptForItsApproval(t *testing.T) {
	t.Parallel()
	s := &sink{}
	m := newMapper(s.add)
	defer m.end()
	for _, n := range []noted{
		itemNote(t, false, map[string]any{"type": "commandExecution", "id": "c1", "command": "rm -rf build"}),
		itemNote(t, false, map[string]any{"type": "fileChange", "id": "f1", "changes": []any{map[string]any{"path": "a.go"}, map[string]any{"path": "b.go"}}}),
	} {
		m.note(n.method, json.RawMessage(n.params))
	}
	if got := m.command("c1"); got != "rm -rf build" {
		t.Errorf("command = %q", got)
	}
	if got := m.paths("f1"); !slices.Equal(got, []string{"a.go", "b.go"}) {
		t.Errorf("paths = %v", got)
	}
	if m.command("unknown") != "" || m.paths("unknown") != nil {
		t.Error("an unknown item has a command or paths")
	}
}

func TestStatusOfAnItem(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s    string
		done bool
		want string
	}{
		{"completed", false, "completed"},
		{"completed", true, "completed"},
		{"failed", false, "failed"},
		{"declined", true, "failed"},
		{"inProgress", false, "in_progress"},
		{"", false, "in_progress"},
		{"", true, "completed"},
		{"somethingNew", true, "completed"},
	}
	for _, c := range cases {
		if got := status(c.s, c.done); got != c.want {
			t.Errorf("status(%q, %v) = %q, want %q", c.s, c.done, got, c.want)
		}
	}
}

func TestTruncateKeepsShortTextAndMarksACut(t *testing.T) {
	t.Parallel()
	if truncate("abc", 3) != "abc" || truncate("abcd", 3) != "abc…" || truncate("", 0) != "" {
		t.Fatal("truncate cut at the wrong place")
	}
}

func TestTurnErrorIsALimitOnlyForTheLimitKinds(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		`"usageLimitExceeded"`:           true,
		`{"rateLimitExceeded":{"a":1}}`:  true,
		`"sessionBudgetExceeded"`:        true,
		`"contextWindowExceeded"`:        false,
		`{"httpConnectionFailed":{}}`:    false,
		`null`:                           false,
		``:                               false,
		`"unauthorized"`:                 false,
		`{"other":"usageLimitExceeded"}`: true,
	}
	for info, want := range cases {
		if got := (turnError{Info: json.RawMessage(info)}).limited(); got != want {
			t.Errorf("limited(%s) = %v, want %v", info, got, want)
		}
	}
}
