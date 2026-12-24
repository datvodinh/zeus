package main

import (
	"os"
	"testing"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/keeper"
)

// The command is a keeper of the harnesses that the daemon has.
func TestKeepHasAProgram(t *testing.T) {
	t.Setenv(mainVar, "1")
	//nolint:usetesting // the box has a unix socket, and t.TempDir can be too long for one
	root, err := os.MkdirTemp("", "k")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	b, err := keeper.Make(t.Context(), root, "a1", "s1", os.Args[0], "keep", "--dir")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.End)
	l, err := b.Open(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	p := "s" + b.ID + ".p1"
	l.Order(agent.Order{ID: "start:" + p, Do: agent.Start, Program: p, Harness: "script"}, &keeper.Opening{Self: os.Args[0], Cwd: t.TempDir()})
	l.Order(agent.Order{ID: "turn:1", Do: agent.Send, Program: p, Text: "exit 0"}, nil)
	reason := ""
	for h := range l.Heard() {
		for k := range h.Records {
			r := &h.Records[k]
			if end := r.Event.GetTurnEnd(); end != nil {
				reason = end.Reason
			}
			if r.Ended {
				if reason != "completed" || r.Err != "" {
					t.Fatalf("its turn ended %q, and it with %q", reason, r.Err)
				}
				return
			}
		}
	}
	t.Fatalf("the line broke: %v", l.Err())
}
