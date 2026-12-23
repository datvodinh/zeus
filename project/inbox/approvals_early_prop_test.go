//go:build integration

package inbox

import (
	"context"
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a card that was answered the moment it came out left its question open, and its thread needed you for good.
// Property: however early a card is answered, the last that the apps hear of it and of its question is the answer, and
// the thread works on.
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
		seen, card, answered := 0, "", make(chan error, 1)
		k.h.mu.Lock()
		k.h.events = nil
		k.h.onEmit = func(ev *pb.StreamEvent) {
			if a := ev.GetApprovalRequested(); a != nil {
				card = a.Approval.Id
			}
			if seen++; seen != first {
				return
			}
			go func() {
				answered <- k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: card, Decision: decision, Scope: "once"})
			}()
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
		last := map[string]*pb.StreamEvent{}
		for _, e := range k.h.events {
			last[e.stream+" "+e.ev.Id] = e.ev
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
