// Package snapshots is the broker's side of the pictures of a computer's own screen: your switch, where its daemon
// says it stands, and the newest picture, in memory only until it goes off, the computer is removed or the broker
// restarts. Only when it was taken is stored, so a phone knows its own copy still stands.
package snapshots

import (
	"context"
	"slices"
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

// maxPicture is the largest picture kept, in bytes: it sits in memory for each computer.
const maxPicture = 2 << 20

// Prefix starts a computer's snapshot id, snapshot:<machine>, on the wire.
const Prefix = "snapshot:"

// Machine is the computer a snapshot id names, and whether it is one.
func Machine(desktop string) (string, bool) {
	m, ok := strings.CutPrefix(desktop, Prefix)
	if !ok || m == "" {
		return "", false
	}
	return m, true
}

// Reasons is every reason a computer may give for not taking pictures.
var Reasons = []string{"platform", "display", "wayland", "permission", "away"}

// Viewer is an app that reads a computer's newest picture.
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

// Service keeps the pictures.
type Service struct {
	q      *store.Queries
	auth   seam.StepUp
	online *computers.Online
	host   Host
	// facts reads a computer's stored facts; a test swaps it for a table.
	facts func(ctx context.Context, machine string) (computers.Facts, bool)
	// setOn stores the switch and clears when the newest picture was taken; stamp stores that time while it is on.
	setOn func(ctx context.Context, machine string, on bool) error
	stamp func(ctx context.Context, machine string, ms int64) error

	mu       sync.Mutex
	live     map[string]*live
	watchers map[string]map[string]Viewer // machine -> viewer id -> the apps reading its picture
	turns    map[string]int               // machine -> how often its switch was turned off
}

type live struct {
	state, reason string
	still         *pb.ScreenFrame
	at            time.Time
}

func New(pool *pgxpool.Pool, q *store.Queries, a seam.StepUp, online *computers.Online, host Host) *Service {
	s := &Service{
		q: q, auth: a, online: online, host: host,
		live: map[string]*live{}, watchers: map[string]map[string]Viewer{}, turns: map[string]int{},
	}
	s.facts = func(ctx context.Context, machine string) (computers.Facts, bool) {
		m, err := q.GetMachine(ctx, machine)
		return computers.FactsOf(m), err == nil
	}
	s.setOn = func(ctx context.Context, machine string, on bool) error {
		_, err := pool.Exec(ctx, `UPDATE machines SET facts = jsonb_set(facts, '{snapshotsOn}', to_jsonb($2::boolean)) - 'snapshotsStillMs' WHERE id = $1`, machine, on)
		return err
	}
	s.stamp = func(ctx context.Context, machine string, ms int64) error {
		_, err := pool.Exec(ctx, `UPDATE machines SET facts = jsonb_set(facts, '{snapshotsStillMs}', to_jsonb($2::bigint)) WHERE id = $1 AND facts->'snapshotsOn' = 'true'`, machine, ms)
		return err
	}
	return s
}

// Switch turns a computer's pictures on (your passkey in the last minutes) or off (no passkey; the newest picture is
// forgotten at once and every app is told through the row). The computer hears it now if it is online, else when it
// comes back.
func (s *Service) Switch(ctx context.Context, id who.Identity, machine string, on bool) error {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	f := computers.FactsOf(m)
	if on && !f.Snapshots {
		return &wire.Error{Code: "unavailable", Message: m.Name + " cannot take pictures of its screen", Reason: reasonOr(f.SnapshotsWhy)}
	}
	if f.SnapshotsOn == on {
		return nil
	}
	if on && !s.auth.SteppedUp(ctx, id) {
		return &wire.Error{Code: "forbidden", Message: "confirm with your passkey to keep pictures of " + m.Name + "'s screen", Reason: "passkey"}
	}
	if err := s.store(ctx, machine, on); err != nil {
		return err
	}
	s.host.Audit(ctx, id.UserID, "machine.screen_snapshots", map[string]any{"machine": m.Name, "on": on})
	s.tell(ctx, machine, on)
	s.host.Changed(ctx, machine)
	return nil
}

// store writes the switch and then forgets the picture. In this order nothing outlives it: a picture that read the
// switch before the write is forgotten or refused by turns, and one that reads it after finds it off.
func (s *Service) store(ctx context.Context, machine string, on bool) error {
	if err := s.setOn(ctx, machine, on); err != nil {
		return err
	}
	s.forget(machine)
	return nil
}

// forget drops the newest picture and the daemon's last word; a picture already on its way is refused by turns.
func (s *Service) forget(machine string) {
	s.mu.Lock()
	s.turns[machine]++
	delete(s.live, machine)
	s.mu.Unlock()
}

// Forget drops everything held for a computer that was removed.
func (s *Service) Forget(ctx context.Context, machine string) {
	s.forget(machine)
	s.mu.Lock()
	delete(s.watchers, machine)
	s.mu.Unlock()
	s.host.Changed(ctx, machine)
}

// Online tells a computer that comes back that its pictures are on. Its daemon stopped when the connection ended, so
// one switched off meanwhile stays stopped.
func (s *Service) Online(ctx context.Context, d *computers.Machine) {
	if f, ok := s.facts(ctx, d.ID); ok && f.SnapshotsOn {
		s.tell(ctx, d.ID, true)
	}
}

func (s *Service) tell(ctx context.Context, machine string, on bool) {
	if d := s.online.Get(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_SnapshotSwitch{SnapshotSwitch: &pb.SnapshotSwitch{On: on}}})
	}
}

