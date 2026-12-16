//go:build integration

package inbox

import (
	"context"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// single-writer D4: changes on the branch the project did not make are one card; allowed they are kept, denied or
// unanswered they are put back, and never for good.
func TestARepositoryChangeIsOneCardAPersonDecides(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	one, err := k.s.RepositoryChange(ctx, "p1", []string{".zeus/memory/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	two, err := k.s.RepositoryChange(ctx, "p1", []string{".zeus/policy.yaml", ".zeus/schedules/x.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	pending, err := k.s.Pending(ctx)
	if err != nil || len(pending) != 2 {
		t.Fatalf("pending = %d, %v; want two cards", len(pending), err)
	}
	cards := map[string]*pb.Approval{}
	for _, ap := range pending {
		cards[ap.Id] = ap
	}
	if a := cards[one]; a == nil || a.Action != "repository_change" || a.Detail != "A commit on zeus/integration changed .zeus/memory/a.md" || a.Project != "p1" {
		t.Fatalf("first card = %+v", a)
	}
	if b := cards[two]; b == nil || !strings.Contains(b.Detail, "changed 2 files of .zeus/: .zeus/policy.yaml, .zeus/schedules/x.yaml") {
		t.Fatalf("second card = %+v", b)
	}
	if b := cards[two]; b.ExpiresMs-b.CreatedMs != CardWait.Milliseconds() {
		t.Errorf("the card waits %d ms, want %v", b.ExpiresMs-b.CreatedMs, CardWait)
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: one, Decision: "allow", Scope: "always"}); err != nil {
		t.Fatal(err)
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: two, Decision: "deny"}); err != nil {
		t.Fatal(err)
	}
	got := k.h.called("repository_decided")
	if len(got) != 2 || got[0] != (call{"repository_decided", one, "true", "Ada"}) || got[1] != (call{"repository_decided", two, "false", "Ada"}) {
		t.Errorf("follow-ups = %+v", got)
	}
	if n := len(k.h.savedRules(t)); n != 0 {
		t.Errorf("allowing a repository change for good saved %d rules", n)
	}
	three, err := k.s.RepositoryChange(ctx, "p1", []string{".zeus/instructions.md"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.pool.Exec(ctx, `UPDATE approvals SET expires_at = now() - interval '1 second' WHERE id = $1`, three); err != nil {
		t.Fatal(err)
	}
	k.s.Expire(ctx)
	if got := k.h.called("repository_decided"); len(got) != 3 || got[2] != (call{"repository_decided", three, "false", ""}) {
		t.Errorf("an unanswered card was not put back: %+v", got)
	}
}

// single-writer D3: a schedule waiting for a person has one card, and it always says what the schedule runs now.
func TestAScheduleCardSaysWhatItRunsNow(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	sc := &pb.Schedule{Id: "sch_1", Project: "p1"}
	report, deploy := `Schedule "Report", Every 1h: runs "make report" (sandbox)`, `Schedule "Report", Every 1h: runs "make deploy" (host)`
	for _, asking := range []string{report, report, deploy} {
		if err := k.s.ScheduleChange(ctx, sc, asking); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := k.q.PendingByPattern(ctx, "schedule:sch_1")
	if err != nil || len(rows) != 1 {
		t.Fatalf("pending cards = %d, %v; want one", len(rows), err)
	}
	ap := &pb.Approval{}
	_ = jsonIn.Unmarshal(rows[0].Body, ap)
	if ap.Action != "schedule" || ap.Detail != deploy {
		t.Errorf("card = %+v", ap)
	}
	var older string
	if err := k.pool.QueryRow(ctx, `SELECT status FROM approvals WHERE pattern = 'schedule:sch_1' AND id <> $1`, rows[0].ID).Scan(&older); err != nil || older != "expired" {
		t.Errorf("the older card is %q, %v", older, err)
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: ap.Id, Decision: "allow", Scope: "always"}); err != nil {
		t.Fatal(err)
	}
	if got := k.h.called("schedule_decided"); len(got) != 1 || got[0] != (call{"schedule_decided", "schedule:sch_1", "allowed", "Ada|" + deploy}) {
		t.Errorf("follow-ups = %+v; a card taken away decides nothing, the one allowed says what it allowed", got)
	}
	if n := len(k.h.savedRules(t)); n != 0 {
		t.Errorf("allowing a schedule for good saved %d rules", n)
	}
	if err := k.s.ScheduleChange(ctx, sc, report); err != nil {
		t.Fatal(err)
	}
	if err := k.s.ScheduleChange(ctx, sc, ""); err != nil {
		t.Fatal(err)
	}
	if rows, err := k.q.PendingByPattern(ctx, "schedule:sch_1"); err != nil || len(rows) != 0 {
		t.Errorf("an empty ask left %d cards, %v", len(rows), err)
	}
}
