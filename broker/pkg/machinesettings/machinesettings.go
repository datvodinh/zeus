// Package machinesettings is the broker's side of what you set for a computer on its page: it keeps what you chose,
// asks for your passkey where a setting reaches the computer itself, and tells the daemon. What holds there is the
// daemon's to say: a flag on the computer wins, and it refuses what it cannot check.
package machinesettings

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Host is what the settings need from the rest of the broker.
type Host interface {
	Audit(ctx context.Context, actor, action string, detail any)
	// The apps get the computer's current row from Changed.
	Changed(ctx context.Context, machine string)
	// ReplacePaused looks again for the threads that wait for a computer.
	ReplacePaused(ctx context.Context)
	// CloseEditors ends the editors open on a computer.
	CloseEditors(machine string)
}

// Service keeps the settings of every computer, in its facts.
type Service struct {
	auth   seam.StepUp
	online *computers.Online
	host   Host
	// get reads a computer that was not removed, merge writes some of its facts' keys; a test swaps both.
	get   func(ctx context.Context, machine string) (store.Machine, bool)
	merge func(ctx context.Context, machine string, patch map[string]any) error
	// locks holds one lock a computer: what is stored last is also what its daemon hears last.
	locks sync.Map
}

func New(q *store.Queries, a seam.StepUp, online *computers.Online, host Host) *Service {
	s := &Service{auth: a, online: online, host: host}
	s.get = func(ctx context.Context, machine string) (store.Machine, bool) {
		m, err := q.GetMachine(ctx, machine)
		return m, err == nil && m.Status != "revoked"
	}
	s.merge = func(ctx context.Context, machine string, patch map[string]any) error {
		b, err := json.Marshal(patch)
		if err != nil {
			return err
		}
		_, err = q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: machine, Patch: b})
		return err
	}
	return s
}

func (s *Service) lock(machine string) *sync.Mutex {
	l, _ := s.locks.LoadOrStore(machine, &sync.Mutex{})
	mu := l.(*sync.Mutex)
	mu.Lock()
	return mu
}

// Set changes the settings that are set in want. The computer hears it now if it is online, else when it comes back.
func (s *Service) Set(ctx context.Context, id who.Identity, machine string, want *pb.MachineSettings) error {
	defer s.lock(machine).Unlock()
	m, ok := s.get(ctx, machine)
	if !ok {
		return wire.Errf("not_found", "no such machine")
	}
	f := computers.FactsOf(m)
	if err := check(m, f, want); err != nil {
		return err
	}
	old := f.Settings
	if old == nil {
		old = &pb.MachineSettings{}
	}
	now := proto.CloneOf(old)
	if want.Editor != nil {
		now.Editor = want.Editor
	}
	if want.IdleMinutes != nil {
		now.IdleMinutes = want.IdleMinutes
	}
	if want.Desktops != nil {
		now.Desktops = want.Desktops
	}
	if want.Checkouts != nil {
		now.Checkouts = paths(want.Checkouts)
	}
	if proto.Equal(old, now) {
		return nil
	}
	changed := old.GetEditor() != now.GetEditor()
	if what := reaches(old, now); what != "" && !s.auth.SteppedUp(ctx, id) {
		return &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to " + what + " on " + m.Name, Reason: "passkey"}
	}
	patch := map[string]any{"settings": now}
	// Refused and placed elsewhere from here on, before the daemon has said that it stopped.
	if changed && !on(now) {
		patch["editor"] = false
	}
	if now.Desktops != nil && !*now.Desktops && f.Desktops {
		patch["desktops"], patch["harnesses"] = false, withDesktops(f.Harnesses, false)
	}
	if err := s.merge(ctx, machine, patch); err != nil {
		return err
	}
	detail := audited(m, want)
	if want.Editor != nil && slices.Contains(f.SettingsSaid.GetInstalls(), *want.Editor) {
		detail["installs"] = true
	}
	s.host.Audit(ctx, id.UserID, "machine.settings", detail)
	s.tell(ctx, machine, now)
	if changed && !on(now) {
		s.host.CloseEditors(machine)
	}
	s.host.Changed(ctx, machine)
	go s.host.ReplacePaused(context.WithoutCancel(ctx))
	return nil
}

// reaches is what a change turns on that reaches the computer itself, which asks for a passkey; "" for none.
func reaches(old, now *pb.MachineSettings) string {
	if on(now) && old.GetEditor() != now.GetEditor() {
		return "turn on the editor"
	}
	for _, c := range now.GetCheckouts().GetCheckouts() {
		if !slices.ContainsFunc(old.GetCheckouts().GetCheckouts(), func(o *pb.MachineCheckout) bool { return o.Path == c.Path }) {
			return "add a checkout"
		}
	}
	return ""
}

// paths keeps only the folders: the daemon says which repository each one is.
func paths(in *pb.MachineCheckouts) *pb.MachineCheckouts {
	out := &pb.MachineCheckouts{}
	for _, c := range in.GetCheckouts() {
		out.Checkouts = append(out.Checkouts, &pb.MachineCheckout{Path: c.Path})
	}
	return out
}

// withDesktops is a computer's agents with the computer-use agent, which needs a desktop to drive, or without it.
func withDesktops(harnesses []string, on bool) []string {
	out := slices.DeleteFunc(slices.Clone(harnesses), func(h string) bool { return h == "computer-use" })
	if on {
		out = append(out, "computer-use")
	}
	return out
}

