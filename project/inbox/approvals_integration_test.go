//go:build integration

package inbox

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/app/project/policy"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

var ada = who.Identity{UserID: "u1", Name: "Ada"}

func TestAskAllowsWhatPolicyAllowsWithoutACard(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	d, err := k.s.Ask(context.Background(), k.mach, &pb.ApprovalAsk{Run: k.run.ID, Approval: &pb.Approval{Action: "shell", Detail: "ls -la"}})
	if err != nil || d.Decision != "allow" {
		t.Fatalf("Ask = %v, %v, want allow", d, err)
	}
	if rows, _ := k.q.PendingApprovals(context.Background()); len(rows) != 0 {
		t.Errorf("an allowed step left %d cards", len(rows))
	}
	if a := k.h.called("audit"); len(a) != 1 || a[0].b != "approval.allow" {
		t.Errorf("audit = %+v", a)
	}
}

func TestAskNetworkCleansTheHostAndNotesTheFirstContact(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	for range 2 {
		d, err := k.s.Ask(context.Background(), k.mach, &pb.ApprovalAsk{Run: k.run.ID, Approval: &pb.Approval{Action: "network", Detail: "Example.COM:443"}})
		if err != nil || d.Decision != "allow" {
			t.Fatalf("Ask = %v, %v, want allow", d, err)
		}
	}
	evs := k.h.on(eventlog.ThreadStream(k.th.ID))
	if len(evs) != 1 || evs[0].GetQuietLine().GetText() != "Reached example.com" {
		t.Errorf("thread lines = %v, want one first contact with example.com", evs)
	}
}

func TestAskDeniesWhatPolicyBlocks(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	k.h.settings = &pb.Settings{Network: &pb.NetworkSettings{Blocked: []string{"Evil.example"}}}
	cases := []struct {
		ap   *pb.Approval
		want string
	}{
		{&pb.Approval{Action: "network", Detail: "evil.example:443"}, "evil.example is blocked in Settings > Network"},
		{&pb.Approval{Action: "network", Detail: "169.254.169.254"}, "169.254.169.254 is blocked in Settings > Network"},
		{&pb.Approval{Action: "shell", Detail: "rm -rf /"}, "Blocked by policy: this action is never allowed"},
	}
	for _, c := range cases {
		d, err := k.s.Ask(context.Background(), k.mach, &pb.ApprovalAsk{Run: k.run.ID, Approval: c.ap})
		if err != nil || d.Decision != "deny" || d.Reason != c.want {
			t.Errorf("%s: Ask = %v, %v, want deny %q", c.ap.Detail, d, err, c.want)
		}
	}
	if rows, _ := k.q.PendingApprovals(context.Background()); len(rows) != 0 {
		t.Errorf("a blocked step left %d cards", len(rows))
	}
}

func TestAskRefusals(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	if _, err := k.s.Ask(ctx, k.mach, &pb.ApprovalAsk{Run: k.run.ID}); err == nil {
		t.Error("an ask with no approval was accepted")
	} else {
		wantCode(t, err, "bad_request")
	}
	k.h.runErr = wire.Errf("forbidden", "not your run")
	_, err := k.s.Ask(ctx, k.mach, &pb.ApprovalAsk{Run: "run_x", Approval: &pb.Approval{Action: "shell", Detail: "ls"}})
	wantCode(t, err, "forbidden")
	k.h.runErr, k.h.run = nil, store.Run{ID: "run_gone", ThreadID: "thr_gone"}
	if _, err := k.s.Ask(ctx, k.mach, &pb.ApprovalAsk{Run: "run_gone", Approval: &pb.Approval{Action: "shell", Detail: "ls"}}); err == nil {
		t.Error("an ask for a thread that is gone was accepted")
	}
}

