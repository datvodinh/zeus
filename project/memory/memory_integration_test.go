//go:build integration

package memory

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

type world struct {
	t    *testing.T
	s    *Service
	h    *fakeHost
	pool *pgxpool.Pool
	q    *store.Queries
	log  *eventlog.Log
}

// newWorld is memory as rows only (no repository) on a real database with projects p1 and p2.
func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	h := newHost()
	w := &world{t: t, h: h, pool: pool, q: store.New(pool), log: eventlog.New(pool)}
	w.s = New(w.q, w.log, h, nil, quiet())
	w.exec(`INSERT INTO projects (id, name) VALUES ('p1', 'One'), ('p2', 'Two')`)
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

func (w *world) write(args map[string]any) map[string]any {
	w.t.Helper()
	out, err := w.s.Write(context.Background(), "p1", args)
	if err != nil {
		w.t.Fatalf("Write(%v): %v", args, err)
	}
	return out
}

func (w *world) entry(id string) store.MemoryEntry {
	w.t.Helper()
	e, err := w.q.GetMemory(context.Background(), id)
	if err != nil {
		w.t.Fatalf("no entry %s: %v", id, err)
	}
	return e
}

// said appends a chat message by author and returns its id.
func (w *world) said(author, text string) string {
	w.t.Helper()
	ev, err := w.log.Append(context.Background(), eventlog.ChatStream("p1"), &pb.StreamEvent{
		Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: author, Text: text}},
	})
	if err != nil {
		w.t.Fatal(err)
	}
	return ev.Id
}

func (w *world) propose(run string, args map[string]any) (map[string]any, error) {
	return w.s.Propose(context.Background(), store.Run{ID: run}, store.Thread{ID: "t1", ProjectID: "p1", Title: "Worker"}, args)
}

func found(out map[string]any) []string {
	var got []string
	entries, _ := out["entries"].([]map[string]any)
	for _, e := range entries {
		got = append(got, e["id"].(string))
	}
	return got
}

func TestWriteAddsThenEditsWithAVersionCheck(t *testing.T) {
	w := newWorld(t)
	first := w.write(map[string]any{"kind": "fact", "subject": "deploy", "text": "Deploys go out on Fridays", "pinned": true})
	id := first["id"].(string)
	if e := w.entry(id); e.Body != "Deploys go out on Fridays" || e.Status != "active" || e.Actor != "coordinator" || !e.Pinned || e.Version != 1 || e.ProjectID.String != "p1" {
		t.Fatalf("row = %+v", e)
	}
	second := w.write(map[string]any{"id": id, "text": "Deploys go out on Mondays", "if_version": float64(1)})
	if second["version"] != int32(2) || second["pinned"] != true || second["kind"] != "fact" {
		t.Errorf("edited entry = %v, want version 2 with what was not sent kept", second)
	}
	stale := w.write(map[string]any{"id": id, "text": "Deploys never go out", "if_version": float64(1)})
	if stale["error"] != "version_conflict" || stale["current"].(map[string]any)["text"] != "Deploys go out on Mondays" {
		t.Errorf("a write on a stale version = %v, want a conflict with the current entry", stale)
	}
	if e := w.entry(id); e.Body != "Deploys go out on Mondays" || e.Version != 2 {
		t.Errorf("after the conflict the row is %q v%d", e.Body, e.Version)
	}
	got, err := w.s.Get(context.Background(), "p1", nil, map[string]any{"id": id})
	if err != nil {
		t.Fatal(err)
	}
	hist, _ := got["earlier_versions"].([]map[string]any)
	if len(hist) != 1 || hist[0]["text"] != "Deploys go out on Fridays" {
		t.Errorf("earlier versions = %v", got["earlier_versions"])
	}
	// A subject alone updates that subject's one entry: the shape the file tools had.
	w.write(map[string]any{"path": "deploy.md", "text": "Deploys go out daily"})
	if e := w.entry(id); e.Body != "Deploys go out daily" || e.Version != 3 {
		t.Errorf("a write by path made %q v%d", e.Body, e.Version)
	}
}

