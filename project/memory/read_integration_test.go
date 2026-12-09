//go:build integration

package memory

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestSearchGetAndReadRespectEnvironmentAndProject(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	prod := w.write(map[string]any{"kind": "fact", "subject": "db", "text": "The prod database is db-1", "env": "prod"})
	anyEnv := w.write(map[string]any{"kind": "pointer", "subject": "docs", "text": "Docs live in docs/"})
	if _, err := w.s.Write(ctx, "p2", map[string]any{"kind": "fact", "subject": "db", "text": "Another project's database"}); err != nil {
		t.Fatal(err)
	}
	dev := store.Thread{ID: "t1", ProjectID: "p1", Goal: "dev"}
	inProd := store.Thread{ID: "t2", ProjectID: "p1", Goal: "prod"}

	out, _ := w.s.Search(ctx, "p1", &dev, map[string]any{"query": ""})
	if got := found(out); len(got) != 1 || got[0] != anyEnv["id"] {
		t.Errorf("a dev thread finds %v, want only the entry with no environment", got)
	}
	out, _ = w.s.Search(ctx, "p1", &inProd, map[string]any{"query": "database"})
	if got := found(out); len(got) != 1 || got[0] != prod["id"] {
		t.Errorf("a prod thread searching finds %v", got)
	}
	if out, _ := w.s.Search(ctx, "p1", nil, map[string]any{"query": "", "limit": float64(1)}); out["count"] != 1 {
		t.Errorf("limit 1 returned %v entries", out["count"])
	}
	if out, _ := w.s.Search(ctx, "p1", nil, map[string]any{"query": "", "subject": "docs"}); out["count"] != 1 {
		t.Errorf("a subject filter returned %v entries", out["count"])
	}
	if out, _ := w.s.Search(ctx, "p1", nil, map[string]any{"query": "nothing matches this"}); out["count"] != 0 {
		t.Errorf("a search for nothing returned %v entries", out["count"])
	}

	_, err := w.s.Get(ctx, "p1", &dev, map[string]any{"id": prod["id"]})
	wantCode(t, err, "not_found")
	_, err = w.s.Get(ctx, "p2", nil, map[string]any{"id": prod["id"]})
	wantCode(t, err, "not_found")
	bySubject, err := w.s.Get(ctx, "p1", nil, map[string]any{"subject": " db.md "})
	if err != nil || bySubject["subject"] != "db" || len(bySubject["entries"].([]map[string]any)) != 1 {
		t.Errorf("Get by subject = %v, %v", bySubject, err)
	}

	read, err := w.s.Read(ctx, "p1", "db.md")
	if err != nil || read["text"] != "The prod database is db-1" {
		t.Errorf("Read(db.md) = %v, %v", read, err)
	}
	list, err := w.s.Read(ctx, "p1", "")
	if err != nil || len(list["files"].([]string)) != 2 {
		t.Errorf("Read of the folder = %v, %v", list, err)
	}
}

