// Package settings is what this computer's owner set for it on its page in the apps. It takes names and numbers from
// the broker, never a command, and starts only a tool found on this computer, or VS Code, which it installs once that is
// chosen. A flag the daemon was started with wins over the page, and -lock-settings takes nothing from it.
package settings

import (
	"context"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/editor"
	"example.com/app/worker/daemon/editor/vscode"
)

// DefaultIdle is how long a session may sit idle when nobody chose a time.
const DefaultIdle = 10 * time.Minute

// commands are the editors a name may start. VS Code's own server wants Microsoft's license accepted: the app says so
// before a person chooses it.
var commands = map[string][]string{
	"code-server":       {"code-server"},
	"openvscode-server": {"openvscode-server"},
	vscodeName:          {"code", "serve-web", "--accept-server-license-terms"},
}

// Local is what this computer itself says, by the daemon's flags.
type Local struct {
	// Editor and Idle hold when EditorSet and IdleSet say their flag was given.
	Editor    []string
	EditorSet bool
	Idle      time.Duration
	IdleSet   bool
	// Sidecar starts an agent's desktop; it holds when SidecarSet says that its flag was given.
	Sidecar    []string
	SidecarSet bool
	// Checkouts are the named ones flags gave. With one, the page's are not used.
	Checkouts map[string]string
	// Lock takes no setting from the page.
	Lock bool
}

// Config is what the settings need from the daemon.
type Config struct {
	Local Local
	// File keeps what was chosen, so a start with the broker away holds the same.
	File string
	// Has says whether a program is on this computer; nil looks on the PATH.
	Has func(program string) bool
	// Engine says whether containers run here; nil asks Docker and Podman.
	Engine func() bool
	// VSCode installs VS Code here when it is chosen and missing; nil installs nothing.
	VSCode *vscode.CLI
	// EditorOff ends the editors that are open.
	EditorOff func()
	// Report tells the broker what holds. It may wait for the connection.
	Report func(ctx context.Context, s *pb.MachineSettingsState)
	Log    *slog.Logger
}

// Service holds the settings. The daemon's parts ask it at the moment they use one.
type Service struct {
	cfg Config

	mu     sync.Mutex
	chosen *pb.MachineSettings
	// found are the commands of the editors that are here, by name.
	found map[string][]string
	// installing: VS Code is on its way. tried is when that last began, failed why it did not come.
	installing bool
	tried      time.Time
	failed     string
	// desks: desktops can run here. held and refused are what the chosen checkouts came to.
	desks         bool
	held, refused map[string]string

	// telling sends one report at a time, so the broker never ends with an older one; said is the last it got.
	telling sync.Mutex
	said    *pb.MachineSettingsState
}

// New reads what was chosen before.
func New(cfg Config) *Service {
	if cfg.Has == nil {
		cfg.Has = func(program string) bool { _, err := exec.LookPath(program); return err == nil }
	}
	if cfg.Engine == nil {
		cfg.Engine = engineAnswers
	}
	s := &Service{cfg: cfg, chosen: &pb.MachineSettings{}}
	if b, err := os.ReadFile(cfg.File); err == nil && !cfg.Local.Lock {
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(b, s.chosen); err != nil {
			cfg.Log.Warn("the settings kept here could not be read", "err", err)
			s.chosen = &pb.MachineSettings{}
		}
	}
	s.look()
	return s
}

// Take holds everything the broker says you chose, from now on. It never waits for the broker.
func (s *Service) Take(ctx context.Context, all *pb.MachineSettings) {
	if !s.cfg.Local.Lock {
		held, refused := s.checkouts(all.GetCheckouts())
		s.mu.Lock()
		if all.GetEditor() != s.chosen.GetEditor() {
			s.tried, s.failed = time.Time{}, ""
		}
		s.chosen, s.held, s.refused = proto.CloneOf(all), held, refused
		off := s.editor() == nil
		s.mu.Unlock()
		s.install(ctx)
		if err := s.keep(all); err != nil {
			s.cfg.Log.Warn("the settings were not kept here", "err", err)
		}
		if off {
			s.cfg.EditorOff()
		}
	}
	go s.report(ctx, true)
}

func (s *Service) keep(all *pb.MachineSettings) error {
	b, err := protojson.Marshal(all)
	if err != nil {
		return err
	}
	tmp := s.cfg.File + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.cfg.File)
}

// Watch looks for the tools again every so often, and tells the broker when that changed something.
func (s *Service) Watch(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.look()
			s.install(ctx)
			s.report(ctx, false)
		}
	}
}

// report sends what holds; unless asked it says nothing twice.
func (s *Service) report(ctx context.Context, asked bool) {
	s.telling.Lock()
	defer s.telling.Unlock()
	now := s.State()
	if ctx.Err() != nil || (!asked && proto.Equal(now, s.said)) {
		return
	}
	s.said = now
	s.cfg.Report(ctx, now)
}

