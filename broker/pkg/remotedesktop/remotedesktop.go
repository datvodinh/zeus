// Package remotedesktop is the broker's side of each computer's remote desktop that needs no media process: your
// switch, where its daemon says it stands, and its newest still, kept in memory only and never stored (spec D27).
package remotedesktop

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Prefix starts a remote desktop's id, remote:<machine>, on the wire.
const Prefix = "remote:"

// Machine is the computer a remote desktop's id names, and whether it is one.
func Machine(desktop string) (string, bool) {
	m, ok := strings.CutPrefix(desktop, Prefix)
	return m, ok && m != ""
}

// Viewer is an app that reads a remote desktop's still.
type Viewer interface {
	ViewerID() string
	Push(ctx context.Context, ev *pb.Event) error
}

// Host is what the switch needs from the rest of the broker.
type Host interface {
	Audit(ctx context.Context, actor, action string, detail any)
	// The apps get the computer's current row from Changed.
	Changed(ctx context.Context, machine string)
}

// Service keeps the remote desktops.
type Service struct {
	// Media is the media process; Workspace the fingerprint of the CA whose machine certificates may link to it.
	Media     Media
	Workspace string

	pool   *pgxpool.Pool
	q      *store.Queries
	auth   seam.StepUp
	online *computers.Online
	host   Host

	mu       sync.Mutex
	live     map[string]*live             // machine -> as its daemon last said
	watchers map[string]map[string]Viewer // machine -> viewer id -> the apps reading its still

	sessMu   sync.Mutex
	sessions map[string]*session // machine -> its video session
}

type live struct {
	state, reason string
	still         *pb.ScreenFrame
	at            time.Time
}

func New(pool *pgxpool.Pool, q *store.Queries, a seam.StepUp, online *computers.Online, host Host) *Service {
	return &Service{
		pool: pool, q: q, auth: a, online: online, host: host,
		live: map[string]*live{}, watchers: map[string]map[string]Viewer{}, sessions: map[string]*session{},
	}
}

// Switch turns a computer's remote desktop on (your passkey in the last minutes) or off (no passkey; ends what it
// showed). The computer hears it now if it is online, else when it comes back.
func (s *Service) Switch(ctx context.Context, id who.Identity, machine string, on bool) error {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	f := computers.FactsOf(m)
	if on && !f.Remote {
		return &wire.Error{Code: "unavailable", Message: m.Name + " has no remote desktop: its daemon runs without a capture helper", Reason: "helper"}
	}
	if f.RemoteOn == on {
		return nil
	}
	if on && !s.auth.SteppedUp(ctx, id) {
		return &wire.Error{Code: "forbidden", Message: "confirm with your passkey to let your devices see and drive " + m.Name, Reason: "passkey"}
	}
	f.RemoteOn = on
	b, _ := json.Marshal(f)
	if _, err := s.pool.Exec(ctx, `UPDATE machines SET facts = $2 WHERE id = $1`, machine, b); err != nil {
		return err
	}
	s.host.Audit(ctx, id.UserID, "machine.remote_desktop", map[string]any{"machine": m.Name, "on": on})
	s.mu.Lock()
	delete(s.live, machine)
	s.mu.Unlock()
	if !on {
		s.end(ctx, machine)
	}
	s.tell(ctx, machine, on)
	s.host.Changed(ctx, machine)
	return nil
}

// Online tells a computer that comes back that its remote desktop is on.
func (s *Service) Online(ctx context.Context, d *computers.Machine) {
	if m, err := s.q.GetMachine(ctx, d.ID); err == nil && computers.FactsOf(m).RemoteOn {
		s.tell(ctx, d.ID, true)
	}
}

func (s *Service) tell(ctx context.Context, machine string, on bool) {
	if d := s.online.Get(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RemoteSwitch{RemoteSwitch: &pb.RemoteSwitch{On: on}}})
	}
}

