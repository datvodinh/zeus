//go:build integration

package credentials

import (
	"slices"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

func titles(c *pb.CredentialInfo) []string {
	var out []string
	for _, u := range c.GetAllowed() {
		out = append(out, u.Thread+u.Schedule+" "+u.Title)
	}
	slices.Sort(out)
	return out
}

func TestAConnectionListsTheThreadsAndSchedulesItIsAllowedIn(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("stripe", "STRIPE_API_KEY", "sk_test_1"))
	k.set(t, conn("sentry", "SENTRY_TOKEN", "tok_1"))
	thread := seam.ConnectionAt{Project: "p1", ProjectName: "Billing web", Thread: "t1", Title: "Fix refund rounding"}
	k.s.Allow(t.Context(), thread, "stripe")
	k.s.Allow(t.Context(), thread, "stripe")
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Schedule: "s1", Title: "Weekly payout report"}, "stripe")
	// Neither a thread nor a schedule, or both: nothing is noted.
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1"}, "stripe")
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Thread: "t9", Schedule: "s9"}, "stripe")

	c := k.one(t, "connection", "stripe")
	if got, want := titles(c), []string{"s1 Weekly payout report", "t1 Fix refund rounding"}; !slices.Equal(got, want) {
		t.Fatalf("allowed = %v, want %v", got, want)
	}
	for _, u := range c.Allowed {
		if u.Thread == "t1" && (u.ProjectName != "Billing web" || u.Running || u.SinceMs == 0) {
			t.Fatalf("the thread's use = %v: named, not running, with its time", u)
		}
	}
	if got := titles(k.one(t, "connection", "sentry")); len(got) != 0 {
		t.Fatalf("a connection no thread asked for is allowed in %v", got)
	}

	k.s.Release(t.Context(), seam.ConnectionAt{Project: "p1", Thread: "t1"})
	if got, want := titles(k.one(t, "connection", "stripe")), []string{"s1 Weekly payout report"}; !slices.Equal(got, want) {
		t.Fatalf("after the thread resolved, allowed = %v, want %v", got, want)
	}
}

func TestAThreadIsRunningWhileARunItsComputerHasGoingOnHoldsTheConnection(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("stripe", "STRIPE_API_KEY", "sk_test_1"))
	d := k.machine(t)
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Thread: "t1", Title: "Fix"}, "stripe")
	r := run("r1", "m1", "claude-code")
	r.ThreadID = "t1"
	k.s.LeaseSecrets(t.Context(), d, r, "Fix", []string{"stripe"}, &pb.Lease{})
	running := func() bool { return k.one(t, "connection", "stripe").Allowed[0].Running }

	// The run's computer cannot be reached: not running.
	if running() {
		t.Fatal("running though the run's computer did not answer")
	}
	k.h.mu.Lock()
	k.h.runs["r1"] = r
	k.h.mu.Unlock()
	if !running() {
		t.Fatal("not running while its run holds the connection")
	}
	k.h.mu.Lock()
	r.State = "finished"
	k.h.runs["r1"] = r
	k.h.mu.Unlock()
	if running() {
		t.Fatal("running after its run finished, within the lease's hour")
	}
}

func TestRevokeInAThreadAsksItsComputerAndEndsItsLeaseOnly(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("stripe", "STRIPE_API_KEY", "sk_test_1"))
	d := k.machine(t)
	for _, th := range []string{"t1", "t2"} {
		k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Thread: th, Title: th}, "stripe")
		r := run("r-"+th, "m1", "codex")
		r.ThreadID = th
		k.s.LeaseSecrets(t.Context(), d, r, th, []string{"stripe"}, &pb.Lease{})
	}
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Schedule: "s1", Title: "nightly"}, "stripe")

	if err := k.s.Disallow(t.Context(), k.me, &pb.CredentialDisallow{Name: "stripe", Thread: "t1"}); err != nil {
		t.Fatalf("Disallow: %v", err)
	}
	if got, want := titles(k.one(t, "connection", "stripe")), []string{"s1 nightly", "t2 t2"}; !slices.Equal(got, want) {
		t.Fatalf("allowed = %v, want %v", got, want)
	}
	leases := k.one(t, "connection", "stripe").Leases
	if len(leases) != 1 || leases[0].Run != "r-t2" {
		t.Fatalf("live leases = %v, want only t2's", leases)
	}

	// Everywhere: every thread loses it, the schedule keeps it.
	if err := k.s.Disallow(t.Context(), k.me, &pb.CredentialDisallow{Name: "stripe"}); err != nil {
		t.Fatalf("Disallow everywhere: %v", err)
	}
	if got, want := titles(k.one(t, "connection", "stripe")), []string{"s1 nightly"}; !slices.Equal(got, want) {
		t.Fatalf("allowed = %v, want %v", got, want)
	}
	k.h.mu.Lock()
	defer k.h.mu.Unlock()
	if want := []string{"t1|stripe", "t2|stripe"}; !slices.Equal(k.h.disallowed, want) {
		t.Fatalf("asked the computers to disallow %v, want %v", k.h.disallowed, want)
	}
}

func TestRevokeInAThreadTheBrokerNeverHeardOfStillAsksItsComputer(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("stripe", "STRIPE_API_KEY", "sk_test_1"))
	if err := k.s.Disallow(t.Context(), k.me, &pb.CredentialDisallow{Name: "stripe", Thread: "t7"}); err != nil {
		t.Fatalf("Disallow: %v", err)
	}
	if err := k.s.Disallow(t.Context(), k.me, &pb.CredentialDisallow{}); err == nil {
		t.Fatal("a revoke that names no connection was taken")
	}
	k.h.mu.Lock()
	defer k.h.mu.Unlock()
	if !slices.Equal(k.h.disallowed, []string{"t7|stripe"}) {
		t.Fatalf("disallowed = %v", k.h.disallowed)
	}
}

func TestDeleteConnectionTakesItFromEveryThreadAndSchedule(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("stripe", "STRIPE_API_KEY", "sk_test_1"))
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Thread: "t1"}, "stripe")
	k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p2", Schedule: "s1"}, "stripe")
	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "connection", Name: "stripe", Delete: true}); err != nil {
		t.Fatalf("Revoke with delete: %v", err)
	}
	if c := k.one(t, "connection", "stripe"); c != nil {
		t.Fatalf("still listed: %v", c)
	}
	if n, _ := store.New(k.pool).ListConnectionUses(t.Context()); len(n) != 0 {
		t.Fatalf("uses left: %v", n)
	}
	k.h.mu.Lock()
	defer k.h.mu.Unlock()
	if !slices.Equal(k.h.disallowed, []string{"t1|stripe"}) || !slices.Equal(k.h.dropped, []string{"p2|stripe"}) {
		t.Fatalf("disallowed %v, dropped %v", k.h.disallowed, k.h.dropped)
	}
}
