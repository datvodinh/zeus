//go:build integration

package fleet

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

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

func TestADescriptionAndLabelsWrittenAtOnceAreBothKept(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	for i := range 20 {
		text, label := fmt.Sprintf("builds %d", i), fmt.Sprintf("n=%d", i)
		var wg sync.WaitGroup
		wg.Go(func() {
			if err := r.machines.Describe(ctx, "u_me", "m_1", &text, nil); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := r.machines.Describe(ctx, "u_me", "m_1", nil, &pb.MachineLabels{Labels: []string{label}}); err != nil {
				t.Error(err)
			}
		})
		wg.Wait()
		if f := computers.FactsOf(r.get(t, "m_1")); f.Description != text || !slices.Equal(f.Labels, []string{label}) {
			t.Fatalf("wrote %q and %q, kept %q and %v", text, label, f.Description, f.Labels)
		}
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