func on(s *pb.MachineSettings) bool {
	return s.GetEditor() != "" && s.GetEditor() != computers.EditorOff
}

func audited(m store.Machine, want *pb.MachineSettings) map[string]any {
	d := map[string]any{"machine": m.ID, "name": m.Name}
	if want.Editor != nil {
		d["editor"] = *want.Editor
	}
	if want.IdleMinutes != nil {
		d["idle_minutes"] = *want.IdleMinutes
	}
	if want.Desktops != nil {
		d["desktops"] = *want.Desktops
	}
	if want.Checkouts != nil {
		all := []string{}
		for _, c := range want.Checkouts.Checkouts {
			all = append(all, c.Path)
		}
		d["checkouts"] = all
	}
	return d
}

func refuse(code, reason, words string) error {
	return &wire.Error{Code: code, Message: words, Reason: reason}
}

// check refuses what the computer would not take, by what its daemon last said.
func check(m store.Machine, f computers.Facts, want *pb.MachineSettings) error {
	said := f.SettingsSaid
	switch {
	case m.Role == "capability":
		return wire.Errf("bad_request", "a capability node has no settings")
	case said == nil, want.Desktops != nil && said.GetApplied().Desktops == nil, want.Checkouts != nil && said.GetApplied().Checkouts == nil:
		return refuse("unavailable", "version", m.Name+" takes settings after its daemon's next update")
	case said.Locked:
		return refuse("conflict", "locked", "settings are locked on "+m.Name)
	case want.Editor != nil && slices.Contains(said.Local, "editor"), want.IdleMinutes != nil && slices.Contains(said.Local, "idle"),
		want.Desktops != nil && slices.Contains(said.Local, "desktops"), want.Checkouts != nil && slices.Contains(said.Local, "checkouts"):
		return refuse("conflict", "local", "that is set on "+m.Name+" itself")
	case want.IdleMinutes != nil && !slices.Contains(computers.IdleMinutes, *want.IdleMinutes):
		return wire.Errf("bad_request", "idle sessions close after 5, 10, 30 or 60 minutes")
	case want.GetDesktops() && !said.DesktopsFound:
		return refuse("unavailable", "missing", "desktops need the sandbox sidecar, and Docker or Podman running, on "+m.Name)
	case want.Checkouts != nil && !plausible(want.Checkouts):
		return wire.Errf("bad_request", "give the whole path of each folder, once, and at most %d", computers.MaxCheckouts)
	case want.Editor == nil || *want.Editor == computers.EditorOff:
		return nil
	case !slices.Contains(computers.Editors, *want.Editor):
		return wire.Errf("bad_request", "no such editor")
	case !slices.Contains(said.Editors, *want.Editor) && !slices.Contains(said.Installs, *want.Editor):
		return refuse("unavailable", "missing", *want.Editor+" is not installed on "+m.Name)
	}
	return nil
}

// plausible says that every checkout is a whole path of Linux, macOS or Windows; its daemon checks what is there.
func plausible(in *pb.MachineCheckouts) bool {
	seen := map[string]bool{}
	for _, c := range in.Checkouts {
		p := c.GetPath()
		whole := strings.HasPrefix(p, "/") || wholeOnWindows.MatchString(p)
		if !whole || seen[p] || len([]rune(p)) > computers.MaxPath || strings.ContainsFunc(p, unicode.IsControl) {
			return false
		}
		seen[p] = true
	}
	return len(in.Checkouts) <= computers.MaxCheckouts
}

var wholeOnWindows = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

func (s *Service) tell(ctx context.Context, machine string, all *pb.MachineSettings) {
	if d := s.online.Get(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_MachineSettings{MachineSettings: all}})
	}
}

// Online tells a computer that comes back everything you chose, also that you chose nothing.
func (s *Service) Online(ctx context.Context, d *computers.Machine) {
	defer s.lock(d.ID).Unlock()
	m, ok := s.get(ctx, d.ID)
	if !ok {
		return
	}
	all := computers.FactsOf(m).Settings
	if all == nil {
		all = &pb.MachineSettings{}
	}
	s.tell(ctx, d.ID, all)
}

// Report keeps what holds on a computer, as its daemon says, and whether it offers an editor.
func (s *Service) Report(ctx context.Context, d *computers.Machine, said *pb.MachineSettingsState) {
	defer s.lock(d.ID).Unlock()
	m, ok := s.get(ctx, d.ID)
	if !ok || s.online.Get(d.ID) != d {
		return
	}
	f, now := computers.FactsOf(m), computers.CheckedSettings(said)
	patch := map[string]any{"settingsSaid": now, "editor": on(now.GetApplied())}
	desks, repos := f.Desktops, f.Repos
	if a := now.GetApplied(); a.GetCheckouts() != nil {
		repos = []string{}
		for _, c := range a.Checkouts.Checkouts {
			repos = append(repos, c.Repo)
		}
		patch["repos"] = repos
	}
	if a := now.GetApplied(); a != nil && a.Desktops != nil {
		if desks = *a.Desktops; desks != f.Desktops {
			patch["desktops"], patch["harnesses"] = desks, withDesktops(f.Harnesses, desks)
		}
	}
	if f.Editor == patch["editor"] && f.Desktops == desks && slices.Equal(f.Repos, repos) && proto.Equal(f.SettingsSaid, now) {
		return
	}
	if err := s.merge(ctx, d.ID, patch); err == nil {
		s.host.Changed(ctx, d.ID)
		go s.host.ReplacePaused(context.WithoutCancel(ctx))
	}
}
