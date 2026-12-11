//go:build integration

package standby

import (
	"log/slog"
	"testing"
	"time"

	"example.com/app/broker/internal/gateway/homes/clock"
	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
)

// newStandbyAfter is newStandby whose standby takes a project over once its computer was away for after.
func newStandbyAfter(t *testing.T, after time.Duration) (*Service, *homestest.Fleet, *opened) {
	t.Helper()
	fl := homestest.New(dbtest.Pool(t))
	c, err := clock.Start(t.Context(), fl.Pool)
	if err != nil {
		t.Fatalf("clock: %v", err)
	}
	c.Started = time.Now().Add(-time.Hour)
	o := &opened{}
	return New(fl.Homes, c, 0, after, fl.Online.Is, o.open, slog.New(slog.DiscardHandler)), fl, o
}

// heard writes down that the broker last heard a computer ago, as its heartbeats do.
func heard(t *testing.T, fl *homestest.Fleet, machine string, ago time.Duration) {
	t.Helper()
	if _, err := fl.Pool.Exec(t.Context(), `INSERT INTO machines (id, name, role, public_key, status, last_seen)
		VALUES ($1, $1, 'code', $3, 'active', now() - make_interval(secs => $2))
		ON CONFLICT (id) DO UPDATE SET last_seen = EXCLUDED.last_seen`, machine, ago.Seconds(), []byte(machine)); err != nil {
		t.Fatalf("heard %s: %v", machine, err)
	}
}

// In the first minute after a broker starts no project of a computer last heard before the start is taken over; a
// computer that reconnects in that minute keeps its project, and one that does not is taken once it is over. A
// computer heard since the start that leaves is not waited for.
func TestNoTakeoverWhileComputersReconnect(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, 20*time.Second)
	s.clock.Started, s.clock.Before = time.Now().Add(-30*time.Second), time.Now().Add(-31*time.Second)
	to := fl.Run(t, "m2", script{
		tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{
			"p1": {Project: "p1", Schema: 1, Mark: "mark"}, "p3": {Project: "p3", Schema: 1, Mark: "mark"},
			"p4": {Project: "p4", Schema: 1, Mark: "mark"},
		}),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	fl.Hold(t, "m3", held("p3", "m3", "m2"))
	fl.Hold(t, "m4", held("p4", "m4", "m2"))
	heard(t, fl, "m1", 10*time.Minute)
	heard(t, fl, "m3", 10*time.Minute)
	heard(t, fl, "m4", 25*time.Second)

	s.Pass(t.Context())
	if n := len(to.Frames(tunnel.KindCopyTake)); n != 1 || home(t, fl, "p1") != "m1" || home(t, fl, "p3") != "m3" {
		t.Fatalf("%d take-overs in the first minute: a computer heard before the start was not waited for", n)
	}
	if home(t, fl, "p4") != "m2" {
		t.Fatal("a computer heard since the start, away longer than -standby-after, was waited for")
	}
	fl.Connect(t, "m1", nil)
	heard(t, fl, "m1", 0)
	s.Pass(t.Context())
	// The minute is over.
	s.clock.Started = time.Now().Add(-settle)
	s.Pass(t.Context())

	if home(t, fl, "p1") != "m1" {
		t.Fatal("the project of a computer that reconnected in the first minute was taken")
	}
	if home(t, fl, "p3") != "m2" {
		t.Fatal("the project of a computer that stayed away was not taken once the minute was over")
	}
}

// A restart does not start the wait again: a computer away before the broker stopped counts that time.
func TestTheTimeAwayBeforeARestartCounts(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, 2*time.Minute)
	to := fl.Run(t, "m2", script{
		tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 1, Mark: "mark"}}),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	// Heard 90 s before the broker before stopped, which was down for an hour; this one started a minute ago.
	s.clock.Started, s.clock.Before = time.Now().Add(-settle), time.Now().Add(-time.Hour-settle)
	heard(t, fl, "m1", time.Hour+settle+90*time.Second)

	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyTake)); n != 1 || home(t, fl, "p1") != "m2" {
		t.Fatalf("%d take-overs a minute after a restart of a computer away 90 s before it, want 1", n)
	}
}