func TestBriefShowsEachKindAndStaysInBudget(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if got := w.s.Brief(ctx, "p1", nil, false); !strings.Contains(got, "No memory yet.") {
		t.Fatalf("an empty brief:\n%s", got)
	}
	cite := w.said("human", "never deploy on Friday")
	w.write(map[string]any{"kind": "rule", "subject": "deploy", "text": "Never deploy on Friday", "cite": cite})
	w.write(map[string]any{"kind": "lesson", "subject": "tests", "text": "Flaky tests hide in e2e"})
	if _, err := w.propose("r1", map[string]any{"subject": "dev", "text": "Use pnpm"}); err != nil {
		t.Fatal(err)
	}
	w.s.TakeProposals("r1")
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state, latest) VALUES ('t1', 'p1', 'Mine', 'g', 'working', ''), ('t2', 'p1', 'Fix login', 'g', 'working', 'running tests'), ('t3', 'p1', 'Secret', 'g', 'working', '')`)
	w.h.hidden["t3"] = true
	w.h.approvals = []*pb.Approval{{Project: "p1"}, {Project: "p2"}}
	w.h.schedules = []*pb.Schedule{{Name: "Nightly", State: "active", NextRunMs: time.Date(2030, 1, 2, 3, 4, 0, 0, time.UTC).UnixMilli()}, {Name: "Paused", State: "paused", NextRunMs: 5}}

	coordinator := w.s.Brief(ctx, "p1", nil, true)
	for _, want := range []string{
		"## Now\n", `t2 "Fix login" · working · running tests`, `t3 "Secret"`, "Waiting on the person in the Inbox: 1", "Next scheduled: Nightly at Jan 2 03:04 UTC",
		"## Rules (the person's own words; follow them)\n- [deploy] Never deploy on Friday (the person,", "## Knowledge", "[lesson · tests] Flaky tests hide in e2e (coordinator,",
		"## Proposed by threads, waiting for your review", "[fact · dev] Use pnpm (a thread,",
	} {
		if !strings.Contains(coordinator, want) {
			t.Errorf("the coordinator's brief lacks %q:\n%s", want, coordinator)
		}
	}
	if strings.Contains(coordinator, "Paused") || strings.Contains(coordinator, "memory_propose") {
		t.Errorf("the coordinator's brief shows a paused schedule or the worker's note:\n%s", coordinator)
	}

	mine := store.Thread{ID: "t1", ProjectID: "p1"}
	worker := w.s.Brief(ctx, "p1", &mine, true)
	for _, want := range []string{"## Your proposals, waiting for the coordinator", `t2 "Fix login"`, "memory_propose up to 3"} {
		if !strings.Contains(worker, want) {
			t.Errorf("the worker's brief lacks %q:\n%s", want, worker)
		}
	}
	for _, not := range []string{`t1 "Mine"`, `t3 "Secret"`} {
		if strings.Contains(worker, not) {
			t.Errorf("the worker's brief shows %q:\n%s", not, worker)
		}
	}
	other := store.Thread{ID: "t2", ProjectID: "p1"}
	if got := w.s.Brief(ctx, "p1", &other, false); strings.Contains(got, "Use pnpm") || strings.Contains(got, "## Now") {
		t.Errorf("another thread's brief shows a proposal that is not its own, or the board it did not ask for:\n%s", got)
	}

	for i := range 60 {
		w.write(map[string]any{"kind": "fact", "subject": "bulk" + string(rune('a'+i%26)) + string(rune('a'+i/26)), "text": strings.Repeat("long fact ", 30)})
	}
	big := w.s.Brief(ctx, "p1", nil, false)
	if len(big) > briefBudget+200 || !strings.Contains(big, "more entries: memory_search finds them.") {
		t.Errorf("a brief over 60 long entries is %d bytes and ends:\n%s", len(big), big[len(big)-200:])
	}
}

func TestNightlyUpkeepRejectsFoldsAndAsksOnlyForJudgment(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	stale, err := w.propose("r1", map[string]any{"subject": "dev", "text": "Nobody reviewed this"})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := w.propose("r1", map[string]any{"subject": "dev", "text": "Still new"})
	if err != nil {
		t.Fatal(err)
	}
	w.s.TakeProposals("r1")
	w.exec(`UPDATE memory_entries SET created_at = now() - interval '8 days' WHERE id = $1`, stale["id"])
	a := w.write(map[string]any{"kind": "fact", "subject": "port", "text": "The API is on port 8080"})
	w.exec(`UPDATE memory_entries SET updated_at = now() - interval '1 hour' WHERE id = $1`, a["id"])
	b, err := w.s.Write(ctx, "p1", map[string]any{"kind": "fact", "subject": "api", "text": "  the api is on PORT 8080 "})
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"one", "two", "three", "four"} {
		w.write(map[string]any{"kind": "fact", "subject": "crowded", "text": text})
	}
	late := w.write(map[string]any{"kind": "commitment", "subject": "report", "text": "Send it", "due": time.Now().Add(-9 * 24 * time.Hour).Format(time.RFC3339)})

	w.s.runMemoryUpkeep(ctx)

	if e := w.entry(stale["id"].(string)); e.Status != "rejected" {
		t.Errorf("a proposal a week old is %s", e.Status)
	}
	if e := w.entry(fresh["id"].(string)); e.Status != "proposed" {
		t.Errorf("a new proposal is %s", e.Status)
	}
	if older, newer := w.entry(a["id"].(string)), w.entry(b["id"].(string)); older.Status != "superseded" || older.SupersededBy != newer.ID || newer.Status != "active" {
		t.Errorf("duplicates: older %s by %q, newer %s", older.Status, older.SupersededBy, newer.Status)
	}
	wakes := w.h.woke()
	if len(wakes) != 1 || wakes[0].project != "p1" || wakes[0].kind != "memory.upkeep" {
		t.Fatalf("wakes = %+v, want one upkeep wake for p1", wakes)
	}
	if body := wakes[0].body; !strings.Contains(body, `subject "crowded" has 4 active entries`) || !strings.Contains(body, late["id"].(string)) {
		t.Errorf("the wake says:\n%s", body)
	}
}

func TestReviewAcceptStopsWhenThePullRequestDoesNotMerge(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	out, err := w.propose("r1", map[string]any{"subject": "dev", "text": "Use pnpm"})
	if err != nil {
		t.Fatal(err)
	}
	w.s.TakeProposals("r1")
	w.exec(`UPDATE memory_entries SET pull = 7 WHERE id = $1`, out["id"])
	conflict := errors.New("the pull request has conflicts")
	w.h.mergeErr = conflict
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": out["id"], "action": "accept"}); !errors.Is(err, conflict) {
		t.Fatalf("Review error = %v, want the merge's", err)
	}
	if e := w.entry(out["id"].(string)); e.Status != "proposed" {
		t.Fatalf("the entry became %s though its pull request did not merge", e.Status)
	}
	w.h.mergeErr = nil
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": out["id"], "action": "accept"}); err != nil {
		t.Fatal(err)
	}
	if e := w.entry(out["id"].(string)); e.Status != "active" || e.Path == "" || e.Mirrored == "" {
		t.Errorf("after the merge: %s, file %q, mirrored %q", e.Status, e.Path, e.Mirrored)
	}
}
