//go:build integration

package threads_test

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/project/side"
	"example.com/app/project/threads"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a run given to its computer again, or moved before its agent began, carried the thread's goal in place of its
// own words, so what you had just written reached no agent. Property: whatever happens between your message and the
// agent's first event, the run the thread then has is given your message.
func TestWhatYouWroteReachesAnAgent(t *testing.T) {
	const wrote = "now add the second page"
	w := newWorld(t)
	w.project()
	var links []*link
	for _, id := range []string{"m1", "m2"} {
		_, l := w.computer(id)
		links = append(links, l)
	}
	back := func(id string) {
		d, l := w.connect(id)
		links = append(links, l)
		w.side.Hub.ResumeRunsOn(w.ctx, d)
	}
	rapid.Check(t, func(rt *rapid.T) {
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: "Make the first page"})
		if err != nil {
			rt.Fatal(err)
		}
		defer func() { _ = w.side.Hub.Act(w.ctx, th.Id, "resolve") }()
		active := func() store.Run {
			r, err := w.q.ActiveRunForThread(w.ctx, th.Id)
			if err != nil {
				rt.Fatalf("the thread has no run, it is %+v: %v", w.thread(th.Id), err)
			}
			return r
		}
		begin := func() string {
			r := active()
			d := w.online.Get(r.MachineID.String)
			if err := w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: r.ID}); err != nil {
				rt.Fatal(err)
			}
			said := &pb.StreamEvent{Id: "a", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "On it."}}}
			if _, err := w.side.Hub.RunEvents(w.ctx, d, &pb.RunEvents{Run: r.ID, FirstDseq: 1, Events: []*pb.StreamEvent{said}}); err != nil {
				rt.Fatal(err)
			}
			return r.ID
		}
		given := func(after string) string {
			run, prompt := active().ID, ""
			for _, l := range links {
				for _, a := range l.assigned() {
					if a.Run.Id == run {
						prompt = a.Prompt
					}
				}
			}
			if after != "" && !strings.Contains(prompt, wrote) {
				rt.Fatalf("after %q the thread's run was given %q, without your message", after, prompt)
			}
			return prompt
		}
		first := begin()
		if err := w.side.Hub.RunFinished(w.ctx, w.online.Get(w.run(first).MachineID.String), &pb.RunFinish{Run: first, State: "finished", Summary: "The first page is there."}); err != nil {
			rt.Fatal(err)
		}
		w.side.Hub.Deliver(w.ctx, th.Id, wrote, "human", false)
		given("your message")
		steps := rapid.SliceOfN(rapid.SampledFrom([]string{"away and back", "restart", "accepted", "lost", "moved", "paused", "not started"}), 0, 5).Draw(rt, "steps")
		for _, step := range steps {
			r := active()
			d := w.online.Get(r.MachineID.String)
			var err error
			switch step {
			case "away and back":
				w.online.Remove(d)
				back(r.MachineID.String)
			case "restart":
				w.build(side.Config{})
				back("m1")
				back("m2")
			case "accepted":
				err = w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: r.ID})
			case "lost":
				w.side.Hub.ReconcileRuns(w.ctx, d, nil)
				w.side.Hub.ReconcileRuns(w.ctx, d, nil)
			case "moved":
				w.side.Hub.MoveRun(w.ctx, r, "offline")
			case "paused":
				if err = w.side.Hub.Act(w.ctx, th.Id, "pause"); err == nil {
					err = w.side.Hub.Act(w.ctx, th.Id, "resume")
				}
			case "not started":
				if err = w.side.Hub.RunFinished(w.ctx, d, &pb.RunFinish{Run: r.ID, State: "failed", Error: "no folder"}); err == nil {
					err = w.side.Hub.Act(w.ctx, th.Id, "retry")
				}
			}
			if err != nil {
				rt.Fatalf("%s: %v", step, err)
			}
			given(step)
		}
		w.side.Hub.MoveRun(w.ctx, w.run(begin()), "offline")
		if got := given(""); !strings.HasPrefix(got, "Make the first page\n\nYou are continuing on another computer. Where the last one stopped: On it.") {
			rt.Fatalf("moved after its agent began, the thread was given %q", got)
		}
	})
}
