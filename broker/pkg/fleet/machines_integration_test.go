//go:build integration

package fleet

import (
	"context"
	"slices"
	"strings"
	"testing"

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

var ctx = context.Background()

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
