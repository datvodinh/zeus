//go:build integration

package threads

import (
	"context"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

// Bug (PR 127): a message for a run whose computer was away started a second run, or was lost; then (H5) it was held
// in memory and a restart lost it. Property: for any mix of holding, taking and restarts over several runs, every
// held message comes out exactly once, for the run it was held for, in the order it arrived.
func TestHeldMessagesComeOutOnceInOrder(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.Pool(t)
	for _, sql := range []string{
		`INSERT INTO projects (id, name) VALUES ('p1', 'One')`,
		`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t1', 'p1', 'One', 'g', 'working'), ('t2', 'p1', 'Two', 'g', 'working'), ('t3', 'p1', 'Three', 'g', 'working')`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	runs := []string{"r1", "r2", "r3"}
	for i, r := range runs {
		if _, err := pool.Exec(ctx, `INSERT INTO runs (id, thread_id, state, harness, model) VALUES ($1, $2, 'running', 'codex', 'm')`, r, "t"+string(rune('1'+i))); err != nil {
			t.Fatal(err)
		}
	}
	hub := func() *Hub {
		return NewHub(store.New(pool), pool, nil, computers.NewOnline(), quietLogger(), Parts{}, &fakeHost{})
	}
	rapid.Check(t, func(t *rapid.T) {
		if _, err := pool.Exec(ctx, `DELETE FROM held_inputs`); err != nil {
			t.Fatal(err)
		}
		h := hub()
		want := map[string][]string{}
		got := map[string][]string{}
		n := 0
		take := func(run string) {
			for _, in := range h.takeHeld(ctx, run) {
				got[run] = append(got[run], in.text)
			}
		}
		for range rapid.IntRange(0, 40).Draw(t, "steps") {
			run := rapid.SampledFrom(runs).Draw(t, "run")
			switch rapid.SampledFrom([]string{"hold", "take", "restart"}).Draw(t, "step") {
			case "hold":
				n++
				text := string(rune('a'+n%26)) + run
				if err := h.hold(ctx, run, input{text: text}); err != nil {
					t.Fatal(err)
				}
				want[run] = append(want[run], text)
			case "take":
				take(run)
			case "restart":
				h = hub()
			}
		}
		for _, run := range runs {
			take(run)
			if !reflect.DeepEqual(got[run], want[run]) {
				t.Fatalf("run %s: took %v, held %v", run, got[run], want[run])
			}
		}
	})
}
