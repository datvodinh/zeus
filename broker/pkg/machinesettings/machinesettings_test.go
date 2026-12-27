package machinesettings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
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
func (h *hostStub) ReplacePaused(context.Context)              {}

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

func editor(n string) *pb.MachineSettings  { return &pb.MachineSettings{Editor: &n} }
func idle(n int32) *pb.MachineSettings     { return &pb.MachineSettings{IdleMinutes: &n} }
func desktops(on bool) *pb.MachineSettings { return &pb.MachineSettings{Desktops: &on} }

func checkouts(paths ...string) *pb.MachineSettings {
	c := &pb.MachineCheckouts{}
	for _, p := range paths {
		c.Checkouts = append(c.Checkouts, &pb.MachineCheckout{Repo: "said/by-the-app", Path: p})
	}
	return &pb.MachineSettings{Checkouts: c}
}

func TestASettingTheComputerWouldNotTakeIsRefused(t *testing.T) {
	t.Parallel()
	said := func(s *pb.MachineSettingsState) computers.Facts {
		s.Editors, s.Applied = []string{"code-server"}, &pb.MachineSettings{Desktops: new(bool), Checkouts: &pb.MachineCheckouts{}}
		return computers.Facts{SettingsSaid: s}
	}
	open, old := said(&pb.MachineSettingsState{}), computers.Facts{SettingsSaid: &pb.MachineSettingsState{Applied: &pb.MachineSettings{}}}
	var many []string
	for i := range computers.MaxCheckouts + 1 {
		many = append(many, fmt.Sprint("/srv/", i))
	}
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
		{"desktops, a daemon from before them", "computer", old, desktops(false), "unavailable", "version"},
		{"checkouts, a daemon from before them", "computer", old, checkouts(), "unavailable", "version"},
		{"desktops where nothing runs them", "computer", open, desktops(true), "unavailable", "missing"},
		{"desktops a flag holds", "computer", said(&pb.MachineSettingsState{Local: []string{"desktops"}}), desktops(false), "conflict", "local"},
		{"checkouts a flag holds", "computer", said(&pb.MachineSettingsState{Local: []string{"checkouts"}}), checkouts("/srv/web"), "conflict", "local"},
		{"a path that is not whole", "computer", open, checkouts("src/web"), "bad_request", ""},
		{"no path", "computer", open, checkouts(""), "bad_request", ""},
		{"a path of two lines", "computer", open, checkouts("/srv/web\n/etc"), "bad_request", ""},
		{"the same folder twice", "computer", open, checkouts("/srv/web", "/srv/web"), "bad_request", ""},
		{"a path too long", "computer", open, checkouts("/" + strings.Repeat("a", computers.MaxPath)), "bad_request", ""},
		{"too many", "computer", open, checkouts(many...), "bad_request", ""},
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

// Only what reaches the computer itself asks for a passkey: a checkout that was not there before, never one taken
// away. The app's word for which repository a folder is counts for nothing.
func TestAddingACheckoutAsksAndRemovingDoesNot(t *testing.T) {
	t.Parallel()
	f := computers.Facts{
		Desktops: true, Harnesses: []string{"codex", "computer-use"},
		SettingsSaid: &pb.MachineSettingsState{DesktopsFound: true, Applied: &pb.MachineSettings{Desktops: new(true), Checkouts: &pb.MachineCheckouts{}}},
	}
	f.Settings = checkouts("/srv/web", "C:\\src\\docs")
	s, tb, _ := service(f, "computer", false)
	passkey := func(err error) bool {
		we, ok := errors.AsType[*wire.Error](err)
		return ok && we.Reason == "passkey"
	}
	if err := s.Set(t.Context(), who.Identity{}, "m", checkouts("/srv/web", "/srv/api")); !passkey(err) {
		t.Fatalf("one added in place of another: %v", err)
	}
	for _, w := range []*pb.MachineSettings{checkouts("/srv/web"), desktops(false), desktops(true)} {
		if err := s.Set(t.Context(), who.Identity{}, "m", w); err != nil {
			t.Fatalf("%v: %v", w, err)
		}
		if now := computers.FactsOf(tb.machine()); w.Desktops != nil && !*w.Desktops && (now.Desktops || slices.Contains(now.Harnesses, "computer-use")) {
			t.Fatal("turned off, desktops are still offered")
		}
	}
	c := computers.FactsOf(tb.machine()).Settings.GetCheckouts().GetCheckouts()
	if len(c) != 1 || c[0].Path != "/srv/web" || c[0].Repo != "" {
		t.Fatalf("kept %v", c)
	}
}

// An editor the computer can install is chosen like one that is there: with your passkey, and only by a name it gave.
func TestAnEditorTheComputerInstallsAsksForThePasskey(t *testing.T) {
	t.Parallel()
	f := computers.Facts{SettingsSaid: &pb.MachineSettingsState{Installs: []string{"vscode"}}}
	for _, stepped := range []bool{false, true} {
		s, tb, _ := service(f, "computer", stepped)
		err := s.Set(t.Context(), who.Identity{}, "m", editor("vscode"))
		we, refused := errors.AsType[*wire.Error](err)
		if stepped != (err == nil) || refused && we.Reason != "passkey" {
			t.Errorf("stepped up %v: %v", stepped, err)
		}
		if got := computers.FactsOf(tb.machine()).Settings.GetEditor(); (got == "vscode") != stepped {
			t.Errorf("stepped up %v: kept %q", stepped, got)
		}
		if err := s.Set(t.Context(), who.Identity{}, "m", editor("code-server")); err == nil {
			t.Error("one it neither has nor installs was taken")
		}
	}
}
