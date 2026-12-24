package machinesettings

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type hostStub struct{ changed, closed, audits int }

func (h *hostStub) Audit(context.Context, string, string, any) { h.audits++ }
func (h *hostStub) Changed(context.Context, string)            { h.changed++ }
func (h *hostStub) CloseEditors(string)                        { h.closed++ }

type stepUp bool

func (s stepUp) SteppedUp(context.Context, who.Identity) bool { return bool(s) }

// table is the machines' facts in memory, merged key by key as the database does.
type table struct {
	role  string
	facts map[string]json.RawMessage
	fail  error
}

func (tb *table) machine() store.Machine {
	b, _ := json.Marshal(tb.facts)
	return store.Machine{ID: "m", Name: "box", Role: tb.role, Facts: b}
}

func service(f computers.Facts, role string, stepped bool) (*Service, *table, *hostStub) {
	tb, h := &table{role: role, facts: map[string]json.RawMessage{}}, &hostStub{}
	b, _ := json.Marshal(f)
	_ = json.Unmarshal(b, &tb.facts)
	s := New(nil, stepUp(stepped), computers.NewOnline(), h)
	s.get = func(_ context.Context, id string) (store.Machine, bool) { return tb.machine(), id == "m" }
	s.merge = func(_ context.Context, _ string, patch map[string]any) error {
		if tb.fail != nil {
			return tb.fail
		}
		for k, v := range patch {
			tb.facts[k], _ = json.Marshal(v)
		}
		return nil
	}
	return s, tb, h
}

func editor(n string) *pb.MachineSettings { return &pb.MachineSettings{Editor: &n} }
func idle(n int32) *pb.MachineSettings    { return &pb.MachineSettings{IdleMinutes: &n} }

func TestASettingTheComputerWouldNotTakeIsRefused(t *testing.T) {
	t.Parallel()
	yes := true
	said := func(s *pb.MachineSettingsState) computers.Facts {
		s.Editors = []string{"code-server"}
		return computers.Facts{SettingsSaid: s}
	}
	open := said(&pb.MachineSettingsState{})
	for _, c := range []struct {
		name         string
		role         string
		facts        computers.Facts
		want         *pb.MachineSettings
		code, reason string
	}{
		{"an unknown editor", "computer", open, editor("rm -rf /"), "bad_request", ""},
		{"an editor that is not there", "computer", open, editor("vscode"), "unavailable", "missing"},
		{"a time off the list", "computer", open, idle(7), "bad_request", ""},
		{"no time", "computer", open, idle(0), "bad_request", ""},
		{"a capability node", "capability", open, idle(5), "bad_request", ""},
		{"a daemon too old", "computer", computers.Facts{}, idle(5), "unavailable", "version"},
		{"a locked computer, even off", "computer", said(&pb.MachineSettingsState{Locked: true}), editor("off"), "conflict", "locked"},
		{"an editor a flag holds", "computer", said(&pb.MachineSettingsState{Local: []string{"editor"}}), editor("off"), "conflict", "local"},
		{"a time a flag holds", "computer", said(&pb.MachineSettingsState{Local: []string{"idle"}}), idle(5), "conflict", "local"},
		{"desktops, not taken yet", "computer", open, &pb.MachineSettings{Desktops: &yes}, "unavailable", "version"},
		{"checkouts, not taken yet", "computer", open, &pb.MachineSettings{Checkouts: &pb.MachineCheckouts{}}, "unavailable", "version"},
	} {
		s, tb, h := service(c.facts, c.role, true)
		err := s.Set(t.Context(), who.Identity{}, "m", c.want)
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != c.code || we.Reason != c.reason {
			t.Errorf("%s: %v, want %s %q", c.name, err, c.code, c.reason)
		}
		if tb.facts["settings"] != nil || h.audits+h.changed != 0 {
			t.Errorf("%s: a refused setting was kept or told", c.name)
		}
	}
	s, _, _ := service(open, "computer", true)
	if err := s.Set(t.Context(), who.Identity{}, "m_gone", idle(5)); err == nil {
		t.Error("a computer that is not there took a setting")
	}
}

func TestOneSettingKeepsTheOthersAndTheSameAgainSaysNothing(t *testing.T) {
	t.Parallel()
	s, tb, h := service(computers.Facts{Editor: true, SettingsSaid: &pb.MachineSettingsState{Editors: []string{"code-server"}}}, "computer", true)
	for _, w := range []*pb.MachineSettings{editor("code-server"), idle(5), idle(5), editor("code-server")} {
		if err := s.Set(t.Context(), who.Identity{}, "m", w); err != nil {
			t.Fatal(err)
		}
	}
	got := computers.FactsOf(tb.machine())
	if got.Settings.GetEditor() != "code-server" || got.Settings.GetIdleMinutes() != 5 || h.audits != 2 || h.closed != 0 {
		t.Fatalf("settings %v after %d audits, %d closed", got.Settings, h.audits, h.closed)
	}
	if err := s.Set(t.Context(), who.Identity{}, "m", editor("off")); err != nil {
		t.Fatal(err)
	}
	if computers.FactsOf(tb.machine()).Editor || h.closed != 1 {
		t.Fatal("turned off, the editor is still offered or open")
	}
	tb.fail = errors.New("no database")
	if err := s.Set(t.Context(), who.Identity{}, "m", idle(60)); !errors.Is(err, tb.fail) || h.audits != 3 {
		t.Fatalf("a change that was not kept: %v, %d audits", err, h.audits)
	}
}
