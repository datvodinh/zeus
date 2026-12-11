//go:build integration

package fleet

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

var ctx = context.Background()

func TestSetupCodeIsStoredHashedAndComesWithItsCommands(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	before := time.Now()
	sc, err := r.machines.SetupCode(ctx, &pb.SetupCodeCreate{Name: "  build box ", Role: "code", Description: " for builds "})
	if err != nil {
		t.Fatal(err)
	}
	code, fp, ok := strings.Cut(sc.Code, "#")
	if !ok || fp != r.ca.Fingerprint() || !regexp.MustCompile(`^[A-Z2-9]{4}-[A-Z2-9]{4}$`).MatchString(code) {
		t.Fatalf("the code is %q, want XXXX-XXXX#<CA fingerprint>", sc.Code)
	}
	if !strings.HasSuffix(sc.Command, "/v1/install.sh | sh -s -- "+sc.Code) || !strings.Contains(sc.WindowsCommand, "$env:SETUP_CODE='"+sc.Code+"'") {
		t.Fatalf("commands are %q and %q", sc.Command, sc.WindowsCommand)
	}
	if d := time.UnixMilli(sc.ExpiresMs).Sub(before); d < 9*time.Minute || d > 11*time.Minute {
		t.Fatalf("the code lasts %v, want ten minutes", d)
	}
	row, err := r.q.RedeemSetupCode(ctx, pairing.HashCode(code))
	if err != nil {
		t.Fatalf("the code does not redeem: %v", err)
	}
	if row.Name != "build box" || row.Role != "code" || row.Description != "for builds" {
		t.Fatalf("stored as %+v", row)
	}
}

// The pairing screen hands out an install command only when the scripts can install something: a signed release,
// or unsigned builds the operator allowed (D4). A broker with no downloads folder still makes codes for a daemon
// installed by hand.
func TestSetupCodeFollowsTheDownloads(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	unsignedDir := t.TempDir()
	writeBins(t, unsignedDir, map[string]string{"daemon-linux-amd64": "ELF"})
	for _, c := range []struct {
		name string
		cfg  InstallConfig
		ok   bool
	}{
		{"unsigned builds", InstallConfig{DownloadDir: unsignedDir, ReleaseKey: releasePub}, false},
		{"unsigned builds the operator allowed", InstallConfig{DownloadDir: unsignedDir, ReleaseKey: releasePub, Unsigned: true}, true},
		{"no downloads folder", InstallConfig{ReleaseKey: releasePub}, true},
	} {
		m := NewMachines(r.q, r.pool, r.ca, r.online, r.pairing, NewInstalls(c.cfg, r.q, r.online, quiet()), r.host)
		sc, err := m.SetupCode(ctx, &pb.SetupCodeCreate{Name: c.name})
		switch {
		case c.ok && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case !c.ok && (!refused(err, "failed_precondition") || sc != nil || !strings.Contains(err.Error(), NoSignedRelease)):
			t.Errorf("%s: %v, %v", c.name, sc, err)
		}
	}
}

func TestSetupCodeDefaultsAndRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	sc, err := r.machines.SetupCode(ctx, &pb.SetupCodeCreate{})
	if err != nil {
		t.Fatal(err)
	}
	code, _, _ := strings.Cut(sc.Code, "#")
	row, err := r.q.RedeemSetupCode(ctx, pairing.HashCode(code))
	if err != nil || row.Role != "computer" {
		t.Fatalf("defaults are %+v, %v", row, err)
	}
	for _, role := range []string{"capability", computers.RoleCoordinator} {
		if _, err := r.machines.SetupCode(ctx, &pb.SetupCodeCreate{Role: role}); err != nil {
			t.Errorf("role %s: %v", role, err)
		}
	}
	var before int
	_ = r.pool.QueryRow(ctx, `SELECT count(*) FROM setup_codes`).Scan(&before)
	for name, req := range map[string]*pb.SetupCodeCreate{
		"an unknown role":        {Role: "admin"},
		"a description too long": {Description: strings.Repeat("a", maxDescription+1)},
	} {
		if sc, err := r.machines.SetupCode(ctx, req); !refused(err, "bad_request") || sc != nil {
			t.Errorf("%s: %v, %v", name, sc, err)
		}
	}
	var after int
	_ = r.pool.QueryRow(ctx, `SELECT count(*) FROM setup_codes`).Scan(&after)
	if after != before {
		t.Fatalf("a refused request left a setup code: %d rows, were %d", after, before)
	}
}

