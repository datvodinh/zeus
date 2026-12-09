package codex

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

func TestApprovalRequestsAreDecidedByAskAndAnsweredToTheServer(t *testing.T) {
	t.Parallel()
	allow := func(context.Context, *pb.Approval) (bool, string) { return true, "" }
	deny := func(context.Context, *pb.Approval) (bool, string) { return false, "not now" }
	cases := []struct {
		name, prompt string
		ask          func(context.Context, *pb.Approval) (bool, string)
		noAsk        bool
		tools        []string
		said         string
		want         *pb.Approval
	}{
		{name: "command allowed", prompt: "run a command", ask: allow, said: "decision: accept", want: &pb.Approval{Action: "shell", Detail: "rm -rf build", Cwd: "/work", Why: "to clean up"}},
		{name: "command denied", prompt: "run a command", ask: deny, said: "decision: decline", want: &pb.Approval{Action: "shell", Detail: "rm -rf build", Cwd: "/work", Why: "to clean up"}},
		{name: "nobody to ask allows", prompt: "run a command", noAsk: true, said: "decision: accept"},
		{name: "the command comes from the started item", prompt: "run the started command", ask: allow, said: "decision: accept", want: &pb.Approval{Action: "shell", Detail: "make dist"}},
		{name: "file change", prompt: "change files", ask: deny, said: "decision: decline", want: &pb.Approval{Action: "file_write", Detail: "a.go, b.go", Why: "the fix"}},
		{name: "a session without its own tools declines unasked", prompt: "run a command", ask: allow, tools: []string{"mcp__agent__react"}, said: "decision: decline"},
		{name: "any other request is refused", prompt: "ask something else", ask: allow, said: "refused: item/tool/requestUserInput is not supported here"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			spec, _ := fakeSpec(t, "signed-in")
			spec.Prompt, spec.AllowedTools = c.prompt, c.tools
			var mu sync.Mutex
			var asked []*pb.Approval
			if !c.noAsk {
				spec.Ask = func(ctx context.Context, a *pb.Approval) (bool, string) {
					mu.Lock()
					asked = append(asked, a)
					mu.Unlock()
					return c.ask(ctx, a)
				}
			}
			p, err := Adapter{}.Start(context.Background(), spec)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Kill()
			if text, reason := turnText(t, p); text != c.said || reason != "completed" {
				t.Fatalf("the server heard %q (turn %s), want %q", text, reason, c.said)
			}
			mu.Lock()
			defer mu.Unlock()
			if c.want == nil {
				if len(asked) != 0 {
					t.Fatalf("asked %v", asked)
				}
				return
			}
			if len(asked) != 1 {
				t.Fatalf("asked %d times", len(asked))
			}
			a := asked[0]
			if a.GetAction() != c.want.GetAction() || a.GetDetail() != c.want.GetDetail() || a.GetCwd() != c.want.GetCwd() || a.GetWhy() != c.want.GetWhy() {
				t.Errorf("asked %v, want %v", a, c.want)
			}
		})
	}
}

// held starts a session whose first turn stays open until it is interrupted.
func held(t *testing.T) (harness.Process, string) {
	t.Helper()
	spec, dir := fakeSpec(t, "signed-in")
	spec.Prompt = "hold"
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Kill)
	next(t, p)
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "running" {
		t.Fatalf("want running, got %v", ev)
	}
	return p, dir
}

