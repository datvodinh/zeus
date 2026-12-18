package chat

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
)

// Bug (2026-12-18): an edit or delete reached only the thread a message was last forwarded to. Property: whatever
// is found about who got a message, each thread but the one it was written in is held once, the oldest first, with
// its copy when any finding has one and as started when any finding says so.
func TestEveryThreadThatGotAMessageIsHeldOnce(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		born := time.Unix(1_800_000_000, 0)
		ids := []string{"t1", "t2", "t3", "t4", "t5"}
		var found []holder
		for range rapid.IntRange(0, 12).Draw(rt, "findings") {
			i := rapid.IntRange(0, len(ids)-1).Draw(rt, "thread")
			found = append(found, holder{
				thread:  store.Thread{ID: ids[i], CreatedAt: pgtype.Timestamptz{Time: born.Add(time.Duration(i) * time.Minute), Valid: true}},
				copy:    rapid.SampledFrom([]string{"", "fwd:m"}).Draw(rt, "copy"),
				started: rapid.Bool().Draw(rt, "started"),
			})
		}
		var own *store.Thread
		if rapid.Bool().Draw(rt, "written in a thread") {
			own = &store.Thread{ID: rapid.SampledFrom(ids).Draw(rt, "own")}
		}

		got := oncePerThread(found, own)

		want := map[string]holder{}
		for _, h := range found {
			if own != nil && h.thread.ID == own.ID {
				continue
			}
			w := want[h.thread.ID]
			w.copy, w.started = max(w.copy, h.copy), w.started || h.started
			want[h.thread.ID] = w
		}
		if len(got) != len(want) {
			rt.Fatalf("%d threads held, want %d: %v", len(got), len(want), got)
		}
		for i, h := range got {
			w, ok := want[h.thread.ID]
			if !ok || h.copy != w.copy || h.started != w.started {
				rt.Fatalf("thread %s held as copy %q started %v, want %q %v (found: %v)", h.thread.ID, h.copy, h.started, w.copy, w.started, ok)
			}
			if i > 0 && got[i-1].thread.ID >= h.thread.ID {
				rt.Fatalf("threads out of order: %s before %s", got[i-1].thread.ID, h.thread.ID)
			}
		}
	})
}

func TestReachedNamesTheThreadsToldAndTheOnesLeftAlone(t *testing.T) {
	t.Parallel()
	a := store.Thread{ID: "th_a", Title: "Paint the page", State: "working"}
	b := store.Thread{ID: "th_b", Title: "Write the copy", State: "review_ready"}
	c := store.Thread{ID: "th_c", Title: "Plan the launch", State: "done"}
	d := store.Thread{ID: "th_d", Title: "Write the post", State: "paused"}
	cases := []struct {
		name       string
		told, left []store.Thread
		want       string
	}{
		{"nobody had it", nil, nil, "\n\nNo thread had this message from the server."},
		{"all told", []store.Thread{a, b}, nil, "\n\nThe server already told the threads that had it: [Paint the page](thread:th_a), [Write the copy](thread:th_b)."},
		{"all left", nil, []store.Thread{c, d}, "\n\nNot told, because they are finished or paused: [Plan the launch](thread:th_c) (done), [Write the post](thread:th_d) (paused)."},
		{"some of each", []store.Thread{a}, []store.Thread{c}, "\n\nThe server already told the threads that had it: [Paint the page](thread:th_a).\n\nNot told, because they are finished or paused: [Plan the launch](thread:th_c) (done)."},
	}
	for _, k := range cases {
		if got := reached(k.told, k.left); got != k.want {
			t.Errorf("%s: reached = %q, want %q", k.name, got, k.want)
		}
	}
}
