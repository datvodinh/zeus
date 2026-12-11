package acp

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// asked records the approvals a session raised and answers them.
type asked struct {
	mu    sync.Mutex
	got   []*pb.Approval
	allow bool
}

func (a *asked) ask(_ context.Context, ap *pb.Approval) (bool, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.got = append(a.got, ap)
	return a.allow, "because"
}

func (a *asked) all() []*pb.Approval {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]*pb.Approval{}, a.got...)
}

func TestAPermissionRequestIsAnsweredByTheAskRule(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		allow bool
		want  string
	}{
		{"allowed", true, `{"outcome":{"optionId":"yes","outcome":"selected"}}`},
		{"refused", false, `{"outcome":{"optionId":"no","outcome":"selected"}}`},
	} {
		a, s, _ := newFake(t, "fake")
		q := &asked{allow: c.allow}
		s.Prompt, s.Ask = "permission", q.ask
		items := turns(t, start(t, a, s), 1)
		if got := said(t, items); got != c.want {
			t.Errorf("%s: the agent got %s, want %s", c.name, got, c.want)
		}
		got := q.all()
		if len(got) != 1 {
			t.Fatalf("%s: asked %d times", c.name, len(got))
		}
		// The request names only the call's id: the command comes from the tool call update before it.
		if got[0].GetAction() != "shell" || got[0].GetDetail() != "rm -rf build" || got[0].GetWhy() != "clean up" {
			t.Errorf("%s: approval = %v", c.name, got[0])
		}
	}
}

// The agent's own computer tools ask policy when they act (runner.computerAct), so their permission requests are
// allowed here without a second question.
func TestAPermissionForAComputerToolIsAllowedWithoutAsking(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	q := &asked{allow: false}
	s.Prompt, s.Ask = "permission-computer", q.ask
	if got := said(t, turns(t, start(t, a, s), 1)); got != `{"outcome":{"optionId":"yes","outcome":"selected"}}` {
		t.Errorf("the agent got %s", got)
	}
	if n := len(q.all()); n != 0 {
		t.Errorf("the rule was asked %d times", n)
	}
}

func TestAPermissionRequestWithNobodyToAskIsAllowed(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	s.Prompt = "permission"
	if got := said(t, turns(t, start(t, a, s), 1)); got != `{"outcome":{"optionId":"yes","outcome":"selected"}}` {
		t.Errorf("the agent got %s", got)
	}
}

func TestASessionWithoutToolsRejectsEveryPermissionRequestUnasked(t *testing.T) {
	t.Parallel()
	for name, tools := range map[string][]string{"no tools at all": {}, "only our own": {"mcp__coordinator__usage", ""}} {
		a, s, r := newFake(t, "fake")
		q := &asked{allow: true}
		s.Prompt, s.Ask, s.AllowedTools = "permission", q.ask, tools
		if got := said(t, turns(t, start(t, a, s), 1)); got != `{"outcome":{"optionId":"no","outcome":"selected"}}` {
			t.Errorf("%s: the agent got %s", name, got)
		}
		if n := len(q.all()); n != 0 {
			t.Errorf("%s: the rule was asked %d times", name, n)
		}
		if _, _, noTools, _ := r.setup(); !noTools {
			t.Errorf("%s: Setup was not told to switch the agent's tools off", name)
		}
	}
}

func TestASessionWithBuiltinToolsKeepsThemOn(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt, s.AllowedTools = "hi", []string{"Read", "mcp__agent__react"}
	turns(t, start(t, a, s), 1)
	if _, _, noTools, _ := r.setup(); noTools {
		t.Error("Setup switched the agent's tools off although some are allowed")
	}
}

func TestAPermissionRequestWithNoOptionToPickIsCancelled(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	s.Prompt = "permission-none"
	if got := said(t, turns(t, start(t, a, s), 1)); got != `{"outcome":{"outcome":"cancelled"}}` {
		t.Errorf("the agent got %s", got)
	}
}

func TestRequestsForFilesAndTerminalsAreRefused(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	s.Prompt = "fsread"
	if got := said(t, turns(t, start(t, a, s), 1)); got != "refused: fs/read_text_file is not supported here" {
		t.Errorf("the agent got %q", got)
	}
}

func TestHowATurnEndsDecidesItsReason(t *testing.T) {
	t.Parallel()
	for prompt, want := range map[string]string{"hi": "completed", "fail": "error", "refusal": "error", "limit": "limited"} {
		a, s, _ := newFake(t, "fake")
		s.Prompt = prompt
		items := turns(t, start(t, a, s), 1)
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

func TestALimitErrorReportsWhenThePlanResets(t *testing.T) {
	t.Parallel()
	for name, provider := range map[string]string{"gemini-cli": "google", "grok-build": "xai", "opencode": ""} {
		a, s, _ := newFake(t, name)
		s.Prompt = "limit"
		before := time.Now()
		items := turns(t, start(t, a, s), 1)
		var usage *pb.Usage
		for i, it := range items {
			if it.Usage != nil {
				usage = it.Usage
				if next := items[i+1].Event.GetTurnEnd(); next == nil || next.GetReason() != "limited" {
					t.Errorf("%s: the usage sample is not followed by the limited turn end", name)
				}
			}
		}
		if usage == nil {
			t.Fatalf("%s: no usage sample", name)
		}
		if usage.GetProvider() != provider || usage.GetWindow() != "plan" || usage.GetStatus() != "limited" {
			t.Errorf("%s: usage = %v", name, usage)
		}
		// The fake says "retry after 120".
		lo, hi := before.Add(120*time.Second).UnixMilli(), time.Now().Add(120*time.Second).UnixMilli()
		if usage.GetResetsMs() < lo || usage.GetResetsMs() > hi {
			t.Errorf("%s: resets at %d, want between %d and %d", name, usage.GetResetsMs(), lo, hi)
		}
	}
}

func TestInterruptCancelsTheRunningTurnAndKeepsTheSession(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt = "hang"
	p := start(t, a, s)
	r.awaitSent(t, "session/prompt", 1)
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatalf("Interrupt: %v", err)
	}
	if got := reasons(turns(t, p, 1)); got != "interrupted" {
		t.Errorf("the turn ended %q", got)
	}
	if c := r.sent(t, "session/cancel"); len(c) != 1 || string(c[0].Params) != `{"sessionId":"s1"}` || len(c[0].ID) != 0 {
		t.Errorf("session/cancel = %v", c)
	}
	if err := p.Send(context.Background(), "still there?"); err != nil {
		t.Fatal(err)
	}
	if got := said(t, turns(t, p, 1)); got != "echo: still there?" {
		t.Errorf("after the interrupt the session said %q", got)
	}
}

func TestInterruptWithNoTurnRunningSendsNothing(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt = "hi"
	p := start(t, a, s)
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

func TestMessagesSentDuringATurnRunAsTheNextTurnsInOrder(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Prompt, s.SystemPrompt = "hang", "Be brief."
	p := start(t, a, s)
	r.awaitSent(t, "session/prompt", 1)
	for _, text := range []string{"second", "third"} {
		if err := p.Send(context.Background(), text); err != nil {
			t.Fatal(err)
		}
	}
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

func TestAnAgentThatDiesMidTurnEndsTheSessionWithItsLastWords(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake")
	s.Prompt = "crash"
	p := start(t, a, s)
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
	a, s, _ := newFake(t, "fake")
	s.Prompt = "hang"
	p := start(t, a, s)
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
	a, s, _ := newFake(t, "fake")
	s.Prompt = "garbage"
	items := turns(t, start(t, a, s), 1)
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
