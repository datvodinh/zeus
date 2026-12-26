//go:build integration

package inbox

import (
	"context"
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bugs: a card answered the moment it came out kept its question open; the Inbox had a step before its question.
// Property: however early a card is answered, on itself or through its question, the last that the apps hear of both is
// the answer, the thread works on, and the Inbox never holds a step that waits without its question.
func TestACardAnsweredAtOnceIsAnswered(t *testing.T) {
	k := newStack(t, Config{})
	go func() {
		for range k.h.pushed {
		}
	}()
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		first := rapid.IntRange(1, 6).Draw(rt, "the event it is answered after")
		decision := rapid.SampledFrom([]string{"allow", "deny"}).Draw(rt, "decision")
		asked := rapid.Bool().Draw(rt, "it is answered through its question")
		seen, question, answered := 0, "", make(chan error, 1)
		answer := func() error {
			if asked {
				option := map[string]int32{"allow": 0, "deny": 1}[decision]
				return k.s.AnswerQuestion(context.Background(), ada, &pb.QuestionAnswer{Id: question, Answers: []*pb.QuestionAnswerItem{{Chosen: []int32{option}}}})
			}
			waits, err := k.s.Pending(context.Background())
			if err != nil || len(waits) != 1 {
				return fmt.Errorf("%d cards wait, %w", len(waits), err)
			}
			return k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: waits[0].Id, Decision: decision, Scope: "once"})
		}
		k.h.mu.Lock()
		k.h.events = nil
		k.h.onEmit = func(ev *pb.StreamEvent) {
			if q := ev.GetQuestion(); q != nil {
				question = q.Id
			}
			if seen++; seen != first {
				return
			}
			go func() { answered <- answer() }()
			time.Sleep(20 * time.Millisecond)
		}
		k.h.mu.Unlock()
		ask := k.askAsync(&pb.Approval{Action: "secret", Detail: fmt.Sprintf("connection-%d", n), Why: "Hand it over"})
		if err := <-answered; err != nil {
			rt.Fatal(err)
		}
		if a := <-ask; a.err != nil || a.dec.Decision != decision {
			rt.Fatalf("decided %v, %v", a.dec, a.err)
		}
		k.h.mu.Lock()
		k.h.onEmit = nil
		last, waits, asks := map[string]*pb.StreamEvent{}, false, false
		for _, e := range k.h.events {
			last[e.stream+" "+e.ev.Id] = e.ev
			if e.stream != eventlog.InboxStream {
				continue
			}
			if q := e.ev.GetQuestion(); q != nil {
				asks = q.State == "open"
			} else {
				waits = e.ev.GetApprovalRequested() != nil
			}
			if waits && !asks {
				k.h.mu.Unlock()
				rt.Fatalf("the Inbox holds a step without its question after %v", e.ev)
			}
		}
		k.h.mu.Unlock()
		for at, ev := range last {
			if ev.GetApprovalRequested() != nil || ev.GetQuestion().GetState() == "open" {
				rt.Fatalf("the last word on %s is that it waits: %v", at, ev)
			}
		}
		if s := k.threadState(t); s != "working" {
			rt.Fatalf("the thread is %q", s)
		}
	})
}