func TestAskPutsACardAndWaitsForTheInbox(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	ch := k.askAsync(&pb.Approval{Action: "shell", Detail: "npm publish --tag next", Cwd: "/work/thr_1/pkg"})
	ap := k.pending(t)[0]
	if ap.Env != "dev" || ap.Machine != "m1" || ap.Harness != "claude" || ap.Project != "p1" || ap.ProjectName != "Shop" || ap.Thread != "thr_1" ||
		ap.ThreadTitle != "Ship it" || ap.Status != "pending" || ap.Count != 1 || ap.Risk != "medium" || ap.Question == "" {
		t.Errorf("card = %v", ap)
	}
	if ttl := time.Duration(ap.ExpiresMs-ap.CreatedMs) * time.Millisecond; ttl != time.Minute {
		t.Errorf("card lives %s, want the configured minute", ttl)
	}
	row := k.approval(t, ap.Id)
	if row.Pattern != "dev|shell|npm publish*" || row.RunID.String != "run_1" || row.ThreadID.String != "thr_1" || row.ProjectID.String != "p1" || row.Status != "pending" {
		t.Errorf("row = %+v", row)
	}
	eventually(t, "the confirmation question", func() bool { _, err := k.q.GetQuestion(ctx, ap.Question); return err == nil })
	qrow, q := k.question(t, ap.Question)
	if qrow.Source != "policy" || qrow.ApprovalID.String != ap.Id || q.State != "open" || len(q.Items) != 1 || q.Items[0].Options[0].Label != "Allow" {
		t.Errorf("confirmation = %+v %v", qrow, q)
	}
	eventually(t, "the thread to need you", func() bool { return k.threadState(t) == "needs_you" })

	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: ap.Id, Decision: "allow", Scope: "once"}); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if d := decision(t, ch); d.Decision != "allow" {
		t.Errorf("the run was told %v, want allow", d)
	}
	row = k.approval(t, ap.Id)
	if row.Status != "allowed" || row.DecidedBy.String != "u1" || !row.DecidedAt.Valid {
		t.Errorf("decided row = %+v", row)
	}
	if _, q := k.question(t, ap.Question); q.State != "answered" || q.AnsweredBy != "Ada" || len(q.Answers) != 1 || q.Answers[0].Chosen[0] != 0 {
		t.Errorf("the confirmation did not fold as allowed: %v", q)
	}
	if got := k.threadState(t); got != "working" {
		t.Errorf("thread state = %s, want working again", got)
	}
	for _, stream := range []string{eventlog.InboxStream, eventlog.ThreadStream("thr_1"), eventlog.ChatStream("p1")} {
		var resolved *pb.Approval
		for _, ev := range k.h.on(stream) {
			if ev.Kind == "approval.resolved" {
				resolved = ev.GetApprovalResolved().GetApproval()
			}
		}
		if resolved.GetStatus() != "allowed" || resolved.GetDecidedBy() != "Ada" {
			t.Errorf("%s: resolved = %v", stream, resolved)
		}
	}
	if len(k.h.savedRules(t)) != 0 {
		t.Errorf("a once-only approval saved a rule")
	}
}

func TestResolveDenyTellsTheRunWhy(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ch := k.askAsync(&pb.Approval{Action: "shell", Detail: "npm publish"})
	ap := k.pending(t)[0]
	if err := k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: ap.Id, Decision: "deny"}); err != nil {
		t.Fatal(err)
	}
	if d := decision(t, ch); d.Decision != "deny" || d.Reason != "Denied in the Inbox" {
		t.Errorf("decision = %v", d)
	}
	if row := k.approval(t, ap.Id); row.Status != "denied" {
		t.Errorf("status = %s", row.Status)
	}
	err := k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: ap.Id, Decision: "allow"})
	wantCode(t, err, "conflict")
	if row := k.approval(t, ap.Id); row.Status != "denied" {
		t.Errorf("a second decision changed the first: %s", row.Status)
	}
}

func TestResolveAnUnknownApprovalIsNotFound(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	wantCode(t, k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: "ap_none", Decision: "allow"}), "not_found")
}

func TestIdenticalRequestsShareOneCard(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	first := k.askAsync(&pb.Approval{Action: "shell", Detail: "npm publish"})
	ap := k.pending(t)[0]
	second := k.askAsync(&pb.Approval{Action: "shell", Detail: "npm publish --dry-run"})
	eventually(t, "the card to count two", func() bool { return k.pending(t)[0].Count == 2 })
	if err := k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: ap.Id, Decision: "allow"}); err != nil {
		t.Fatal(err)
	}
	if a, b := decision(t, first), decision(t, second); a.Decision != "allow" || b.Decision != "allow" {
		t.Errorf("decisions = %v, %v, want both allowed", a, b)
	}
}

func TestAScheduledRunIsRefusedInsteadOfAsked(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	if err := k.q.PutSchedule(ctx, store.PutScheduleParams{ID: "sch_1", ProjectID: "p1", Body: []byte("{}"), State: "active"}); err != nil {
		t.Fatal(err)
	}
	sr, err := k.q.AddScheduleRun(ctx, store.AddScheduleRunParams{ID: "sr_1", ScheduleID: "sch_1", ForAt: pgval.Tsz(time.Now()), State: "running", Attempt: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := k.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: sr.ID, State: "running", ThreadID: pgval.PText("thr_1")}); err != nil {
		t.Fatal(err)
	}
	d, err := k.s.Ask(ctx, k.mach, &pb.ApprovalAsk{Run: k.run.ID, Approval: &pb.Approval{Action: "shell", Detail: "npm publish"}})
	if err != nil || d.Decision != "deny" || !strings.Contains(d.Reason, "a scheduled run does not ask") {
		t.Fatalf("Ask = %v, %v", d, err)
	}
	if rows, _ := k.q.PendingApprovals(ctx); len(rows) != 0 {
		t.Errorf("a scheduled run left %d cards", len(rows))
	}
}

