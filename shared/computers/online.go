// Package computers is what both sides know about your computers: the ones connected right now, what each one
// reported about itself, and which may host a project's coordinator.
package computers

import (
	"context"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

// Link is the way to one connected computer: events go down it, and it can be closed. It is the daemon's socket
// where the computer is connected to this process, and a relayed path where it is connected somewhere else.
type Link interface {
	Push(ctx context.Context, ev *pb.Event) error
	Close(reason string)
}

// Machine is one connected computer's daemon session.
type Machine struct {
	ID   string
	Conn Link
	// Connected is when this session said hello.
	Connected time.Time
	// Box is the key this computer takes sealed messages on, with its certificate; nil for a daemon too old to have one.
	Box *pb.BoxKey
	// Version is what its daemon said it runs; empty where only the broker knows.
	Version string

	mu       sync.Mutex
	name     string
	lastSeen time.Time
	load     *pb.MachineLoad
	setup    []*pb.SetupItem
}

func NewMachine(id, name string, conn Link) *Machine {
	now := time.Now()
	return &Machine{ID: id, name: name, Conn: conn, Connected: now, lastSeen: now}
}

// Name is what the computer is called now: you can rename it while it stays connected.
func (m *Machine) Name() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.name
}

// Rename gives the connected session the name you gave the computer.
func (m *Machine) Rename(name string) {
	m.mu.Lock()
	m.name = name
	m.mu.Unlock()
}

// Seen records that the computer just spoke.
func (m *Machine) Seen() {
	m.mu.Lock()
	m.lastSeen = time.Now()
	m.mu.Unlock()
}

// LastSeen is when the computer last spoke.
func (m *Machine) LastSeen() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastSeen
}

// SetLoad keeps how busy the computer said it is; a heartbeat without one changes nothing.
func (m *Machine) SetLoad(l *pb.MachineLoad) {
	if l == nil {
		return
	}
	m.mu.Lock()
	m.load = l
	m.mu.Unlock()
}

// Load is how busy the computer last said it is; nil before it said so.
func (m *Machine) Load() *pb.MachineLoad {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.load
}

// SetSetup keeps the computer's Finish setup list and reports whether it differs from the one kept before.
func (m *Machine) SetSetup(items []*pb.SetupItem) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	same := len(items) == len(m.setup)
	for i := 0; same && i < len(items); i++ {
		same = proto.Equal(items[i], m.setup[i])
	}
	m.setup = items
	return !same
}

// Setup is the computer's Finish setup list as it last said; nil when nothing is left or it never said.
func (m *Machine) Setup() []*pb.SetupItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.setup
}

// Online is the set of connected computers, by machine id. Safe for concurrent use.
type Online struct {
	mu    sync.Mutex
	m     map[string]*Machine
	left  map[string]time.Time // machine -> when its last session ended, while it is away
	came  chan struct{}        // closed, and made anew, each time a session is added
	now   func() time.Time
	since time.Time // from then on it is known here who is connected
}

func NewOnline() *Online { return NewOnlineAt(time.Now) }

// NewOnlineAt is NewOnline by another clock.
func NewOnlineAt(now func() time.Time) *Online {
	return &Online{m: map[string]*Machine{}, left: map[string]time.Time{}, came: make(chan struct{}), now: now, since: now()}
}

// Add records a session and returns the one it replaces, if any.
func (o *Online) Add(d *Machine) (prev *Machine) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if p := o.m[d.ID]; p != nil && p != d {
		prev = p
	}
	o.m[d.ID] = d
	delete(o.left, d.ID)
	close(o.came)
	o.came = make(chan struct{})
	return prev
}

// Remove forgets a session. It reports false when a newer session already took its place.
func (o *Online) Remove(d *Machine) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.m[d.ID] != d {
		return false
	}
	delete(o.m, d.ID)
	o.left[d.ID] = o.now()
	return true
}

// AwayFor is how long a machine has been away without a break, as far as it is known here: one that never came is away
// since this set was made. ok is false while it is connected.
func (o *Online) AwayFor(id string) (time.Duration, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.m[id] != nil {
		return 0, false
	}
	at, ok := o.left[id]
	if !ok {
		at = o.since
	}
	return o.now().Sub(at), true
}

// Get is the session of a machine, or nil when it is offline.
func (o *Online) Get(id string) *Machine {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.m[id]
}

// Wait is the session of a machine once it is connected: the one it has now, or the one it connects with before ctx
// ends. Nil when it does not connect in time. A computer that was just approved connects a moment later.
func (o *Online) Wait(ctx context.Context, id string) *Machine {
	for {
		o.mu.Lock()
		d, came := o.m[id], o.came
		o.mu.Unlock()
		if d != nil {
			return d
		}
		select {
		case <-ctx.Done():
			return nil
		case <-came:
		}
	}
}

// Is reports whether a machine is connected.
func (o *Online) Is(id string) bool { return o.Get(id) != nil }

// All is every connected session, in no order.
func (o *Online) All() []*Machine {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]*Machine, 0, len(o.m))
	for _, d := range o.m {
		out = append(out, d)
	}
	return out
}
