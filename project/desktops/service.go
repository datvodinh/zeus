// Package desktops is the screens: agents' sandbox desktops, which a person only watches, and real screens, which a
// person may also drive.
package desktops

import (
	"context"
	"sync"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/seam"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Viewer is one connected app: it watches screens and may drive one.
type Viewer interface {
	ViewerID() string
	Who() who.Identity
	Push(ctx context.Context, ev *pb.Event) error
}

// Facts is what a computer can do with screens, and what you allowed.
type Facts struct {
	// Desktops: it runs sandbox desktops. HostScreen: its daemon can show its real screen.
	Desktops, HostScreen bool
	// HostOn: you turned the real screen on. AgentsOnHost: agents may drive it.
	HostOn, AgentsOnHost bool
}

// Host is what desktops needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	Facts(m store.Machine) Facts
	// Run is a run and its thread, wherever their records are kept.
	Run(ctx context.Context, id string) (store.Run, store.Thread, error)
	// KeepCover stores a cover frame as its thread's cover.
	KeepCover(ctx context.Context, f *pb.ScreenFrame)
}

// Config is the part of the broker's settings desktops reads.
type Config struct {
	// HandBack is how long a real screen you drove waits for you before it goes back to its agent.
	HandBack time.Duration
}

// machineStore is the part of the store desktops reads.
type machineStore interface {
	GetMachine(ctx context.Context, id string) (store.Machine, error)
	ListMachines(ctx context.Context) ([]store.Machine, error)
}

type Service struct {
	cfg    Config
	q      machineStore
	auth   seam.StepUp
	online *computers.Online
	host   Host

	// emitMu keeps desktop.changed in the order the desks changed, so the last one says where a desk stands.
	emitMu sync.Mutex

	mu       sync.Mutex
	watchers map[string]map[Viewer]watchMode // desktop -> the apps watching it
	driving  map[string]Viewer               // real screen -> the app that took it over
	desks    map[string]*pb.Desktop          // desktop -> as its daemon last reported it
	handBack map[string]*time.Timer          // desktop -> its pending hand-back
}

func New(cfg Config, q *store.Queries, a seam.StepUp, online *computers.Online, host Host) *Service {
	return &Service{
		cfg: cfg, q: q, auth: a, online: online, host: host,
		watchers: map[string]map[Viewer]watchMode{}, driving: map[string]Viewer{}, desks: map[string]*pb.Desktop{}, handBack: map[string]*time.Timer{},
	}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// ViewerGone forgets an app that disconnected. It returns the desktops it watched and the ones it drove.
func (s *Service) ViewerGone(a Viewer) (watched, drove []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, ws := range s.watchers {
		if _, ok := ws[a]; ok {
			delete(ws, a)
			watched = append(watched, key)
		}
	}
	for key, by := range s.driving {
		if by == a {
			drove = append(drove, key)
		}
	}
	return watched, drove
}

// Driving reports whether you drive a desktop now.
func (s *Service) Driving(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, you := s.driving[key]
	return you
}

// HostSwitched follows a change of a computer's real-screen switches: turning the screen off hands it back and
// closes it, turning agents off takes it from the one using it.
func (s *Service) HostSwitched(ctx context.Context, machine string, screenOff, agentsOff bool) {
	key := HostID(machine)
	d := s.online.Get(machine)
	switch {
	case screenOff:
		s.mu.Lock()
		delete(s.driving, key)
		if t := s.handBack[key]; t != nil {
			t.Stop()
			delete(s.handBack, key)
		}
		s.mu.Unlock()
		if d != nil {
			_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DesktopClose{DesktopClose: &pb.DesktopClose{Desktop: key}}})
		}
	case agentsOff && d != nil:
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: key, Action: "release"}}})
	}
}
