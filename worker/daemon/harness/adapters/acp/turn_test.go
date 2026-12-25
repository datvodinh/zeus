package acp

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

func TestASessionWithBuiltinToolsKeepsThemOn(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t)
	s.AllowedTools = []string{"Read", "mcp__agent__react"}
	turns(t, start(t, a, s, "hi"), 1)
	if _, noTools := r.setup(); noTools {
		t.Error("Setup switched the agent's tools off although some are allowed")
	}
}

func TestAPermissionRequestWithNoOptionToPickIsCancelled(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	if got := said(t, turns(t, start(t, a, s, "permission-none"), 1)); got != `{"outcome":{"outcome":"cancelled"}}` {
		t.Errorf("the agent got %s", got)
	}
}

func TestRequestsForFilesAndTerminalsAreRefused(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	if got := said(t, turns(t, start(t, a, s, "fsread"), 1)); got != "refused: fs/read_text_file is not supported here" {
		t.Errorf("the agent got %q", got)
	}
}

func TestHowATurnEndsDecidesItsReason(t *testing.T) {
	t.Parallel()
	for prompt, want := range map[string]string{"hi": "completed", "fail": "error", "refusal": "error", "limit": "limited"} {
		a, s, _ := newFake(t)
		items := turns(t, start(t, a, s, prompt), 1)
		if got := reasons(items); got != want {
			t.Errorf("prompt %q ended %q, want %q", prompt, got, want)
		}
		for _, it := range items {
			if it.Usage != nil && want != "limited" {
				t.Errorf("prompt %q reported usage %v", prompt, it.Usage)
			}
		}
	}
}

func TestInterruptWithNoTurnRunningSendsNothing(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t)
	p := start(t, a, s, "hi")
	turns(t, p, 1)
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatalf("Interrupt: %v", err)
	}
	if err := p.Send(context.Background(), "next"); err != nil {
		t.Fatal(err)
	}
	turns(t, p, 1)
	if n := len(r.sent(t, "session/cancel")); n != 0 {
		t.Errorf("session/cancel was sent %d times with no turn running", n)
	}
}

func TestAnInterruptRightBehindAMessageStopsItsTurn(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	p := start(t, a, s)
	for range 20 {
		if err := p.Send(context.Background(), "hang"); err != nil {
			t.Fatal(err)
		}
		if err := p.Interrupt(context.Background()); err != nil {
			t.Fatal(err)
		}
		if got := reasons(turns(t, p, 1)); got != "interrupted" {
			t.Fatalf("the turn ended %q", got)
		}
	}
}

func TestMessagesSentDuringATurnRunAsTheNextTurnsInOrder(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t)
	s.SystemPrompt = "Be brief."
	p := start(t, a, s, "hang", "second", "third")
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatal(err)
	}
	items := turns(t, p, 3)
	if got := reasons(items); got != "interrupted,completed,completed" {
		t.Errorf("turns ended %q", got)
	}
	if got := said(t, items); got != "echo: second|echo: third" {
		t.Errorf("said %q", got)
	}
	if got := r.promptText(t, 1); got != "second" {
		t.Errorf("the second prompt = %q: instructions lead only the first", got)
	}
	var turnsSeen []string
	for _, ev := range eventsOf(items) {
		if ev.GetTurnEnd() != nil {
			turnsSeen = append(turnsSeen, ev.GetId()+"@"+ev.GetTurn())
		}
	}
	if strings.Join(turnsSeen, ",") != "turn:1@1,turn:2@2,turn:3@3" {
		t.Errorf("turn ends = %v", turnsSeen)
	}
}

func TestTheInstructionsLeadTheFirstMessageOfANewSession(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ resume, first string }{
		"a new session":           {"", "Instructions for this session:\nBe brief.\n\none"},
		"a session that has them": {"s0", "one"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, s, r := newFake(t)
			s.SystemPrompt, s.Resume = "Be brief.", c.resume
			turns(t, start(t, a, s, "one", "two"), 2)
			if first, second := r.promptText(t, 0), r.promptText(t, 1); first != c.first || second != "two" {
				t.Errorf("the agent was sent %q and %q, want %q first", first, second, c.first)
			}
		})
	}
}

func TestAnAgentThatDiesMidTurnEndsTheSessionWithItsLastWords(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	p := start(t, a, s, "crash")
	items := turns(t, p, 1)
	if got := reasons(items); got != "" {
		t.Errorf("a turn end %q was made up for a dead agent", got)
	}
	err := p.Wait()
	if err == nil || err.Error() != "warming up\npanic: out of memory" {
		t.Errorf("Wait = %v, want the agent's stderr", err)
	}
	if _, open := <-p.Items(); open {
		t.Error("Items is still open after the agent died")
	}
}

func TestKillEndsTheSession(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	p := start(t, a, s, "hang")
	p.Kill()
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("Wait returned no error for a killed agent")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Wait did not return after Kill")
	}
	if got := reasons(turns(t, p, 1)); got != "" {
		t.Errorf("a killed turn ended %q", got)
	}
}

func TestOutputTheAdapterCannotReadIsSkippedAndTheTurnGoesOn(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	items := turns(t, start(t, a, s, "garbage"), 1)
	if got := reasons(items); got != "completed" {
		t.Fatalf("the turn ended %q", got)
	}
	got := said(t, items)
	if !strings.HasSuffix(got, "still here") || len(got) != 2<<20+len("still here") {
		t.Errorf("said %d bytes ending %q: want the 2 MiB chunk then the last message", len(got), got[max(0, len(got)-20):])
	}
	for _, ev := range eventsOf(items) {
		if ev.GetToolCall() != nil || ev.GetPlan() != nil {
			t.Errorf("a malformed update became %v", ev)
		}
	}
}

var _ harness.Adapter = Adapter{}
