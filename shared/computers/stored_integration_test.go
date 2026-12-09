//go:build integration

package computers_test

import (
	"context"
	"encoding/json"
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

func TestFactsSurviveTheDatabaseAndDecideWhoMayHost(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	q := store.New(dbtest.Pool(t))
	facts, err := json.Marshal(computers.Facts{Harnesses: []string{"codex"}, Capacity: 2, HostScreen: true, Labels: []string{"team=core"}})
	if err != nil {
		t.Fatal(err)
	}
	m, err := q.CreateMachine(ctx, store.CreateMachineParams{ID: "m1", Name: "mac", Role: "agent", Facts: facts, PublicKey: []byte("k1")})
	if err != nil {
		t.Fatal(err)
	}
	if ok, why := computers.CanHost(m, []string{"codex"}); ok || why != "" {
		t.Fatalf("a computer that waits for approval: %v, %q", ok, why)
	}
	if _, err := q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: "m1", Status: "approved"}); err != nil {
		t.Fatal(err)
	}
	// Your switch for the real screen is merged in: what the daemon reported stays.
	if _, err := q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: "m1", Patch: []byte(`{"hostOn":true}`)}); err != nil {
		t.Fatal(err)
	}
	m, err = q.GetMachine(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	f := computers.FactsOf(m)
	if f.Capacity != 2 || len(f.Harnesses) != 1 || !f.HostShown() || f.AgentsOnScreen() || f.Labels[0] != "team=core" {
		t.Fatalf("stored facts = %+v", f)
	}
	if ok, why := computers.CanHost(m, []string{"claude-code", "codex"}); !ok || why != "" {
		t.Fatalf("an approved computer with the harness: %v, %q", ok, why)
	}
	if ok, why := computers.CanHost(m, []string{"claude-code"}); ok || why != "no_agent" {
		t.Fatalf("without the harness: %v, %q", ok, why)
	}
	// The daemon reports again with less: its facts replace the stored ones whole.
	if err := q.TouchMachine(ctx, store.TouchMachineParams{ID: "m1", Version: "1.2.3", Facts: []byte(`{"harnesses":[]}`), Os: "linux", Arch: "amd64"}); err != nil {
		t.Fatal(err)
	}
	m, _ = q.GetMachine(ctx, "m1")
	if ok, why := computers.CanHost(m, []string{"codex"}); ok || why != "no_agent" || m.Version != "1.2.3" || !m.LastSeen.Valid {
		t.Fatalf("after a report with no harness: %v, %q, version %q", ok, why, m.Version)
	}
}