func (s *Service) look() {
	found := map[string][]string{}
	for n, c := range commands {
		if editor.Runs(c) && s.cfg.Has(c[0]) {
			found[n] = c
		}
	}
	if own := s.cfg.VSCode; found[vscodeName] == nil && own != nil && own.Installed() {
		found[vscodeName] = append([]string{own.Path()}, commands[vscodeName][1:]...)
	}
	desks := s.cfg.Has(sidecar) && s.cfg.Engine()
	s.mu.Lock()
	chosen := s.chosen
	s.mu.Unlock()
	held, refused := s.checkouts(chosen.GetCheckouts())
	s.mu.Lock()
	defer s.mu.Unlock()
	s.found, s.desks = found, desks
	// A choice taken meanwhile was looked at when it came.
	if s.chosen == chosen {
		s.held, s.refused = held, refused
	}
}

// Editor is the command of the editor this computer offers now, nil for none.
func (s *Service) Editor() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.editor()
}

func (s *Service) editor() []string {
	if s.cfg.Local.EditorSet {
		if c := s.cfg.Local.Editor; len(c) > 0 && editor.Runs(c) && s.cfg.Has(c[0]) {
			return c
		}
		return nil
	}
	return s.found[s.chosen.GetEditor()]
}

// Idle is how long a session may sit idle from now.
func (s *Service) Idle() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.idle()
}

func (s *Service) idle() time.Duration {
	if s.cfg.Local.IdleSet {
		return s.cfg.Local.Idle
	}
	if m := s.chosen.GetIdleMinutes(); slices.Contains(computers.IdleMinutes, m) {
		return time.Duration(m) * time.Minute
	}
	return DefaultIdle
}

// State is what holds here, as the broker is told in the hello and after each change.
func (s *Service) State() *pb.MachineSettingsState {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.editorName()
	minutes := int32((s.idle() + time.Minute - 1) / time.Minute)
	desks := len(s.sidecar()) > 0
	st := &pb.MachineSettingsState{
		Applied: &pb.MachineSettings{Editor: &name, IdleMinutes: &minutes, Desktops: &desks, Checkouts: &pb.MachineCheckouts{}},
		Editors: s.names(), Installs: s.installs(), DesktopsFound: s.desks, Locked: s.cfg.Local.Lock, Errors: map[string]string{},
	}
	if s.cfg.Local.EditorSet {
		st.Local = append(st.Local, "editor")
	}
	if s.cfg.Local.IdleSet {
		st.Local = append(st.Local, "idle")
	}
	if s.cfg.Local.SidecarSet {
		st.Local = append(st.Local, "desktops")
	}
	held := s.held
	if len(s.cfg.Local.Checkouts) > 0 {
		st.Local, held = append(st.Local, "checkouts"), s.cfg.Local.Checkouts
	} else {
		for p, why := range s.refused {
			st.Errors["checkouts:"+p] = why
		}
	}
	for _, repo := range slices.Sorted(maps.Keys(held)) {
		st.Applied.Checkouts.Checkouts = append(st.Applied.Checkouts.Checkouts, &pb.MachineCheckout{Repo: repo, Path: held[repo]})
	}
	if !s.cfg.Local.SidecarSet && s.chosen.GetDesktops() && !s.desks {
		st.Errors["desktops"] = "this machine needs the sandbox sidecar, and Docker or Podman running"
	}
	if why := s.missing(); why != "" {
		st.Errors["editor"] = why
	}
	if m := s.chosen.GetIdleMinutes(); !s.cfg.Local.IdleSet && m != 0 && !slices.Contains(computers.IdleMinutes, m) {
		st.Errors["idle"] = "this machine does not know that time"
	}
	return st
}

// names are the editors that are here, in the order the page lists them.
func (s *Service) names() []string {
	return slices.DeleteFunc(slices.Clone(computers.Editors), func(n string) bool { return s.found[n] == nil })
}

// missing is why the chosen editor does not hold here, "" where it does or is on its way.
func (s *Service) missing() string {
	e := s.chosen.GetEditor()
	switch {
	case s.cfg.Local.EditorSet, e == "", e == computers.EditorOff, s.found[e] != nil:
		return ""
	case e == vscodeName && s.installing:
		return ""
	case e == vscodeName && s.failed != "":
		return "VS Code could not be installed: " + s.failed
	}
	return e + " was not found on this machine"
}

// editorName is the offered editor's name, or its program's for one a flag gave that has no name here.
func (s *Service) editorName() string {
	c := s.editor()
	if c == nil {
		return computers.EditorOff
	}
	program := strings.TrimSuffix(filepath.Base(c[0]), ".exe")
	for n, known := range commands {
		if known[0] == program {
			return n
		}
	}
	return program
}
