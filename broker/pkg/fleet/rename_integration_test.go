//go:build integration

package fleet

import (
	"encoding/json"
	"slices"
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
)

// An agent's "Runs on" list and a connection's computers name computers by name: a rename carries them to the new
// name, and keeps the old one where another computer still has it.
func TestRenameCarriesTheScopesThatNameTheComputer(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	r.add(t, "m_2", "computer", "approved", "")
	r.add(t, "m_3", "computer", "approved", "")
	if _, err := r.q.SetMachineName(ctx, store.SetMachineNameParams{ID: "m_3", Name: "twin"}); err != nil {
		t.Fatal(err)
	}
	r.add(t, "m_4", "computer", "approved", "")
	if _, err := r.q.SetMachineName(ctx, store.SetMachineNameParams{ID: "m_4", Name: "twin"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.pool.Exec(ctx, `INSERT INTO credentials (kind, name, machines) VALUES
		('connection', 'only-one', '{name-m_1}'),
		('connection', 'both', '{name-m_1,name-m_2}'),
		('connection', 'has-new', '{name-m_1,studio}'),
		('connection', 'twins', '{twin}'),
		('connection', 'any', '{}')`); err != nil {
		t.Fatal(err)
	}
	agents := `[{"id":"a1","harness":"codex","machines":["name-m_2","name-m_1"]},{"id":"a2","harness":"claude-code"},{"id":"a3","harness":"opencode","machines":["twin"]}]`
	if err := r.q.PutSetting(ctx, store.PutSettingParams{Key: "agents", Value: []byte(agents)}); err != nil {
		t.Fatal(err)
	}
	d := computers.NewMachine("m_1", "name-m_1", nil)
	r.online.Add(d)

	if err := r.machines.Rename(ctx, "u_me", "m_1", " studio "); err != nil {
		t.Fatal(err)
	}
	if err := r.machines.Rename(ctx, "u_me", "m_3", "solo"); err != nil {
		t.Fatal(err)
	}

	if got := r.get(t, "m_1").Name; got != "studio" {
		t.Fatalf("name %q", got)
	}
	if d.Name() != "studio" {
		t.Fatalf("the connected session is still %q", d.Name())
	}
	scopes := map[string][]string{}
	rows, err := r.pool.Query(ctx, `SELECT name, machines FROM credentials`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var n string
		var ms []string
		if err := rows.Scan(&n, &ms); err != nil {
			t.Fatal(err)
		}
		scopes[n] = ms
	}
	for name, want := range map[string][]string{
		"only-one": {"studio"},
		"both":     {"studio", "name-m_2"},
		"has-new":  {"studio"},
		"twins":    {"twin", "solo"},
		"any":      {},
	} {
		if !slices.Equal(scopes[name], want) {
			t.Errorf("connection %s: %v, want %v", name, scopes[name], want)
		}
	}
	b, err := r.q.GetSetting(ctx, "agents")
	if err != nil {
		t.Fatal(err)
	}
	var as []struct {
		ID       string   `json:"id"`
		Machines []string `json:"machines"`
	}
	if err := json.Unmarshal(b, &as); err != nil {
		t.Fatal(err)
	}
	runsOn := map[string][]string{}
	for _, a := range as {
		runsOn[a.ID] = a.Machines
	}
	if !slices.Equal(runsOn["a1"], []string{"name-m_2", "studio"}) || len(runsOn["a2"]) != 0 || !slices.Equal(runsOn["a3"], []string{"twin", "solo"}) {
		t.Fatalf("agents' Runs on: %v", runsOn)
	}
	if said := r.host.said(); len(said) != 2 {
		t.Fatalf("audit %v, want one machine.rename for each", said)
	}
}

func TestRenameRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.add(t, "m_1", "computer", "approved", "")
	r.add(t, "m_gone", "computer", "revoked", "")
	if err := r.machines.Rename(ctx, "u_me", "m_none", "x"); !refused(err, "not_found") {
		t.Fatalf("an unknown computer: %v", err)
	}
	if err := r.machines.Rename(ctx, "u_me", "m_gone", "x"); !refused(err, "not_found") {
		t.Fatalf("a removed computer: %v", err)
	}
	if err := r.machines.Rename(ctx, "u_me", "m_1", " "); !refused(err, "bad_request") {
		t.Fatalf("an empty name: %v", err)
	}
	if err := r.machines.Rename(ctx, "u_me", "m_1", "name-m_1"); err != nil {
		t.Fatalf("the same name: %v", err)
	}
	if got := r.get(t, "m_1").Name; got != "name-m_1" {
		t.Fatalf("name %q", got)
	}
	if n := r.host.eventCount(); n != 0 || len(r.host.said()) != 0 {
		t.Fatalf("a refused or empty change was told: %d events, %v", n, r.host.said())
	}
}
