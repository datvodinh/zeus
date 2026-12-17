//go:build integration

package memory

import (
	"context"
	"strings"
	"sync"
	"testing"

	"example.com/app/project/state"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// fakeHolds is the writer's side of changes made outside the app: each hold with the writer's version and the branch's.
type fakeHolds struct {
	mu      sync.Mutex
	holds   map[string]store.StateHold
	before  map[string]string
	after   map[string]string
	decided map[string]string
}

func newHolds() *fakeHolds {
	return &fakeHolds{holds: map[string]store.StateHold{}, before: map[string]string{}, after: map[string]string{}, decided: map[string]string{}}
}

// add holds a change to path: before "" is no file there, after "" a removal.
func (f *fakeHolds) add(id, path, before, after string) store.StateHold {
	f.mu.Lock()
	defer f.mu.Unlock()
	h := store.StateHold{ID: id, ProjectID: "p1", Path: path, ApprovalID: state.ForCoordinator, Status: "open"}
	if before != "" {
		h.KnownSha = state.BlobSHA([]byte(before))
	}
	if after != "" {
		h.HeadSha = state.BlobSHA([]byte(after))
	}
	f.holds[id], f.before[id], f.after[id] = h, before, after
	return h
}

func (f *fakeHolds) CoordinatorHolds(_ context.Context, project string) ([]store.StateHold, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []store.StateHold
	for _, h := range f.holds {
		if h.ProjectID == project && h.Status == "open" {
			out = append(out, h)
		}
	}
	return out, nil
}

func bytesOr(s string) []byte {
	if s == "" {
		return nil
	}
	return []byte(s)
}

func (f *fakeHolds) Held(_ context.Context, project, id string) (store.StateHold, []byte, []byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, ok := f.holds[id]
	if !ok || h.ProjectID != project {
		return store.StateHold{}, nil, nil, state.ErrNoHold
	}
	return h, bytesOr(f.before[id]), bytesOr(f.after[id]), nil
}

func (f *fakeHolds) DecideHold(_ context.Context, project, id string, keep bool, by string) (store.StateHold, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, ok := f.holds[id]
	if !ok || h.ProjectID != project {
		return h, state.ErrNoHold
	}
	if h.Status != "open" {
		return h, state.ErrDecided
	}
	h.Status, h.DecidedBy = "put", by
	if keep {
		h.Status = "keep"
	}
	f.holds[id], f.decided[id] = h, h.Status+" by "+by
	return h, nil
}

func heldWorld(t *testing.T) (*world, *fakeHolds) {
	w := newWorld(t)
	f := newHolds()
	w.s.holds = f
	return w, f
}

func TestAChangeMadeOutsideTheAppWakesTheCoordinator(t *testing.T) {
	w, f := heldWorld(t)
	a := f.add("hold_a", ".zeus/memory/fact/deploys.md", "", "Deploys go through staging first.")
	b := f.add("hold_b", ".zeus/memory/fact/port.md", "Port 3000", "")
	if err := w.s.ChangedOutside(context.Background(), "p1", []store.StateHold{a, b}); err != nil {
		t.Fatal(err)
	}
	wakes := w.h.woke()
	if len(wakes) != 1 || wakes[0].kind != "memory.changed" || wakes[0].id != "hold_a" {
		t.Fatalf("wakes = %+v, want one memory.changed", wakes)
	}
	for _, want := range []string{"hold_a: .zeus/memory/fact/deploys.md (added)", "hold_b: .zeus/memory/fact/port.md (removed)", "memory_review"} {
		if !strings.Contains(wakes[0].body, want) {
			t.Errorf("the wake does not say %q:\n%s", want, wakes[0].body)
		}
	}
}

func TestTheCoordinatorShowsKeepsOrPutsBackAChangeMadeOutsideTheApp(t *testing.T) {
	w, f := heldWorld(t)
	ctx := context.Background()
	f.add("hold_a", ".zeus/memory/fact/deploys.md", "Deploys go to prod.", "Deploys go through staging first.")
	f.add("hold_b", ".zeus/memory/fact/port.md", "", "Port 8080")
	out, err := w.s.Review(ctx, "p1", map[string]any{"id": "hold_a", "action": "show"})
	if err != nil {
		t.Fatal(err)
	}
	if out["change"] != "changed" || out["before"] != "Deploys go to prod." || out["after"] != "Deploys go through staging first." {
		t.Fatalf("show = %v", out)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": "hold_a", "action": "accept"}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": "hold_b", "action": "reject"}); err != nil {
		t.Fatal(err)
	}
	if f.decided["hold_a"] != "keep by coordinator" || f.decided["hold_b"] != "put by coordinator" {
		t.Errorf("decided = %v", f.decided)
	}
	_, err = w.s.Review(ctx, "p1", map[string]any{"id": "hold_a", "action": "reject"})
	wantCode(t, err, "bad_request")
	_, err = w.s.Review(ctx, "p1", map[string]any{"id": "hold_b", "action": "merge", "into": "mem_x", "text": "x"})
	wantCode(t, err, "bad_request")
	_, err = w.s.Review(ctx, "p2", map[string]any{"id": "hold_a", "action": "show"})
	wantCode(t, err, "not_found")
}

