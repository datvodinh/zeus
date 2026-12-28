//go:build integration

package desktops

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// stack is the desktops on a real database. Its computers: full (sandbox and real screen, both switches on), shown
// (real screen on, agents off), plain (sandbox only), dark (real screen there but off), bare (neither), pending.
type stack struct {
	t     *testing.T
	s     *Service
	h     *fakeHost
	pool  *pgxpool.Pool
	links map[string]*fakeLink
}

func newStack(t *testing.T, online ...string) *stack {
	t.Helper()
	pool := dbtest.Pool(t)
	k := &stack{t: t, pool: pool, h: &fakeHost{runs: map[string]ranOn{}}, links: map[string]*fakeLink{}}
	rows := []struct{ id, status, facts string }{
		{"full", "approved", `{"desktops":true,"hostScreen":true,"hostOn":true,"agentsOnHost":true}`},
		{"screenonly", "approved", `{"hostScreen":true,"hostOn":true,"agentsOnHost":true}`},
		{"shown", "approved", `{"hostScreen":true,"hostOn":true}`},
		{"plain", "approved", `{"desktops":true}`},
		{"dark", "approved", `{"hostScreen":true,"agentsOnHost":true}`},
		{"bare", "approved", `{}`},
		{"pending", "pending", `{"desktops":true,"hostScreen":true,"hostOn":true}`},
	}
	for _, r := range rows {
		_, err := pool.Exec(context.Background(),
			`INSERT INTO machines (id, name, role, public_key, status, facts) VALUES ($1, $1, 'code', convert_to($1, 'UTF8'), $2, $3)`, r.id, r.status, r.facts)
		if err != nil {
			t.Fatalf("seed machine %s: %v", r.id, err)
		}
	}
	on := computers.NewOnline()
	for _, id := range online {
		k.links[id] = &fakeLink{}
		on.Add(computers.NewMachine(id, id, k.links[id]))
	}
	k.s = New(Config{}, store.New(pool), &fakeStepUp{}, on, k.h)
	return k
}

// reports is a word of a computer on a desktop.
func (k *stack) reports(machine string, d *pb.Desktop) {
	k.t.Helper()
	if err := k.s.Report(context.Background(), &computers.Machine{ID: machine}, d); err != nil {
		k.t.Fatal(err)
	}
}

// listed is the desktops of a computer as "id kind state".
func (k *stack) listed(machine string) []string {
	k.t.Helper()
	ds, err := k.s.List(context.Background(), machine)
	if err != nil {
		k.t.Fatalf("List: %v", err)
	}
	var out []string
	for _, d := range ds {
		out = append(out, d.Id+" "+d.Kind+" "+d.State)
	}
	return out
}

func TestListPutsTheRealScreenFirstThenAgents(t *testing.T) {
	k := newStack(t, "full")
	k.h.addRun("r1", "full", "running")
	k.reports("full", &pb.Desktop{Id: "run:r1", Kind: "sandbox", State: "on", Run: "r1"})
	k.reports("full", &pb.Desktop{Id: HostID("full"), Kind: "host", Standing: true, State: "on"})
	want := []string{HostID("full") + " host on", "run:r1 sandbox on"}
	if got := k.listed("full"); !slices.Equal(got, want) {
		t.Errorf("desktops = %v, want %v", got, want)
	}
}

func TestOpenRefusals(t *testing.T) {
	k := newStack(t, "full", "plain", "dark", "bare")
	cases := []struct {
		name, machine, kind, code, reason string
	}{
		{"an unknown computer", "nope", "host", "not_found", ""},
		{"a computer not approved yet", "pending", "host", "not_found", ""},
		{"a kind that is neither", "full", "window", "bad_request", ""},
		{"the standing sandbox, which is gone", "full", "sandbox", "bad_request", ""},
		{"a real screen where none shows", "bare", "", "unavailable", ""},
		{"a real screen the daemon cannot show", "plain", "host", "unavailable", ""},
		{"a real screen that is switched off", "dark", "host", "forbidden", "host_off"},
		{"an offline computer", "shown", "host", "unavailable", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := k.s.Open(context.Background(), who.Identity{UserID: "u1"}, c.machine, c.kind)
			if we := wireErr(t, err, c.code); we.Reason != c.reason {
				t.Errorf("reason = %q, want %q", we.Reason, c.reason)
			}
		})
	}
	for id, l := range k.links {
		if len(l.all()) != 0 {
			t.Errorf("a refused open reached %s", id)
		}
	}
	if len(k.h.audits) != 0 {
		t.Errorf("refused opens were audited: %v", k.h.audits)
	}
}