func TestResolveAlwaysSavesARuleExceptOnTheShortList(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	far := time.Now().Add(time.Hour)
	k.card(t, &pb.Approval{Id: "ap_make", Project: "p1", Env: "dev", Action: "shell", Detail: "make build"}, "dev|shell|make build*", far)
	k.card(t, &pb.Approval{Id: "ap_edit", Project: "p1", Env: "dev", Action: "shell", Detail: "go test ./..."}, "dev|shell|go test*", far)
	k.card(t, &pb.Approval{Id: "ap_pub", Project: "p1", Env: "dev", Action: "shell", Detail: "npm publish"}, "dev|shell|npm publish*", far)
	k.card(t, &pb.Approval{Id: "ap_secret", Project: "p1", Env: "dev", Action: "secret", Detail: "API_KEY"}, "dev|secret|API_KEY", far)
	k.card(t, &pb.Approval{Id: "ap_odd", Project: "p1", Env: "dev", Action: "shell", Detail: "x"}, "no-bars", far)

	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_make", Decision: "allow", Scope: "always"}); err != nil {
		t.Fatal(err)
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_edit", Decision: "allow", Scope: "always", Rule: &pb.RuleInfo{Pattern: " go * ", Env: "staging", Harness: "codex", ExpiresMs: 99}}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ap_pub", "ap_secret", "ap_odd"} {
		if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: id, Decision: "allow", Scope: "always"}); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	rules := k.h.savedRules(t)
	if len(rules) != 2 {
		t.Fatalf("saved %d rules, want 2 (publishing, secrets and odd patterns save none): %+v", len(rules), rules)
	}
	a, b := rules[0], rules[1]
	if a.Effect != policy.Allow || a.Project != "p1" || a.Cmd != "make build*" || a.Env[0] != "dev" || a.Action[0] != "shell" || a.CreatedBy != "Ada" || !strings.HasPrefix(a.ID, "rule") {
		t.Errorf("first rule = %+v", a)
	}
	if b.Cmd != "go *" || b.Env[0] != "staging" || b.Harness[0] != "codex" || b.ExpiresMs != 99 {
		t.Errorf("second rule = %+v, want what the person chose", b)
	}
}

func TestResolveDenyAlwaysSavesNoRule(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	k.card(t, &pb.Approval{Id: "ap_1", Project: "p1", Env: "dev", Action: "shell", Detail: "make build"}, "dev|shell|make build*", time.Now().Add(time.Hour))
	if err := k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: "ap_1", Decision: "deny", Scope: "always"}); err != nil {
		t.Fatal(err)
	}
	if n := len(k.h.savedRules(t)); n != 0 {
		t.Errorf("a denial saved %d rules", n)
	}
}

func TestResolveProductionNeedsThePasskey(t *testing.T) {
	t.Parallel()
	far := time.Now().Add(time.Hour)
	cases := []struct {
		name     string
		auth     stepUp
		with     string
		ap       *pb.Approval
		decision string
		code     string
	}{
		{"allow without the passkey", false, "", &pb.Approval{Env: "prod", Action: "shell", Detail: "make deploy"}, "allow", "forbidden"},
		{"allow with the passkey", true, "", &pb.Approval{Env: "prod", Action: "shell", Detail: "make deploy"}, "allow", ""},
		{"allow by holding, when Settings say hold", false, "hold", &pb.Approval{Env: "prod", Action: "shell", Detail: "make deploy"}, "allow", ""},
		{"a production write needs it even with hold", false, "hold", &pb.Approval{Env: "prod", Action: "capability", Detail: "db.migrate", Write: true}, "allow", "forbidden"},
		{"deny needs no passkey", false, "", &pb.Approval{Env: "prod", Action: "shell", Detail: "make deploy"}, "deny", ""},
		{"a peer message needs no passkey", false, "", &pb.Approval{Env: "prod", Action: "peer_message", Detail: "hello"}, "allow", ""},
		{"dev needs no passkey", false, "", &pb.Approval{Env: "dev", Action: "shell", Detail: "make deploy"}, "allow", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			k := newStack(t, "prod", c.auth, Config{})
			k.h.settings = &pb.Settings{ApproveProdWith: c.with}
			c.ap.Id = "ap_1"
			k.card(t, c.ap, c.ap.Env+"|"+c.ap.Action+"|"+c.ap.Detail, far)
			err := k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: "ap_1", Decision: c.decision})
			if c.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				if got := k.approval(t, "ap_1").Status; got == "pending" {
					t.Errorf("status = %s after a decision", got)
				}
				return
			}
			wantCode(t, err, c.code)
			if got := k.approval(t, "ap_1").Status; got != "pending" {
				t.Errorf("a refused decision left the card %s", got)
			}
		})
	}
}