func TestListShowsEveryComputerButRemovedOnesWithWhatTheBrokerKnows(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_a", "computer", "approved", `{"harnesses":["claude-code"],"editor":true}`)
	r.add(t, "m_b", "computer", "pending", `{"harnesses":["codex"],"editor":true}`)
	r.add(t, "m_c", "capability", "approved", `{"harnesses":["claude-code"]}`)
	r.add(t, "m_gone", "computer", "revoked", "")
	d := computers.NewMachine("m_a", "a", &link{})
	d.SetLoad(&pb.MachineLoad{})
	r.online.Add(d)
	r.host.active, r.host.last = 2, time.UnixMilli(1_700_000_000_000)
	r.host.hosted["m_a"] = []string{"p_1"}
	r.host.editorOn = true

	got, err := r.machines.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]*pb.Machine{}
	for _, m := range got {
		by[m.Id] = m
	}
	if len(got) != 3 || by["m_gone"] != nil {
		t.Fatalf("listed %v", slices.Sorted(maps.Keys(by)))
	}
	a := by["m_a"]
	if !a.Online || a.Activity != "work" || a.LastActiveMs != 1_700_000_000_000 || !a.CanHost || a.HostBlocker != "" ||
		!slices.Equal(a.HostedProjects, []string{"p_1"}) || a.Load == nil || !a.Editor {
		t.Fatalf("m_a is shown as %v", a)
	}
	if b := by["m_b"]; b.Online || b.Activity != "off" || b.CanHost || b.HostBlocker != "no_agent" || b.Load != nil {
		t.Fatalf("m_b is shown as %v", b)
	}
	if c := by["m_c"]; c.CanHost || c.HostBlocker != "capability" {
		t.Fatalf("m_c is shown as %v", c)
	}

	r.host.editorOn = false
	if v := r.machines.View(ctx, r.get(t, "m_a")); v.Editor {
		t.Fatal("an editor is offered although the broker has no origin for one")
	}
}

func TestDecideApprove(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "pending", "")
	if err := r.machines.Decide(ctx, "u_me", "m_1", "approve"); err != nil {
		t.Fatal(err)
	}
	if got := r.get(t, "m_1").Status; got != "approved" {
		t.Fatalf("status is %q", got)
	}
	stream, ev := r.host.lastEvent(t)
	if stream != eventlog.FleetStream || ev.Id != "machine:m_1" || ev.Kind != "computer.updated" || ev.GetComputer().GetMachine().GetStatus() != "approved" {
		t.Fatalf("emitted %v on %q", ev, stream)
	}
	for _, want := range []string{`audit u_me machine.approve {"machine":"m_1","name":"name-m_1"}`, "clear pairing m_1 approved"} {
		if !r.host.has(want) {
			t.Errorf("missing %q in %v", want, r.host.said())
		}
	}
	if r.host.has("move runs off m_1: the computer was removed") || r.host.has("hand on the projects of m_1") {
		t.Fatal("an approved computer's runs or projects were handed on")
	}
}

func TestDecideRevokeClosesTheComputerAndMovesItsRuns(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	l := &link{}
	r.online.Add(computers.NewMachine("m_1", "box", l))
	if err := r.machines.Decide(ctx, "u_me", "m_1", "revoke"); err != nil {
		t.Fatal(err)
	}
	if got := r.get(t, "m_1").Status; got != "revoked" {
		t.Fatalf("status is %q", got)
	}
	if l.closed != "revoked" {
		t.Fatalf("its connection was closed with %q", l.closed)
	}
	for _, want := range []string{"move runs off m_1: the computer was removed", "hand on the projects of m_1", "clear pairing m_1 revoked", `audit u_me machine.revoke {"machine":"m_1","name":"name-m_1"}`} {
		if !r.host.has(want) {
			t.Errorf("missing %q in %v", want, r.host.said())
		}
	}
	if list, _ := r.machines.List(ctx); len(list) != 0 {
		t.Fatalf("a removed computer is still listed: %v", list)
	}
}

func TestDecideRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "pending", "")
	for _, d := range []string{"", "delete", "APPROVE", "approved"} {
		if err := r.machines.Decide(ctx, "u_me", "m_1", d); !refused(err, "bad_request") {
			t.Errorf("decision %q: %v", d, err)
		}
	}
	if err := r.machines.Decide(ctx, "u_me", "m_none", "approve"); !refused(err, "not_found") {
		t.Fatalf("an unknown computer: %v", err)
	}
	if got := r.get(t, "m_1").Status; got != "pending" {
		t.Fatalf("a refused decision changed the status to %q", got)
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("a refused decision was told: %d events, %v", n, r.host.said())
	}
}