// Gone forgets what a computer that went offline said but keeps its newest picture: its age grows.
func (s *Service) Gone(ctx context.Context, machine string) {
	s.mu.Lock()
	l := s.live[machine]
	had := l != nil && (l.state != "" || l.reason != "")
	if had {
		l.state, l.reason = "", ""
	}
	s.mu.Unlock()
	if had {
		s.host.Changed(ctx, machine)
	}
}

// Report keeps where a computer's pictures stand, as its daemon says.
func (s *Service) Report(ctx context.Context, machine string, r *pb.SnapshotReport) {
	if f, ok := s.facts(ctx, machine); !ok || !f.SnapshotsOn {
		return
	}
	state, reason := "on", ""
	if r.State == "unavailable" {
		state, reason = "unavailable", reasonOr(r.Reason)
	}
	s.mu.Lock()
	l := s.entry(machine)
	changed := l.state != state || l.reason != reason
	l.state, l.reason = state, reason
	s.mu.Unlock()
	if changed {
		s.host.Changed(ctx, machine)
	}
}

// Still keeps a computer's newest picture, whatever machine its desktop string names, and hands it to the apps
// reading it. A picture while the switch is off is dropped, so a late one cannot outlive turning it off.
func (s *Service) Still(ctx context.Context, machine string, f *pb.ScreenFrame) {
	s.mu.Lock()
	turn := s.turns[machine]
	s.mu.Unlock()
	if cf, ok := s.facts(ctx, machine); !ok || !cf.SnapshotsOn || len(f.Jpeg) == 0 || len(f.Jpeg) > maxPicture {
		return
	}
	at := time.Now()
	still := &pb.ScreenFrame{Desktop: Prefix + machine, Jpeg: f.Jpeg, Width: f.Width, Height: f.Height, Thumb: true}
	s.mu.Lock()
	if s.turns[machine] != turn {
		s.mu.Unlock()
		return
	}
	l := s.entry(machine)
	l.still, l.at = still, at
	if l.state == "" || l.state == "unavailable" {
		l.state, l.reason = "on", ""
	}
	vs := s.viewers(machine)
	s.mu.Unlock()
	// Best effort: without it a phone drops its copy after the broker restarts.
	_ = s.stamp(ctx, machine, at.UnixMilli())
	for _, v := range vs {
		_ = v.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: still}})
	}
	s.host.Changed(ctx, machine)
}

// Watch has an app read a computer's newest picture (on), at once and each one after, or stop.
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

// ViewerGone takes an app that disconnected off every picture it read.
func (s *Service) ViewerGone(v Viewer) {
	s.mu.Lock()
	for _, w := range s.watchers {
		delete(w, v.ViewerID())
	}
	s.mu.Unlock()
}

// View is a computer's pictures for its row: nil when its daemon does not say it can take them.
func (s *Service) View(machine string, f computers.Facts, online bool) *pb.ScreenSnapshots {
	if !f.Snapshots && f.SnapshotsWhy == "" {
		return nil
	}
	if !f.Snapshots {
		return &pb.ScreenSnapshots{State: "unavailable", Reason: f.SnapshotsWhy}
	}
	if !f.SnapshotsOn {
		return &pb.ScreenSnapshots{State: "off"}
	}
	s.mu.Lock()
	var cp live
	if l := s.live[machine]; l != nil {
		cp = *l
	}
	s.mu.Unlock()
	r := &pb.ScreenSnapshots{State: "on", StillMs: f.SnapshotsStillMs}
	switch {
	case !online:
		r.State, r.Reason = "unavailable", "away"
	case cp.state == "unavailable":
		r.State, r.Reason = "unavailable", cp.reason
	}
	if cp.still != nil {
		r.StillMs = cp.at.UnixMilli()
	}
	return r
}

func reasonOr(r string) string {
	if slices.Contains(Reasons, r) {
		return r
	}
	return "platform"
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
