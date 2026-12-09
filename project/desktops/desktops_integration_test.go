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
		{"shown", "approved", `{"hostScreen":true,"hostOn":true}`},
		{"plain", "approved", `{"desktops":true}`},
		{"dark", "approved", `{"hostScreen":true,"agentsOnHost":true}`},
		{"bare", "approved", `{}`},
		{"pending", "pending", `{"desktops":true,"hostScreen":true,"hostOn":true}`},
	}
	for _, r := range rows {
		_, err := pool.Exec(context.Background(),
			`INSERT INTO machines (id, name, role, env, public_key, status, facts) VALUES ($1, $1, 'code', 'dev', convert_to($1, 'UTF8'), $2, $3)`, r.id, r.status, r.facts)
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

func TestListShowsWhatEachApprovedComputerCanShow(t *testing.T) {
	k := newStack(t)
	cases := []struct {
		machine string
		want    []string
	}{
		{"full", []string{standingID("full") + " sandbox off", HostID("full") + " host off"}},
		{"shown", []string{HostID("shown") + " host off"}},
		{"plain", []string{standingID("plain") + " sandbox off"}},
		{"dark", []string{HostID("dark") + " host off"}},
		{"bare", nil},
		{"pending", nil},
		{"nope", nil},
	}
	for _, c := range cases {
		if got := k.listed(c.machine); !slices.Equal(got, c.want) {
			t.Errorf("desktops of %s = %v, want %v", c.machine, got, c.want)
		}
	}
	if got := k.listed(""); len(got) != 5 {
		t.Errorf("every computer's desktops = %v, want 5", got)
	}
}

func TestListPutsTheSandboxFirstThenTheRealScreenThenAgents(t *testing.T) {
	k := newStack(t, "full")
	k.h.addRun("r1", "full", "running")
	ctx := context.Background()
	d := &computers.Machine{ID: "full"}
	k.s.Report(ctx, d, &pb.Desktop{Id: "run:r1", Kind: "sandbox", State: "on", Run: "r1"})
	k.s.Report(ctx, d, &pb.Desktop{Id: HostID("full"), Kind: "host", Standing: true, State: "on"})
	want := []string{standingID("full") + " sandbox off", HostID("full") + " host on", "run:r1 sandbox on"}
	if got := k.listed("full"); !slices.Equal(got, want) {
		t.Errorf("desktops = %v, want %v", got, want)
	}
}

func TestOpenRefusals(t *testing.T) {
	k := newStack(t, "full", "plain", "dark", "bare")
	cases := []struct {
		name, machine, kind, code, reason string
	}{
		{"an unknown computer", "nope", "sandbox", "not_found", ""},
		{"a computer not approved yet", "pending", "sandbox", "not_found", ""},
		{"a kind that is neither", "full", "window", "bad_request", ""},
		{"a sandbox where none runs", "bare", "", "unavailable", ""},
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

func TestOpenAsksTheComputerAndShowsTheDesktopBooting(t *testing.T) {
	k := newStack(t, "full")
	ctx := context.Background()
	got, err := k.s.Open(ctx, who.Identity{UserID: "u1"}, "full", "")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got.Id != standingID("full") || got.Kind != "sandbox" || got.State != "booting" || !got.Standing {
		t.Errorf("desktop = %v", got)
	}
	evs := k.links["full"].all()
	if len(evs) != 1 || evs[0].GetDesktopOpen().GetDesktop() != standingID("full") || evs[0].GetDesktopOpen().GetKind() != "sandbox" {
		t.Errorf("the computer was sent %v", evs)
	}
	if len(k.h.audits) != 1 || k.h.audits[0].action != "desktop.open" || k.h.audits[0].actor != "u1" {
		t.Errorf("audits = %v", k.h.audits)
	}
	if got := k.h.desktopChanges(); len(got) != 1 || got[0] != "opened "+standingID("full")+" booting none" {
		t.Errorf("changes = %q", got)
	}
	if got := k.listed("full"); got[0] != standingID("full")+" sandbox booting" {
		t.Errorf("listed = %v", got)
	}

	host, err := k.s.Open(ctx, who.Identity{UserID: "u1"}, "full", "host")
	if err != nil || host.Id != HostID("full") || host.Kind != "host" {
		t.Errorf("real screen = %v, %v", host, err)
	}
}

func TestOpenFailsWhenTheComputerCannotBeReached(t *testing.T) {
	k := newStack(t, "full")
	k.links["full"].err = errors.New("gone")
	_, err := k.s.Open(context.Background(), who.Identity{UserID: "u1"}, "full", "sandbox")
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
	wantCode(t, k.s.Close(ctx, who.Identity{UserID: "u1"}, standingID("plain")), "unavailable")
	if err := k.s.Close(ctx, who.Identity{UserID: "u1"}, standingID("full")); err != nil {
		t.Fatalf("Close: %v", err)
	}
	evs := k.links["full"].all()
	if len(evs) != 1 || evs[0].GetDesktopClose().GetDesktop() != standingID("full") {
		t.Errorf("the computer was sent %v", evs)
	}
}

func TestReportIsTakenOnlyFromTheComputerThatHasTheDesktop(t *testing.T) {
	k := newStack(t, "full", "plain")
	ctx := context.Background()
	k.s.Report(ctx, &computers.Machine{ID: "plain"}, &pb.Desktop{Id: standingID("full"), Kind: "sandbox", Standing: true, State: "on"})
	k.s.Report(ctx, &computers.Machine{ID: "full"}, &pb.Desktop{Id: "sandbox:nope", Kind: "sandbox", Standing: true, State: "on"})
	k.s.Report(ctx, &computers.Machine{ID: "full"}, nil)
	k.s.Report(ctx, &computers.Machine{ID: "full"}, &pb.Desktop{State: "on"})
	if got := k.listed("full"); got[0] != standingID("full")+" sandbox off" {
		t.Errorf("another computer's report was kept: %v", got)
	}
	if got := k.h.desktopChanges(); len(got) != 0 {
		t.Errorf("refused reports were announced: %q", got)
	}
	k.s.Report(ctx, &computers.Machine{ID: "full"}, &pb.Desktop{Id: standingID("full"), Kind: "sandbox", Standing: true, State: "on", Machine: "plain"})
	if got := k.listed("full"); got[0] != standingID("full")+" sandbox on" {
		t.Errorf("its own report was not kept: %v", got)
	}
	if got := k.listed("plain"); !slices.Equal(got, []string{standingID("plain") + " sandbox off"}) {
		t.Errorf("a report naming another computer moved the desktop there: %v", got)
	}
}

func TestLendHostGivesTheRealScreenOnlyWhereAgentsMayUseIt(t *testing.T) {
	k := newStack(t, "full", "shown", "dark")
	ctx := context.Background()
	for _, m := range []string{"shown", "dark", "plain", "nope"} {
		if got := k.s.LendHost(ctx, m, "r1"); got != "" {
			t.Errorf("the real screen of %s was lent: %q", m, got)
		}
	}
	k.h.addRun("r1", "full", "running")
	k.h.addRun("r2", "full", "running")
	if got := k.s.LendHost(ctx, "full", "r1"); got != HostID("full") {
		t.Fatalf("LendHost = %q, want %q", got, HostID("full"))
	}
	if got := k.s.LendHost(ctx, "full", "r2"); got != "" {
		t.Errorf("a screen a running agent has was lent to another: %q", got)
	}
	if got := k.s.LendHost(ctx, "full", "r1"); got != HostID("full") {
		t.Errorf("the agent that has the screen was refused it: %q", got)
	}
	k.h.addRun("r1", "full", "done")
	if got := k.s.LendHost(ctx, "full", "r2"); got != HostID("full") {
		t.Errorf("a screen whose agent finished was not lent on: %q", got)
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
