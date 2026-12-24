//go:build integration

package inbox

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// question is one that a program asks: its computer asks it again for as long as it has no answer.
type question struct {
	call   string
	run    store.Run
	stop   context.CancelFunc
	answer chan asked
}

// Property: however often the questions of two threads for the same step are asked again, and however often the project's
// side starts anew in between, one card comes out, each question waits on it once, and each hears what a person decided
// there.
func TestAQuestionThatIsAskedAgainIsTheSameCard(t *testing.T) {
	k := newStack(t, Config{})
	bg := context.Background()
	if _, err := k.q.CreateThread(bg, store.CreateThreadParams{ID: "thr_2", ProjectID: "p1", Title: "Test it", State: "working", Needs: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	other, err := k.q.CreateRun(bg, store.CreateRunParams{ID: "run_2", ThreadID: "thr_2", MachineID: pgval.PText("m1"), State: "running", Harness: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	runs := []store.Run{k.run, other}
	k.h.others = map[string]store.Run{other.ID: other}
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		detail := fmt.Sprintf("connection-%d", n)
		ask := func(q *question) {
			var ctx context.Context
			ctx, q.stop = context.WithCancel(bg)
			q.answer = make(chan asked, 1)
			s, to := k.s, q.answer
			go func() {
				d, err := s.Ask(ctx, k.mach, &pb.ApprovalAsk{Run: q.run.ID, Call: q.call, Approval: &pb.Approval{Action: "secret", Detail: detail}})
				to <- asked{d, err}
			}()
		}
		// lost is what an answer that came to nothing looks like.
		lost := func(q *question) {
			q.stop()
			if a := <-q.answer; a.err == nil {
				rt.Fatalf("a question whose computer is away was answered: %v", a.dec)
			}
		}
		var qs []*question
		// card is the one that all of them wait on.
		card := func() (id string) {
			eventually(t, fmt.Sprintf("a card for %d", len(qs)), func() bool {
				var on, count int
				row := k.pool.QueryRow(bg, `SELECT id, cardinality(calls), (body->>'count')::int FROM approvals WHERE status = 'pending'`)
				if err := row.Scan(&id, &on, &count); err != nil {
					return false
				}
				if on > len(qs) || count != min(on, 2) {
					rt.Fatalf("%d of %d questions wait on the card, and it counts %d", on, len(qs), count)
				}
				return on == len(qs)
			})
			for _, q := range qs {
				eventually(t, q.run.ThreadID+" to need you", func() bool {
					th, err := k.q.GetThread(bg, q.run.ThreadID)
					return err == nil && th.State == "needs_you"
				})
			}
			return id
		}
		for i := range rapid.IntRange(1, 3).Draw(rt, "questions") {
			q := &question{call: fmt.Sprintf("n%d.q%d", n, i), run: rapid.SampledFrom(runs).Draw(rt, "run")}
			qs = append(qs, q)
			ask(q)
			card()
		}
		id := card()
		away := false
		steps := rapid.SliceOfN(rapid.SampledFrom([]string{"again", "restart", "decide"}), 0, 6).Draw(rt, "steps")
		decision, decided := rapid.SampledFrom([]string{"allow", "deny"}).Draw(rt, "decision"), false
		decide := func() {
			if decided {
				return
			}
			decided = true
			if err := k.s.Resolve(bg, ada, &pb.ApprovalResolve{Id: id, Decision: decision}); err != nil {
				rt.Fatal(err)
			}
		}
		for _, step := range steps {
			switch {
			case step == "decide" && away:
				// Nobody waits just now.
				decide()
			case decided:
			case step == "restart" || !away:
				if !away {
					for _, q := range qs {
						lost(q)
					}
				}
				away = true
				if step == "restart" {
					k.s = New(k.s.cfg, k.pool, k.q, slog.New(slog.NewTextHandler(io.Discard, nil)), k.h)
				}
			case step == "again":
				away = false
				for _, q := range qs {
					ask(q)
				}
				if again := card(); again != id {
					rt.Fatalf("asked again, it is the card %s and not %s", again, id)
				}
			}
		}
		if away {
			for _, q := range qs {
				ask(q)
			}
		}
		decide()
		for _, q := range qs {
			if a := <-q.answer; a.err != nil || a.dec.Decision != decision {
				rt.Fatalf("%s is decided %v, %v, want %s", q.call, a.dec, a.err, decision)
			}
		}
		if all, err := k.s.Pending(bg); err != nil || len(all) > 0 {
			rt.Fatalf("cards are left: %v, %v", all, err)
		}
		for _, r := range runs {
			if th, err := k.q.GetThread(bg, r.ThreadID); err != nil || th.State != "working" {
				rt.Fatalf("%s is %s after its answer: %v", th.ID, th.State, err)
			}
		}
		if _, err := k.pool.Exec(bg, `DELETE FROM approvals`); err != nil {
			rt.Fatal(err)
		}
	})
}
