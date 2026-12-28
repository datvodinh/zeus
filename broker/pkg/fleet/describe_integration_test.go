//go:build integration

package fleet

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/computers"
)

func TestDescribeRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"description":"old"}`)
	long := strings.Repeat("a", maxDescription+1)
	if err := r.machines.Describe(ctx, "u_me", "m_none", "new"); !refused(err, "not_found") {
		t.Fatalf("an unknown computer: %v", err)
	}
	if err := r.machines.Describe(ctx, "u_me", "m_1", long); !refused(err, "bad_request") {
		t.Fatalf("a description too long: %v", err)
	}
	if f := computers.FactsOf(r.get(t, "m_1")); f.Description != "old" {
		t.Fatalf("a refused change was written: %+v", f)
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("a refused change was told: %d events, %v", n, r.host.said())
	}
}

func TestADescriptionIsWrittenBesideWhatTheMachineReports(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"harnesses":["codex"]}`)
	if err := r.machines.Describe(ctx, "u_me", "m_1", "  builds  "); err != nil {
		t.Fatal(err)
	}
	if f := computers.FactsOf(r.get(t, "m_1")); f.Description != "builds" || !slices.Equal(f.Harnesses, []string{"codex"}) {
		t.Fatalf("kept %+v", f)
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
