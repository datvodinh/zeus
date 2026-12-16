//go:build integration

package memory

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestSearchGetAndReadKeepToTheProject(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	prod := w.write(map[string]any{"kind": "fact", "subject": "db", "text": "The prod database is db-1"})
	w.write(map[string]any{"kind": "pointer", "subject": "docs", "text": "Docs live in docs/"})
	if _, err := w.s.Write(ctx, "p2", map[string]any{"kind": "fact", "subject": "db", "text": "Another project's database"}); err != nil {
		t.Fatal(err)
	}
	th := store.Thread{ID: "t1", ProjectID: "p1"}

	out, _ := w.s.Search(ctx, "p1", &th, map[string]any{"query": ""})
	if got := found(out); len(got) != 2 {
		t.Errorf("a thread finds %v, want both of its project's entries", got)
	}
	out, _ = w.s.Search(ctx, "p1", &th, map[string]any{"query": "database"})
	if got := found(out); len(got) != 1 || got[0] != prod["id"] {
		t.Errorf("a thread searching finds %v", got)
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

	_, err := w.s.Get(ctx, "p2", nil, map[string]any{"id": prod["id"]})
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

func TestAProposalIsARowAndAcceptingItMakesItActive(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	out, err := w.propose("r1", map[string]any{"subject": "dev", "text": "Use pnpm"})
	if err != nil {
		t.Fatal(err)
	}
	w.s.TakeProposals("r1")
	if e := w.entry(out["id"].(string)); e.Status != "proposed" || e.Path != "" || e.Pull != 0 {
		t.Fatalf("a proposal is %s with file %q and pull request %d, want a row and nothing else", e.Status, e.Path, e.Pull)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": out["id"], "action": "accept"}); err != nil {
		t.Fatal(err)
	}
	if e := w.entry(out["id"].(string)); e.Status != "active" {
		t.Errorf("accepted, the entry is %s", e.Status)
	}
}

func TestAKeptFileIsTheEntryAPersonVouchedFor(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	made := w.write(map[string]any{"kind": "fact", "subject": "port", "text": "The API is on port 3000"})
	id := made["id"].(string)
	p := Folder + "fact/port-" + id[len(id)-6:] + ".md"
	w.exec(`UPDATE memory_entries SET path = $2 WHERE id = $1`, id, p)
	edited := render(store.MemoryEntry{ID: id, Kind: "fact", Subject: "port", Body: "The API is on port 8080"})
	if err := w.s.Import(ctx, "p1", p, edited, true, "Dat"); err != nil {
		t.Fatal(err)
	}
	if e := w.entry(id); e.Body != "The API is on port 8080" || e.Actor != "human" || e.Trust != "principal" || e.Status != "active" {
		t.Errorf("after a kept edit: %q by %s (%s), %s", e.Body, e.Actor, e.Trust, e.Status)
	}
	fresh := Folder + "decision/db.md"
	if err := w.s.Import(ctx, "p1", fresh, []byte("---\nsubject: db\n---\nUse Postgres"), true, "Dat"); err != nil {
		t.Fatal(err)
	}
	var newID, cite string
	if err := w.pool.QueryRow(ctx, `SELECT id, cite FROM memory_entries WHERE path = $1`, fresh).Scan(&newID, &cite); err != nil {
		t.Fatalf("a kept new file made no entry: %v", err)
	}
	if e := w.entry(newID); e.Kind != "decision" || e.Body != "Use Postgres" || e.Actor != "human" || !strings.Contains(cite, "Dat") {
		t.Errorf("the new entry is %+v", e)
	}
	if err := w.s.Import(ctx, "p1", p, nil, false, "Dat"); err != nil {
		t.Fatal(err)
	}
	if e := w.entry(id); e.Status != "retired" || e.Path != "" {
		t.Errorf("after a kept removal the entry is %s at %q", e.Status, e.Path)
	}
	if err := w.s.Import(ctx, "p1", Folder+"fact/bad.md", []byte("---\nkind: [\n---\n"), true, "Dat"); err == nil {
		t.Error("a file that does not parse was taken in")
	}
}
