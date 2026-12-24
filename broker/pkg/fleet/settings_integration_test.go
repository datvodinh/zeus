//go:build integration

package fleet

import (
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
)

// A hello writes facts it built from a row it read before. What you chose on the computer's page in between stays,
// and everything else is what the daemon says now.
func TestAHelloKeepsWhatWasChosenMeanwhile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"editor":true}`)
	touch := func(facts string) computers.Facts {
		t.Helper()
		if err := r.q.TouchMachine(ctx, store.TouchMachineParams{ID: "m_1", Version: "2.0.0", Facts: []byte(facts), Os: "linux", Arch: "arm64"}); err != nil {
			t.Fatal(err)
		}
		return computers.FactsOf(r.get(t, "m_1"))
	}
	if f := touch(`{"apps":["a"]}`); f.Settings != nil || f.Editor || len(f.Apps) != 1 {
		t.Fatalf("nothing chosen: %+v", f)
	}
	if _, err := r.q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: "m_1", Patch: []byte(`{"settings":{"editor":"code-server"}}`)}); err != nil {
		t.Fatal(err)
	}
	for _, stale := range []string{`{"apps":["b"]}`, `{"apps":["b"],"settings":{"editor":"off"}}`} {
		if f := touch(stale); f.Settings.GetEditor() != "code-server" || f.Apps[0] != "b" {
			t.Fatalf("after a hello with %s: %+v", stale, f)
		}
	}
}

// Letting scripts run outside the sandbox writes that switch alone.
func TestScopeWritesOnlyItsOwnFact(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", `{"settings":{"idle_minutes":5},"unknownToThisVersion":1}`)
	on := true
	if err := r.machines.Scope(ctx, "u_me", "m_1", nil, &on); err != nil {
		t.Fatal(err)
	}
	m := r.get(t, "m_1")
	var kept bool
	if err := r.pool.QueryRow(ctx, `SELECT facts ? 'unknownToThisVersion' FROM machines WHERE id = 'm_1'`).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if f := computers.FactsOf(m); !f.HostScripts || f.Settings.GetIdleMinutes() != 5 || !kept {
		t.Fatalf("after the switch: %+v, kept %v", f, kept)
	}
}