func TestOpenFailsWhenTheComputerCannotBeReached(t *testing.T) {
	k := newStack(t, "full")
	k.links["full"].err = errors.New("gone")
	_, err := k.s.Open(context.Background(), who.Identity{UserID: "u1"}, "full", "host")
	wantCode(t, err, "unavailable")
	if len(k.h.audits) != 0 {
		t.Errorf("an open that never reached the computer was audited: %v", k.h.audits)
	}
}

func TestCloseNeedsAKnownDesktopOnAConnectedComputer(t *testing.T) {
	k := newStack(t, "full")
	ctx := context.Background()
	for _, id := range []string{"sandbox:nope", "host:nope", "run:nope", "window:full", ""} {
		wantCode(t, k.s.Close(ctx, who.Identity{UserID: "u1"}, id), "not_found")
	}
	wantCode(t, k.s.Close(ctx, who.Identity{UserID: "u1"}, HostID("plain")), "unavailable")
	if err := k.s.Close(ctx, who.Identity{UserID: "u1"}, HostID("full")); err != nil {
		t.Fatalf("Close: %v", err)
	}
	evs := k.links["full"].all()
	if len(evs) != 1 || evs[0].GetDesktopClose().GetDesktop() != HostID("full") {
		t.Errorf("the computer was sent %v", evs)
	}
}

func TestReportIsTakenOnlyFromTheComputerThatHasTheDesktop(t *testing.T) {
	k := newStack(t, "full", "plain")
	k.reports("plain", &pb.Desktop{Id: HostID("full"), Kind: "host", Standing: true, State: "on"})
	wantCode(t, k.s.Report(context.Background(), &computers.Machine{ID: "full"}, &pb.Desktop{Id: "host:nope", Kind: "host", State: "on"}), "not_found")
	k.reports("full", nil)
	k.reports("full", &pb.Desktop{State: "on"})
	if got := k.listed("full"); got[0] != HostID("full")+" host off" {
		t.Errorf("another computer's report was kept: %v", got)
	}
	if got := k.h.desktopChanges(); len(got) != 0 {
		t.Errorf("refused reports were announced: %q", got)
	}
	k.reports("full", &pb.Desktop{Id: HostID("full"), Kind: "host", Standing: true, State: "on", Machine: "plain"})
	if got := k.listed("full"); got[0] != HostID("full")+" host on" {
		t.Errorf("its own report was not kept: %v", got)
	}
	if got := k.listed("plain"); got != nil {
		t.Errorf("a report naming another computer moved the desktop there: %v", got)
	}
}

func TestLendHostGivesTheRealScreenOnlyWhereAgentsMayUseIt(t *testing.T) {
	k := newStack(t, "full", "shown", "dark", "screenonly")
	ctx := context.Background()
	for _, m := range []string{"shown", "dark", "plain", "nope"} {
		if got := k.s.LendHost(ctx, m, "r1", true); got != "" {
			t.Errorf("the real screen of %s was lent: %q", m, got)
		}
	}
	if got := k.s.LendHost(ctx, "full", "r1", false); got != "" {
		t.Errorf("the real screen was lent for a task that a desktop of its own does: %q", got)
	}
	k.h.addRun("r1", "full", "running")
	k.h.addRun("r2", "full", "running")
	if got := k.s.LendHost(ctx, "full", "r1", true); got != HostID("full") {
		t.Fatalf("LendHost = %q, want %q", got, HostID("full"))
	}
	if got := k.s.LendHost(ctx, "full", "r2", true); got != "" {
		t.Errorf("a screen a running agent has was lent to another: %q", got)
	}
	if got := k.s.LendHost(ctx, "full", "r1", true); got != HostID("full") {
		t.Errorf("the agent that has the screen was refused it: %q", got)
	}
	k.h.addRun("r1", "full", "done")
	if got := k.s.LendHost(ctx, "full", "r2", true); got != HostID("full") {
		t.Errorf("a screen whose agent finished was not lent on: %q", got)
	}
	k.h.addRun("r3", "screenonly", "running")
	if got := k.s.LendHost(ctx, "screenonly", "r3", false); got != HostID("screenonly") {
		t.Errorf("where no desktop starts, the real screen is the agent's: %q", got)
	}
	ds, err := k.s.List(ctx, "full")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if d.Kind == "host" && d.Run != "r2" {
			t.Errorf("the real screen is with %q, want r2", d.Run)
		}
	}
}