func TestResolveNeverAllowsWhatIsAlwaysBlockedOrAWriteForGood(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", true, Config{})
	ctx := context.Background()
	far := time.Now().Add(time.Hour)
	k.card(t, &pb.Approval{Id: "ap_rm", Env: "dev", Action: "shell", Detail: "rm -rf /"}, "dev|shell|rm -rf*", far)
	k.card(t, &pb.Approval{Id: "ap_force", Env: "dev", Action: "push", Detail: "git push --force origin main"}, "dev|push|x", far)
	k.card(t, &pb.Approval{Id: "ap_write", Env: "dev", Action: "capability", Detail: "db.migrate", Write: true}, "dev|capability|db.migrate", far)
	for _, id := range []string{"ap_rm", "ap_force"} {
		wantCode(t, k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: id, Decision: "allow"}), "forbidden")
	}
	wantCode(t, k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_write", Decision: "allow", Scope: "always"}), "forbidden")
	for _, id := range []string{"ap_rm", "ap_force", "ap_write"} {
		if got := k.approval(t, id).Status; got != "pending" {
			t.Errorf("%s is %s, want still pending", id, got)
		}
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_rm", Decision: "deny"}); err != nil {
		t.Errorf("denying a blocked step refused: %v", err)
	}
}

func TestResolveFollowsUpByKindOfCard(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	far := time.Now().Add(time.Hour)
	k.card(t, &pb.Approval{Id: "ap_peer", Env: "dev", Action: "peer_message", Detail: "hi"}, "peer|x", far)
	k.card(t, &pb.Approval{Id: "ap_push", Env: "dev", Action: "push_branch", Detail: "feature"}, "push|x", far)
	k.card(t, &pb.Approval{Id: "ap_sched", Env: "dev", Action: "schedule", Detail: "Nightly"}, "schedule:sch_9", far)
	k.card(t, &pb.Approval{Id: "ap_pair", Env: "dev", Action: "pair", Machine: "m1"}, "pair|m1", far)
	k.card(t, &pb.Approval{Id: "ap_pair2", Env: "dev", Action: "pair", Machine: "m2"}, "pair|m2", far)
	for id, decision := range map[string]string{"ap_peer": "allow", "ap_push": "deny", "ap_sched": "allow", "ap_pair": "allow", "ap_pair2": "deny"} {
		if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: id, Decision: decision, Scope: "always"}); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	if c := k.h.called("peer_decided"); len(c) != 1 || c[0] != (call{"peer_decided", "ap_peer", "yes", "always"}) {
		t.Errorf("peer follow-up = %+v", c)
	}
	if c := k.h.called("push_decided"); len(c) != 1 || c[0] != (call{"push_decided", "ap_push", "no", ""}) {
		t.Errorf("push follow-up = %+v", c)
	}
	if c := k.h.called("schedule_decided"); len(c) != 1 || c[0] != (call{"schedule_decided", "schedule:sch_9", "allowed", "Ada"}) {
		t.Errorf("schedule follow-up = %+v", c)
	}
	got := map[string]string{}
	for _, c := range k.h.called("decide_machine") {
		got[c.a] = c.b
	}
	if got["m1"] != "approve" || got["m2"] != "revoke" || len(got) != 2 {
		t.Errorf("machine decisions = %v", got)
	}
	if n := len(k.h.savedRules(t)); n != 0 {
		t.Errorf("peer and push cards saved %d rules", n)
	}
}