func TestReposAreThoseOfApprovedComputersByName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_a", "computer", "approved", `{"repos":["zeta/z","acme/api","acme/api"]}`)
	r.add(t, "m_b", "computer", "approved", `{"repos":["acme/api"]}`)
	r.add(t, "m_pending", "computer", "pending", `{"repos":["secret/pending"]}`)
	r.add(t, "m_gone", "computer", "revoked", `{"repos":["secret/gone"]}`)
	got, err := r.machines.Repos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Repos, []string{"acme/api", "zeta/z"}) || len(got.Items) != 2 {
		t.Fatalf("repositories are %v", got.Repos)
	}
	if got.Items[0].Repo != "acme/api" || !slices.Equal(got.Items[0].Machines, []string{"m_a", "m_b"}) || !slices.Equal(got.Items[1].Machines, []string{"m_a"}) {
		t.Fatalf("items are %v", got.Items)
	}
	empty, err := newRig(t).machines.Repos(ctx)
	if err != nil || len(empty.Repos) != 0 || len(empty.Items) != 0 {
		t.Fatalf("with no computers: %v, %v", empty, err)
	}
}

func TestScopeSetsAllowedAgents(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"harnesses":["claude-code","codex"]}`)
	if err := r.machines.Scope(ctx, "u_me", "m_1", []string{"codex"}, nil); err != nil {
		t.Fatal(err)
	}
	wait(t, r.host.replaced, "paused threads to be placed again")
	m := r.get(t, "m_1")
	if !slices.Equal(m.Allowed, []string{"codex"}) {
		t.Fatalf("stored allowed %v", m.Allowed)
	}
	_, ev := r.host.lastEvent(t)
	if got := ev.GetComputer().GetMachine(); !slices.Equal(got.Harnesses, []string{"codex"}) {
		t.Fatalf("emitted %v", got)
	}
	if want := `audit u_me machine.scope {"agents":"codex","machine":"m_1"}`; !r.host.has(want) {
		t.Fatalf("missing %q in %v", want, r.host.said())
	}

	if err := r.machines.Scope(ctx, "u_me", "m_1", nil, nil); err != nil {
		t.Fatal(err)
	}
	wait(t, r.host.replaced, "paused threads to be placed again")
	if m := r.get(t, "m_1"); !slices.Equal(m.Allowed, []string{"codex"}) {
		t.Fatalf("an empty scope changed allowed %v", m.Allowed)
	}
	if err := r.machines.Scope(ctx, "u_me", "m_1", []string{}, nil); err != nil {
		t.Fatal(err)
	}
	wait(t, r.host.replaced, "paused threads to be placed again")
	if m := r.get(t, "m_1"); len(m.Allowed) != 0 {
		t.Fatalf("clearing the choice left allowed %v", m.Allowed)
	}
}

func TestScopeHostScriptsKeepsTheOtherFacts(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"harnesses":["codex"],"description":"mine"}`)
	on := true
	if err := r.machines.Scope(ctx, "u_me", "m_1", nil, &on); err != nil {
		t.Fatal(err)
	}
	wait(t, r.host.replaced, "paused threads to be placed again")
	f := computers.FactsOf(r.get(t, "m_1"))
	if !f.HostScripts || !slices.Equal(f.Harnesses, []string{"codex"}) || f.Description != "mine" {
		t.Fatalf("facts are %+v", f)
	}
	if want := `audit u_me machine.host_scripts {"machine":"m_1","on":true}`; !r.host.has(want) {
		t.Fatalf("missing %q in %v", want, r.host.said())
	}
	off := false
	if err := r.machines.Scope(ctx, "u_me", "m_1", nil, &off); err != nil {
		t.Fatal(err)
	}
	wait(t, r.host.replaced, "paused threads to be placed again")
	if computers.FactsOf(r.get(t, "m_1")).HostScripts {
		t.Fatal("host scripts stayed on")
	}
}

func TestScopeRefusesAnUnknownComputer(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	on := true
	if err := r.machines.Scope(ctx, "u_me", "m_none", []string{"codex"}, &on); !refused(err, "not_found") {
		t.Fatalf("an unknown computer: %v", err)
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("a refused scope was told: %d events, %v", n, r.host.said())
	}
}