func turnStarts(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for _, m := range calls(t, dir) {
		if m.Method != "turn/start" {
			continue
		}
		var p struct {
			Input []struct {
				Text string `json:"text"`
			} `json:"input"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || len(p.Input) != 1 {
			t.Fatalf("turn/start params %s: %v", m.Params, err)
		}
		out = append(out, p.Input[0].Text)
	}
	return out
}

func TestAMessageSentDuringATurnWaitsAndStartsTheNextTurn(t *testing.T) {
	t.Parallel()
	p, dir := held(t)
	if err := p.Send(context.Background(), "second"); err != nil {
		t.Fatal(err)
	}
	if got := turnStarts(t, dir); len(got) != 1 {
		t.Fatalf("turns started while one runs: %q", got)
	}
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatal(err)
	}
	if text, reason := turnText(t, p); text != "" || reason != "interrupted" {
		t.Fatalf("turn 1 = %q, %q", text, reason)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "idle" {
		t.Fatalf("want idle, got %v", ev)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "running" || ev.GetTurn() != "2" {
		t.Fatalf("want running in turn 2, got %v", ev)
	}
	if text, reason := turnText(t, p); text != "echo: second" || reason != "completed" {
		t.Fatalf("turn 2 = %q, %q", text, reason)
	}
	stop, ok := call(t, dir, "turn/interrupt")
	if !ok || string(stop.Params) != `{"threadId":"thread-new","turnId":"turn-1"}` {
		t.Errorf("turn/interrupt params = %s", stop.Params)
	}
}

func TestInterruptWithNoTurnRunningSendsNothing(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "signed-in")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	turnText(t, p)
	next(t, p)
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := p.Send(context.Background(), "after"); err != nil {
		t.Fatal(err)
	}
	if text, _ := turnText(t, p); text != "echo: after" {
		t.Fatalf("turn 2 = %q", text)
	}
	if _, ok := call(t, dir, "turn/interrupt"); ok {
		t.Error("an idle session was interrupted on the server")
	}
}

func TestSetModelAppliesFromTheNextTurn(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "signed-in")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	turnText(t, p)
	next(t, p)
	if err := p.SetModel(context.Background(), "gpt-other"); err != nil {
		t.Fatal(err)
	}
	if err := p.Send(context.Background(), "again"); err != nil {
		t.Fatal(err)
	}
	turnText(t, p)
	var models []string
	for _, m := range calls(t, dir) {
		if m.Method == "turn/start" {
			var tp struct {
				Model string `json:"model"`
			}
			_ = json.Unmarshal(m.Params, &tp)
			models = append(models, tp.Model)
		}
	}
	if len(models) != 2 || models[0] != "" || models[1] != "gpt-other" {
		t.Fatalf("turn models = %q", models)
	}
}

func TestATurnTheServerRefusesIsAnErrorAndTheNextMessageStillStartsOne(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "signed-in")
	p, err := Adapter{}.Start(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Kill()
	turnText(t, p)
	next(t, p)
	if err := p.Send(context.Background(), "refuse this turn"); err == nil || err.Error() != "turn/start: the turn could not start" {
		t.Fatalf("err = %v", err)
	}
	if err := p.Send(context.Background(), "after"); err != nil {
		t.Fatal(err)
	}
	next(t, p)
	if text, _ := turnText(t, p); text != "echo: after" {
		t.Fatalf("the next turn = %q", text)
	}
}

func TestAStartThatRefusesItsFirstTurnFails(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "signed-in")
	spec.Prompt = "refuse this turn"
	if _, err := (Adapter{}).Start(context.Background(), spec); err == nil || !strings.Contains(err.Error(), "the turn could not start") {
		t.Fatalf("err = %v", err)
	}
}

func TestAWaitingMessageTheServerRefusesEndsItsTurnAsAnError(t *testing.T) {
	t.Parallel()
	p, _ := held(t)
	if err := p.Send(context.Background(), "refuse this turn"); err != nil {
		t.Fatal(err)
	}
	if err := p.Interrupt(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, reason := turnText(t, p); reason != "interrupted" {
		t.Fatalf("turn 1 ended as %q", reason)
	}
	next(t, p)
	if _, reason := turnText(t, p); reason != "error" {
		t.Fatalf("the refused turn ended as %q", reason)
	}
	if ev := next(t, p).Event; ev.GetSessionState().GetState() != "idle" {
		t.Fatalf("want idle, got %v", ev)
	}
}
