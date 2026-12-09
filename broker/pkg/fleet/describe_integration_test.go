//go:build integration

package fleet

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestDescribeWritesOnlyWhatYouWrote(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"harnesses":["codex"],"description":"old","labels":["a=1"]}`)
	desc := "  the build box  "
	if err := r.machines.Describe(ctx, "u_me", "m_1", &desc, nil); err != nil {
		t.Fatal(err)
	}
	f := computers.FactsOf(r.get(t, "m_1"))
	if f.Description != "the build box" || !slices.Equal(f.Labels, []string{"a=1"}) || !slices.Equal(f.Harnesses, []string{"codex"}) {
		t.Fatalf("facts are %+v", f)
	}
	if err := r.machines.Describe(ctx, "u_me", "m_1", nil, &pb.MachineLabels{Labels: []string{" team=infra ", "team=infra", "gpu=a100"}}); err != nil {
		t.Fatal(err)
	}
	f = computers.FactsOf(r.get(t, "m_1"))
	if f.Description != "the build box" || !slices.Equal(f.Labels, []string{"team=infra", "gpu=a100"}) || !slices.Equal(f.Harnesses, []string{"codex"}) {
		t.Fatalf("facts are %+v", f)
	}
	stream, ev := r.host.lastEvent(t)
	got := ev.GetComputer().GetMachine()
	if stream != eventlog.FleetStream || ev.Id != "machine:m_1" || got.Description != "the build box" || !slices.Equal(got.Labels, []string{"team=infra", "gpu=a100"}) {
		t.Fatalf("emitted %v on %q", ev, stream)
	}
	if want := `audit u_me machine.describe {"description":"the build box","labels":["team=infra","gpu=a100"],"machine":"m_1"}`; !r.host.has(want) {
		t.Fatalf("missing %q in %v", want, r.host.said())
	}

	empty := ""
	if err := r.machines.Describe(ctx, "u_me", "m_1", &empty, &pb.MachineLabels{}); err != nil {
		t.Fatal(err)
	}
	if f = computers.FactsOf(r.get(t, "m_1")); f.Description != "" || len(f.Labels) != 0 {
		t.Fatalf("clearing left %+v", f)
	}
}

func TestDescribeKeepsWhatTheComputerReportedMeanwhile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"harnesses":["codex"]}`)
	if _, err := r.pool.Exec(ctx, `UPDATE machines SET facts = facts || '{"repos":["acme/api"]}' WHERE id = 'm_1'`); err != nil {
		t.Fatal(err)
	}
	desc := "mine"
	if err := r.machines.Describe(ctx, "u_me", "m_1", &desc, nil); err != nil {
		t.Fatal(err)
	}
	if f := computers.FactsOf(r.get(t, "m_1")); !slices.Equal(f.Repos, []string{"acme/api"}) || f.Description != "mine" {
		t.Fatalf("facts are %+v", f)
	}
}

func TestDescribeRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"description":"old","labels":["a=1"]}`)
	long := strings.Repeat("a", maxDescription+1)
	ok := "new"
	if err := r.machines.Describe(ctx, "u_me", "m_none", &ok, nil); !refused(err, "not_found") {
		t.Fatalf("an unknown computer: %v", err)
	}
	if err := r.machines.Describe(ctx, "u_me", "m_1", &long, nil); !refused(err, "bad_request") {
		t.Fatalf("a description too long: %v", err)
	}
	if err := r.machines.Describe(ctx, "u_me", "m_1", &ok, &pb.MachineLabels{Labels: []string{"no-equals"}}); !refused(err, "bad_request") {
		t.Fatalf("a bad label: %v", err)
	}
	if f := computers.FactsOf(r.get(t, "m_1")); f.Description != "old" || !slices.Equal(f.Labels, []string{"a=1"}) {
		t.Fatalf("a refused change was written: %+v", f)
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("a refused change was told: %d events, %v", n, r.host.said())
	}
}

func TestSetRole(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	if err := r.machines.SetRole(ctx, "u_me", "m_1", computers.RoleCoordinator); err != nil {
		t.Fatal(err)
	}
	if got := r.get(t, "m_1").Role; got != computers.RoleCoordinator {
		t.Fatalf("role is %q", got)
	}
	for _, want := range []string{`audit u_me machine.role {"machine":"m_1","role":"coordinator"}`, "move runs off m_1: the computer runs coordinators only now"} {
		if !r.host.has(want) {
			t.Errorf("missing %q in %v", want, r.host.said())
		}
	}
	_, ev := r.host.lastEvent(t)
	if ev.Id != "machine:m_1" || ev.GetComputer().GetMachine().GetRole() != computers.RoleCoordinator {
		t.Fatalf("emitted %v", ev)
	}

	if err := r.machines.SetRole(ctx, "u_me", "m_1", "code"); err != nil {
		t.Fatal(err)
	}
	wait(t, r.host.replaced, "paused threads to be placed again")
	if got := r.get(t, "m_1").Role; got != "code" {
		t.Fatalf("role is %q", got)
	}
}

func TestSetRoleToTheSameRoleTellsNobody(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	if err := r.machines.SetRole(ctx, "u_me", "m_1", "computer"); err != nil {
		t.Fatal(err)
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("%d events, %v", n, r.host.said())
	}
}

func TestSetRoleRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	r.add(t, "m_cap", "capability", "approved", "")
	for _, role := range []string{"", "capability", "admin", "Computer"} {
		if err := r.machines.SetRole(ctx, "u_me", "m_1", role); !refused(err, "bad_request") {
			t.Errorf("role %q: %v", role, err)
		}
	}
	if err := r.machines.SetRole(ctx, "u_me", "m_none", "code"); !refused(err, "not_found") {
		t.Fatalf("an unknown computer: %v", err)
	}
	if err := r.machines.SetRole(ctx, "u_me", "m_cap", "computer"); !refused(err, "bad_request") {
		t.Fatalf("a capability node: %v", err)
	}
	if r.get(t, "m_1").Role != "computer" || r.get(t, "m_cap").Role != "capability" {
		t.Fatal("a refused change was written")
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("a refused change was told: %d events, %v", n, r.host.said())
	}
}

func TestChangedSendsTheRowAgainUnlessTheComputerIsGone(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	r.add(t, "m_gone", "computer", "revoked", "")
	r.host.hosted["m_1"] = []string{"p_9"}
	r.machines.Changed(ctx, "m_gone")
	r.machines.Changed(ctx, "m_none")
	if n := r.host.eventCount(); n != 0 {
		t.Fatalf("%d events for computers that are gone", n)
	}
	r.machines.Changed(ctx, "m_1")
	stream, ev := r.host.lastEvent(t)
	if stream != eventlog.FleetStream || ev.Id != "machine:m_1" || ev.Kind != "computer.updated" || !slices.Equal(ev.GetComputer().GetMachine().GetHostedProjects(), []string{"p_9"}) {
		t.Fatalf("emitted %v on %q", ev, stream)
	}
}