// Gone forgets what a computer that went offline said, and its still, and ends its session.
func (s *Service) Gone(ctx context.Context, machine string) {
	s.end(ctx, machine)
	s.mu.Lock()
	_, had := s.live[machine]
	delete(s.live, machine)
	s.mu.Unlock()
	if had {
		s.host.Changed(ctx, machine)
	}
}

// Report keeps where a computer's remote desktop stands, as its daemon says.
func (s *Service) Report(ctx context.Context, machine string, r *pb.RemoteReport) {
	s.mu.Lock()
	l := s.entry(machine)
	changed := l.state != r.State || l.reason != r.Reason
	l.state, l.reason = r.State, r.Reason
	if r.State == "off" {
		l.still = nil
	}
	s.mu.Unlock()
	if changed {
		s.host.Changed(ctx, machine)
	}
}

// Still keeps a computer's newest still and hands it to the apps reading it. A still while the switch is off is
// dropped, so a late one cannot outlive turning it off.
func (s *Service) Still(ctx context.Context, machine string, f *pb.ScreenFrame) {
	if m, err := s.q.GetMachine(ctx, machine); err != nil || !computers.FactsOf(m).RemoteOn {
		return
	}
	still := &pb.ScreenFrame{Desktop: Prefix + machine, Jpeg: f.Jpeg, Width: f.Width, Height: f.Height, Thumb: true}
	s.mu.Lock()
	l := s.entry(machine)
	l.still, l.at = still, time.Now()
	vs := s.viewers(machine)
	s.mu.Unlock()
	for _, v := range vs {
		_ = v.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: still}})
	}
	s.host.Changed(ctx, machine)
}

// Watch has an app read a computer's still (on), the newest at once and each one after, or stop.
func (s *Service) Watch(ctx context.Context, v Viewer, machine string, on bool) {
	s.mu.Lock()
	if !on {
		delete(s.watchers[machine], v.ViewerID())
		s.mu.Unlock()
		return
	}
	if s.watchers[machine] == nil {
		s.watchers[machine] = map[string]Viewer{}
	}
	s.watchers[machine][v.ViewerID()] = v
	var still *pb.ScreenFrame
	if l := s.live[machine]; l != nil {
		still = l.still
	}
	s.mu.Unlock()
	if still != nil {
		_ = v.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: still}})
	}
}

// ViewerGone forgets an app that disconnected, and takes it off the remote desktops it watched.
func (s *Service) ViewerGone(v Viewer) {
	s.mu.Lock()
	for _, w := range s.watchers {
		delete(w, v.ViewerID())
	}
	s.mu.Unlock()
	go s.leaveAll(context.Background(), v)
}

// View is a computer's remote desktop for its row: nil when its daemon has no capture helper.
func (s *Service) View(machine string, f computers.Facts, online bool) *pb.RemoteDesktop {
	if !f.Remote {
		return nil
	}
	r := &pb.RemoteDesktop{State: "off", Driver: "none", Codecs: f.RemoteCodecs}
	if !f.RemoteOn {
		return r
	}
	if !online {
		r.State, r.Reason = "unavailable", "away"
		return r
	}
	s.mu.Lock()
	l := s.live[machine]
	if l != nil {
		cp := *l
		l = &cp
	}
	s.mu.Unlock()
	switch {
	case l == nil || l.state == "" || l.state == "off":
		// On, and the computer has not shown a still yet: on a Mac it waits for Screen Recording.
		r.State = "allow"
	default:
		r.State, r.Reason = l.state, l.reason
	}
	if l != nil && l.still != nil {
		r.StillMs = l.at.UnixMilli()
	}
	var driven bool
	if r.Viewers, driven = s.watching(machine); driven {
		r.Driver = "you"
	}
	return r
}

func (s *Service) entry(machine string) *live {
	l := s.live[machine]
	if l == nil {
		l = &live{}
		s.live[machine] = l
	}
	return l
}

func (s *Service) viewers(machine string) []Viewer {
	out := make([]Viewer, 0, len(s.watchers[machine]))
	for _, v := range s.watchers[machine] {
		out = append(out, v)
	}
	return out
}