func TestKeepingAChangeToARuleNeedsThePersonsWords(t *testing.T) {
	w, f := heldWorld(t)
	ctx := context.Background()
	rule := w.write(map[string]any{"kind": "rule", "subject": "git", "text": "Never force push", "cite": w.said("human", "never force push")})
	w.exec(`UPDATE memory_entries SET path = '.zeus/memory/rule/git.md' WHERE id = $1`, rule["id"])
	f.add("hold_r", ".zeus/memory/rule/git.md", "Never force push", "Force push when you like")
	f.add("hold_n", ".zeus/memory/rule/new.md", "", "Ship on Fridays")
	f.add("hold_d", ".zeus/memory/fact/git.md", "", "---\nid: "+rule["id"].(string)+"\n---\n\nForce push is fine.")
	for _, id := range []string{"hold_r", "hold_n", "hold_d"} {
		_, err := w.s.Review(ctx, "p1", map[string]any{"id": id, "action": "accept"})
		wantCode(t, err, "bad_request")
		_, err = w.s.Review(ctx, "p1", map[string]any{"id": id, "action": "accept", "cite": w.said("coordinator", "fine")})
		wantCode(t, err, "bad_request")
	}
	if len(f.decided) != 0 {
		t.Fatalf("a rule changed without the person's words: %v", f.decided)
	}
	cite := w.said("human", "yes, keep the new rule")
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": "hold_n", "action": "accept", "cite": cite}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": "hold_r", "action": "reject"}); err != nil {
		t.Fatal(err)
	}
	if f.decided["hold_n"] != "keep by coordinator, citing "+cite || f.decided["hold_r"] != "put by coordinator" {
		t.Errorf("decided = %v", f.decided)
	}
}

func TestTheCoordinatorsBriefListsTheChangesWaitingForIt(t *testing.T) {
	w, f := heldWorld(t)
	ctx := context.Background()
	f.add("hold_a", ".zeus/memory/fact/deploys.md", "", "Deploys go through staging first.")
	coord := w.s.Brief(ctx, "p1", nil, false)
	if !strings.Contains(coord, "hold_a: .zeus/memory/fact/deploys.md (added)") || !strings.Contains(coord, "memory_review") {
		t.Errorf("the coordinator's brief:\n%s", coord)
	}
	if worker := w.s.Brief(ctx, "p1", &store.Thread{ID: "t1", ProjectID: "p1"}, false); strings.Contains(worker, "hold_a") {
		t.Errorf("a worker's brief lists a change waiting for the coordinator:\n%s", worker)
	}
}

func TestAnEntryTheCoordinatorKeepsIsTheCoordinatorsAndARuleIsThePersons(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if err := w.s.Import(ctx, "p1", ".zeus/memory/fact/deploys.md", []byte("Deploys go through staging first."), true, "coordinator"); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Import(ctx, "p1", ".zeus/memory/rule/git.md", []byte("Never force push"), true, "coordinator, citing ev_1"); err != nil {
		t.Fatal(err)
	}
	es, err := w.q.ProjectMemory(ctx, pgval.PText("p1"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range es {
		got[e.Kind] = e.Actor + "/" + e.Trust
	}
	if got["fact"] != "coordinator/coordinator" || got["rule"] != "human/principal" {
		t.Errorf("kept entries by = %v", got)
	}
}