func TestExpireDeniesWhatNobodyAnswered(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	k.card(t, &pb.Approval{Id: "ap_old", Project: "p1", Thread: "thr_1", Env: "dev", Action: "shell", Detail: "npm publish", Question: "q_old"}, "dev|shell|npm publish*", time.Now().Add(-time.Second))
	k.card(t, &pb.Approval{Id: "ap_new", Env: "dev", Action: "shell", Detail: "x"}, "dev|shell|x*", time.Now().Add(time.Hour))
	if _, err := k.s.AskQuestion(ctx, &pb.Question{Id: "q_old", Project: "p1", Thread: "thr_1", From: "policy"}, "run_1", "ap_old"); err != nil {
		t.Fatal(err)
	}
	k.h.setState("thr_1", "needs_you")
	ch := k.s.waiter("ap_old")
	k.s.Expire(ctx)
	if got := k.approval(t, "ap_old").Status; got != "expired" {
		t.Errorf("old card is %s, want expired", got)
	}
	if got := k.approval(t, "ap_new").Status; got != "pending" {
		t.Errorf("a card with time left is %s", got)
	}
	select {
	case d := <-ch:
		if d.Decision != "deny" || d.Reason != "No answer in time, so it was denied" {
			t.Errorf("the run was told %v", d)
		}
	default:
		t.Error("the waiting run was told nothing")
	}
	if _, q := k.question(t, "q_old"); q.State != "closed" {
		t.Errorf("the confirmation is %s, want closed", q.State)
	}
	if got := k.threadState(t); got != "working" {
		t.Errorf("thread state = %s, want working", got)
	}
}

func TestRequestPairThenClearPairing(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	m, err := k.q.GetMachine(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	k.s.RequestPair(ctx, m)
	ap := k.pending(t)[0]
	if ap.Action != "pair" || ap.Machine != "m1" || ap.Detail != "laptop (linux, worker)" || ap.ExpiresMs-ap.CreatedMs != (15*time.Minute).Milliseconds() {
		t.Errorf("pairing card = %v", ap)
	}
	if row := k.approval(t, ap.Id); row.Pattern != "pair|m1" || row.ThreadID.Valid {
		t.Errorf("row = %+v", row)
	}
	if evs := k.h.on(eventlog.FleetStream); len(evs) != 1 || evs[0].GetComputer().GetMachine().GetId() != "m1" {
		t.Errorf("fleet events = %v", evs)
	}
	k.s.ClearPairing(ctx, "m_other", "approved")
	if got := k.approval(t, ap.Id).Status; got != "pending" {
		t.Errorf("another computer's decision made the card %s", got)
	}
	k.s.ClearPairing(ctx, "m1", "revoked")
	if got := k.approval(t, ap.Id).Status; got != "denied" {
		t.Errorf("card is %s, want denied", got)
	}
	if len(k.h.called("decide_machine")) != 0 {
		t.Errorf("clearing the card decided the computer again")
	}
}

func TestApprovedInThreadCountsOnlyAllowedCardsOfThatThread(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	far := time.Now().Add(time.Hour)
	k.card(t, &pb.Approval{Id: "ap_1", Thread: "thr_1", Env: "dev", Action: "shell", Detail: "make"}, "dev|shell|make*", far)
	if k.s.ApprovedInThread(ctx, "thr_1", "dev|shell|make*") {
		t.Error("a pending card counts as approved")
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_1", Decision: "allow"}); err != nil {
		t.Fatal(err)
	}
	if !k.s.ApprovedInThread(ctx, "thr_1", "dev|shell|make*") {
		t.Error("an allowed card does not count")
	}
	if k.s.ApprovedInThread(ctx, "thr_2", "dev|shell|make*") || k.s.ApprovedInThread(ctx, "thr_1", "dev|shell|go*") {
		t.Error("another thread or pattern counts")
	}
}

func TestRulesAreDefaultsThenSavedThenTheAgents(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	saved, _ := json.Marshal([]policy.Rule{{Effect: policy.Allow, ID: "rule_saved", Cmd: "make *"}})
	if err := k.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: saved}); err != nil {
		t.Fatal(err)
	}
	k.h.rules = []policy.Rule{{Effect: policy.Allow, ID: "rule_agent"}}
	ids := func() string {
		var out []string
		for _, r := range k.s.Rules(ctx) {
			if r.ID != "" {
				out = append(out, r.ID)
			}
		}
		return strings.Join(out, ",")
	}
	if got := ids(); got != "rule_saved,rule_agent" {
		t.Errorf("rules = %s, want the saved one then the agent's", got)
	}
	k.h.mu.Lock()
	k.h.settings = &pb.Settings{EnvDefaults: map[string]string{"dev": "ask_every"}}
	k.h.mu.Unlock()
	if got := ids(); got != "rule_saved" {
		t.Errorf("with Dev on ask every step rules = %s, want no agent allowances", got)
	}
}