func TestWriteRefusals(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	other, err := w.s.Write(ctx, "p2", map[string]any{"kind": "fact", "subject": "x", "text": "theirs"})
	if err != nil {
		t.Fatal(err)
	}
	done := w.write(map[string]any{"kind": "fact", "subject": "old", "text": "superseded soon"})
	w.exec(`UPDATE memory_entries SET status = 'superseded' WHERE id = $1`, done["id"])
	fromThread := w.said("coordinator", "always squash")
	cases := []struct {
		name string
		args map[string]any
		code string
		want string
	}{
		{"workspace scope", map[string]any{"scope": "workspace", "kind": "fact", "subject": "x", "text": "y"}, "bad_request", "a project's own"},
		{"another project's entry", map[string]any{"id": other["id"], "text": "mine now"}, "not_found", ""},
		{"an unknown entry", map[string]any{"id": "mem_nope", "text": "x"}, "not_found", ""},
		{"an unknown kind", map[string]any{"kind": "rumour", "subject": "x", "text": "y"}, "bad_request", "kind is one of"},
		{"no subject", map[string]any{"kind": "fact", "text": "y"}, "bad_request", "subject is"},
		{"no text", map[string]any{"kind": "fact", "subject": "x"}, "bad_request", "text is empty"},
		{"a secret", map[string]any{"kind": "fact", "subject": "x", "text": "key AKIAIOSFODNN7EXAMPLE"}, "bad_request", "secret"},
		{"text over the limit", map[string]any{"kind": "fact", "subject": "x", "text": strings.Repeat("é", memoryBodyMax+1)}, "bad_request", "over 600"},
		{"a rule without the person's words", map[string]any{"kind": "rule", "subject": "git", "text": "always squash"}, "bad_request", "need cite"},
		{"a rule citing someone else's message", map[string]any{"kind": "rule", "subject": "git", "text": "always squash", "cite": fromThread}, "bad_request", "need cite"},
		{"due on a fact", map[string]any{"kind": "fact", "subject": "x", "text": "y", "due": "2030-01-01"}, "bad_request", "due is for commitments"},
		{"a due that is no time", map[string]any{"kind": "commitment", "subject": "x", "text": "y", "due": "next week"}, "bad_request", "due:"},
		{"an expiry that is no time", map[string]any{"kind": "fact", "subject": "x", "text": "y", "expires_at": "later"}, "bad_request", "expires_at:"},
		{"done without a commitment", map[string]any{"done": true}, "bad_request", "open commitment"},
		{"an entry that is no longer active", map[string]any{"id": done["id"], "text": "again"}, "bad_request", "entry is superseded"},
	}
	for _, c := range cases {
		_, err := w.s.Write(ctx, "p1", c.args)
		wantCode(t, err, c.code)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want one containing %q", c.name, err, c.want)
		}
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM memory_entries`).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d entries after the refusals (%v), want the two that were there", n, err)
	}
}

func TestARuleNeedsThePersonsOwnMessage(t *testing.T) {
	w := newWorld(t)
	cite := w.said("human", "always squash merges")
	out := w.write(map[string]any{"kind": "rule", "subject": "git", "text": "Always squash merges", "cite": cite})
	if e := w.entry(out["id"].(string)); e.Actor != "human" || e.Trust != "principal" || e.Cite != cite {
		t.Fatalf("rule row = %+v", e)
	}
	_, err := w.s.Supersede(context.Background(), "p1", map[string]any{"id": out["id"], "text": "Never squash"})
	wantCode(t, err, "bad_request")
}

func TestPinnedEntriesAreCapped(t *testing.T) {
	w := newWorld(t)
	for i := range memoryPinnedMax {
		w.exec(`INSERT INTO memory_entries (id, project_id, kind, subject, body, pinned, status, actor, trust) VALUES ($1, 'p1', 'fact', 's', $1, true, 'active', 'coordinator', 'coordinator')`,
			"mem_pin"+string(rune('A'+i)))
	}
	_, err := w.s.Write(context.Background(), "p1", map[string]any{"kind": "fact", "subject": "x", "text": "one more", "pinned": true})
	wantCode(t, err, "bad_request")
	w.write(map[string]any{"id": "mem_pinA", "text": "edited while pinned"})
	w.write(map[string]any{"kind": "fact", "subject": "x", "text": "not pinned"})
}

func TestACommitmentIsDueWakesOnceAndIsMarkedDone(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.loc = time.FixedZone("east", 7*3600)
	out := w.write(map[string]any{"kind": "commitment", "subject": "report", "text": "Send the report", "due": "2020-01-02 09:00"})
	id := out["id"].(string)
	if want := "2020-01-02T02:00:00Z"; out["due"] != want {
		t.Fatalf("due = %v, want %s: a bare time is in your time zone", out["due"], want)
	}
	later := w.write(map[string]any{"kind": "commitment", "subject": "taxes", "text": "File taxes", "due": time.Now().Add(48 * time.Hour).Format(time.RFC3339)})

	w.s.commitmentsDue(ctx)
	w.s.commitmentsDue(ctx)
	wakes := w.h.woke()
	if len(wakes) != 1 || wakes[0].kind != "commitment.due" || wakes[0].id != id || wakes[0].project != "p1" || !strings.HasPrefix(wakes[0].body, "Send the report\n") {
		t.Fatalf("wakes = %+v, want one for the commitment that is due", wakes)
	}

	if brief := w.s.Brief(ctx, "p1", nil, false); !strings.Contains(brief, "## Open commitments") || !strings.Contains(brief, "Send the report") || !strings.Contains(brief, "due Jan 2 09:00 east") {
		t.Errorf("the brief does not show the commitment with its time:\n%s", brief)
	}
	marked := w.write(map[string]any{"id": id, "done": true})
	if marked["status"] != "done" {
		t.Fatalf("done answered %v", marked)
	}
	if brief := w.s.Brief(ctx, "p1", nil, false); strings.Contains(brief, "Send the report") {
		t.Errorf("a kept commitment is still in the brief:\n%s", brief)
	}
	_, err := w.s.Write(ctx, "p1", map[string]any{"id": id, "done": true})
	wantCode(t, err, "bad_request")
	if e := w.entry(later["id"].(string)); e.Status != "active" || e.RemindedAt.Valid {
		t.Errorf("a commitment not yet due was touched: %+v", e)
	}
}

func TestProposalsAreCappedPerRunAndReviewed(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	_, err := w.propose("r1", map[string]any{"kind": "commitment", "subject": "x", "text": "y"})
	wantCode(t, err, "bad_request")
	_, err = w.propose("r1", map[string]any{"subject": "x", "text": "y", "supersedes": "mem_nope"})
	wantCode(t, err, "bad_request")

	var made []string
	for _, text := range []string{"The API is on port 8080", "Tests need Docker", "Use pnpm"} {
		out, err := w.propose("r1", map[string]any{"subject": "dev", "text": text})
		if err != nil {
			t.Fatal(err)
		}
		made = append(made, out["id"].(string))
	}
	_, err = w.propose("r1", map[string]any{"subject": "dev", "text": "a fourth"})
	wantCode(t, err, "bad_request")
	if _, err := w.propose("r2", map[string]any{"subject": "dev", "text": "another run may still propose"}); err != nil {
		t.Errorf("another run was capped by the first: %v", err)
	}
	if e := w.entry(made[0]); e.Status != "proposed" || e.Actor != "thread" || e.Trust != "peer" || e.ThreadID != "t1" || e.Kind != "fact" {
		t.Fatalf("proposal row = %+v", e)
	}
	if got := w.s.TakeProposals("r1"); len(got) != 3 || got[0] != made[0] {
		t.Errorf("TakeProposals = %v, want the three ids", got)
	}
	if got := w.s.TakeProposals("r1"); got != nil {
		t.Errorf("TakeProposals a second time = %v, want them forgotten", got)
	}
	w.s.TakeProposals("r2")

	// Who sees a proposal: the coordinator and the thread that made it.
	mine := store.Thread{ID: "t1", ProjectID: "p1"}
	theirs := store.Thread{ID: "t2", ProjectID: "p1"}
	for name, c := range map[string]struct {
		t    *store.Thread
		want int
	}{"the coordinator": {nil, 4}, "its own thread": {&mine, 4}, "another thread": {&theirs, 0}} {
		out, err := w.s.Search(ctx, "p1", c.t, map[string]any{"query": ""})
		if err != nil || out["count"] != c.want {
			t.Errorf("%s finds %v proposals (%v), want %d", name, out["count"], err, c.want)
		}
	}

	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": made[0], "action": "accept"}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": made[1], "action": "reject"}); err != nil {
		t.Fatal(err)
	}
	merged, err := w.s.Review(ctx, "p1", map[string]any{"id": made[2], "action": "merge", "into": made[0], "text": "The API is on port 8080; use pnpm"})
	if err != nil || merged["id"] != made[0] {
		t.Fatalf("merge = %v, %v", merged, err)
	}
	if a, b, c := w.entry(made[0]), w.entry(made[1]), w.entry(made[2]); a.Status != "active" || a.Body != "The API is on port 8080; use pnpm" || b.Status != "rejected" ||
		c.Status != "superseded" || c.SupersededBy != made[0] {
		t.Errorf("after review: %s %q / %s / %s by %q", a.Status, a.Body, b.Status, c.Status, c.SupersededBy)
	}

	for name, args := range map[string]map[string]any{
		"an entry that is not proposed": {"id": made[0], "action": "accept"},
		"an unknown action":             {"id": "x", "action": "shred"},
		"a merge with nothing to keep":  {"id": "x", "action": "merge"},
	} {
		if args["id"] == "x" {
			out, err := w.propose("r3", map[string]any{"subject": "dev", "text": name})
			if err != nil {
				t.Fatal(err)
			}
			args["id"] = out["id"]
			w.s.TakeProposals("r3")
		}
		_, err := w.s.Review(ctx, "p1", args)
		wantCode(t, err, "bad_request")
	}
	_, err = w.s.Review(ctx, "p2", map[string]any{"id": made[0], "action": "accept"})
	wantCode(t, err, "not_found")
}

func TestAcceptingAProposalRetiresWhatItSupersedesAndRulesWaitForThePerson(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	old := w.write(map[string]any{"kind": "fact", "subject": "port", "text": "The API is on port 3000"})
	out, err := w.propose("r1", map[string]any{"subject": "port", "text": "The API is on port 8080", "supersedes": old["id"]})
	if err != nil {
		t.Fatal(err)
	}
	rule, err := w.propose("r1", map[string]any{"kind": "rule", "subject": "git", "text": "Never force push"})
	if err != nil {
		t.Fatal(err)
	}
	w.s.TakeProposals("r1")
	if _, err := w.s.Review(ctx, "p1", map[string]any{"id": out["id"], "action": "accept"}); err != nil {
		t.Fatal(err)
	}
	if e := w.entry(old["id"].(string)); e.Status != "superseded" || e.SupersededBy != out["id"] {
		t.Errorf("the replaced entry is %s by %q", e.Status, e.SupersededBy)
	}
	_, err = w.s.Review(ctx, "p1", map[string]any{"id": rule["id"], "action": "accept"})
	wantCode(t, err, "bad_request")
	if e := w.entry(rule["id"].(string)); e.Status != "proposed" {
		t.Errorf("a proposed rule became %s without the person", e.Status)
	}

	got, err := w.s.Get(ctx, "p1", nil, map[string]any{"id": out["id"]})
	if err != nil {
		t.Fatal(err)
	}
	if chain, _ := got["replaced"].([]map[string]any); len(chain) != 1 || chain[0]["text"] != "The API is on port 3000" {
		t.Errorf("replaced = %v", got["replaced"])
	}
	if out, _ := w.s.Search(ctx, "p1", nil, map[string]any{"query": "port api"}); out["count"] != 1 {
		t.Errorf("a search finds %v entries, want only the current one", out["count"])
	}
	if out, _ := w.s.Search(ctx, "p1", nil, map[string]any{"query": "PORT", "include_history": true, "kinds": []any{"fact"}}); out["count"] != 2 {
		t.Errorf("a search with history finds %v entries, want 2", out["count"])
	}
}

func TestSupersedeKeepsTheOldEntryForHistory(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	old := w.write(map[string]any{"kind": "decision", "subject": "db", "text": "We use MySQL", "pinned": true})
	out, err := w.s.Supersede(ctx, "p1", map[string]any{"id": old["id"], "text": " We use Postgres ", "reason": "migrated"})
	if err != nil {
		t.Fatal(err)
	}
	e, o := w.entry(out["id"].(string)), w.entry(old["id"].(string))
	if e.Body != "We use Postgres" || e.Kind != "decision" || e.Subject != "db" || !e.Pinned || e.Supersedes != o.ID || e.Cite != "migrated" {
		t.Errorf("new entry = %+v", e)
	}
	if o.Status != "superseded" || o.SupersededBy != e.ID || o.Body != "We use MySQL" {
		t.Errorf("old entry = %+v", o)
	}
	_, err = w.s.Supersede(ctx, "p1", map[string]any{"id": old["id"], "text": "again"})
	wantCode(t, err, "bad_request")
	_, err = w.s.Supersede(ctx, "p2", map[string]any{"id": out["id"], "text": "from another project"})
	wantCode(t, err, "not_found")
	_, err = w.s.Supersede(ctx, "p1", map[string]any{"id": out["id"], "text": "  "})
	wantCode(t, err, "bad_request")
}
