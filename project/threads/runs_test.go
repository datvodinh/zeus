package threads

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func steps(states ...string) []*pb.ChecklistStep {
	out := make([]*pb.ChecklistStep, 0, len(states))
	for i, s := range states {
		out = append(out, &pb.ChecklistStep{State: s, Text: s + string(rune('1'+i))})
	}
	return out
}

func TestPlanCountsIsTheCardsStepOfTotal(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		steps     []*pb.ChecklistStep
		now, tot  int32
		step      string
		whyItIsSo string
	}{
		{"no plan", nil, 0, 0, "", "nothing to count"},
		{"nothing started", steps("todo", "todo"), 0, 2, "todo1", "the next step to do"},
		{"a step in progress", steps("done", "now", "todo"), 2, 3, "now2", "the step in progress"},
		{"two in progress", steps("now", "now"), 1, 2, "now1", "the first one in progress"},
		{"between steps", steps("done", "done", "todo"), 2, 3, "todo3", "the steps done, and the next"},
		{"all done", steps("done", "done"), 2, 2, "done2", "the last one done"},
		{"an unknown state counts as to do", steps("done", "later"), 1, 2, "later2", "anything not done or now is to do"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			now, tot, step := planCounts(c.steps)
			if now != c.now || tot != c.tot || step != c.step {
				t.Fatalf("planCounts = %d of %d %q, want %d of %d %q (%s)", now, tot, step, c.now, c.tot, c.step, c.whyItIsSo)
			}
		})
	}
}

func TestFirstLineIsACardsLatestLine(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x", 200)
	cases := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"one line", "reading the code", "reading the code"},
		{"trimmed", "  \n reading \n", "reading"},
		{"first of several", "first\nsecond\nthird", "first"},
		{"exactly 140", strings.Repeat("y", 140), strings.Repeat("y", 140)},
		{"cut to 140 with dots", long, strings.Repeat("x", 137) + "..."},
		{"a long first line is cut", long + "\nsecond", strings.Repeat("x", 137) + "..."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := firstLine(c.in)
			if got != c.want {
				t.Fatalf("firstLine = %q, want %q", got, c.want)
			}
			if len(got) > 140 {
				t.Fatalf("firstLine is %d bytes, over 140", len(got))
			}
		})
	}
}

// A computer speaks only for its own runs: each of these answers with OwnRun's refusal before it reads or writes.
func TestRunCallsFromAComputerThatDoesNotOwnTheRunAreRefused(t *testing.T) {
	t.Parallel()
	refusals := []error{wire.Errf("not_found", "no such run"), wire.Errf("forbidden", "not your run")}
	d := computers.NewMachine("m_1", "mini", &fakeLink{})
	calls := map[string]func(h *Hub) error{
		"RunAccepted": func(h *Hub) error { return h.RunAccepted(context.Background(), d, &pb.RunAccept{Run: "r_1"}) },
		"RunEvents": func(h *Hub) error {
			_, err := h.RunEvents(context.Background(), d, &pb.RunEvents{Run: "r_1", FirstDseq: 1, Events: []*pb.StreamEvent{{}}})
			return err
		},
		"RunFinished": func(h *Hub) error { return h.RunFinished(context.Background(), d, &pb.RunFinish{Run: "r_1"}) },
		"RunLease": func(h *Hub) error {
			_, err := h.RunLease(context.Background(), d, &pb.LeaseGet{Run: "r_1"})
			return err
		},
		"AgentTool": func(h *Hub) error {
			_, err := h.AgentTool(context.Background(), d, &pb.AgentToolCall{Run: "r_1", Tool: "post_progress"})
			return err
		},
	}
	for name, call := range calls {
		for _, refusal := range refusals {
			t.Run(name+"/"+codeOf(t, refusal), func(t *testing.T) {
				t.Parallel()
				host := &fakeHost{ownErr: refusal}
				err := call(newTestHub(host, nil))
				if !errors.Is(err, refusal) {
					t.Fatalf("%s = %v, want OwnRun's refusal %v", name, err, refusal)
				}
				if n := host.emitCount(); n != 0 {
					t.Fatalf("a refused %s emitted %d events", name, n)
				}
			})
		}
	}
}

func TestRunAcceptedRefusesARunThatAlreadyEnded(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"finished", "failed"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{run: store.Run{ID: "r_1", State: state}}
			err := newTestHub(host, nil).RunAccepted(context.Background(), computers.NewMachine("m_1", "mini", &fakeLink{}), &pb.RunAccept{Run: "r_1", NativeSession: "s"})
			if err == nil {
				t.Fatal("accepting an ended run succeeded")
			}
			if code := codeOf(t, err); code != "conflict" {
				t.Fatalf("code = %q, want conflict", code)
			}
		})
	}
}

func TestRunFinishedForARunThatAlreadyEndedChangesNothing(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"finished", "failed"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{run: store.Run{ID: "r_1", State: state}}
			err := newTestHub(host, nil).RunFinished(context.Background(), computers.NewMachine("m_1", "mini", &fakeLink{}), &pb.RunFinish{Run: "r_1", State: "failed", Error: "late"})
			if err != nil {
				t.Fatalf("RunFinished = %v", err)
			}
			if n := host.emitCount(); n != 0 {
				t.Fatalf("a second finish emitted %d events", n)
			}
		})
	}
}

func TestRunOnIsWhatTheRunsComputerSaidWithItsUsage(t *testing.T) {
	t.Parallel()
	cases := []struct{ said, want string }{
		{"api_key", "api_key"},
		{"subscription", "subscription"},
		{"", "subscription"},
		{"something-new", "subscription"},
	}
	for _, c := range cases {
		t.Run(c.said, func(t *testing.T) {
			t.Parallel()
			h := newTestHub(&fakeHost{}, nil)
			h.runLogin.Store("r_1", c.said)
			if got := h.runOn(context.Background(), store.Run{ID: "r_1", Harness: "codex"}); got != c.want {
				t.Fatalf("runOn = %q, want %q", got, c.want)
			}
		})
	}
}
