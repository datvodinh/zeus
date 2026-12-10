package desktops

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

type auditRow struct {
	actor, action string
	detail        any
}

type ranOn struct {
	run    store.Run
	thread store.Thread
}

// fakeHost stands in for the rest of the broker: runs by id, and a record of what desktops told it.
type fakeHost struct {
	mu     sync.Mutex
	events []emitted
	audits []auditRow
	covers []*pb.ScreenFrame
	runs   map[string]ranOn
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, emitted{stream, ev})
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, auditRow{actor, action, detail})
}

func (h *fakeHost) Facts(m store.Machine) Facts {
	f := computers.FactsOf(m)
	return Facts{Desktops: f.Desktops, HostScreen: f.HostScreen, HostOn: f.HostShown(), AgentsOnHost: f.AgentsOnScreen()}
}

func (h *fakeHost) Run(_ context.Context, id string) (store.Run, store.Thread, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.runs[id]
	if !ok {
		return store.Run{}, store.Thread{}, errors.New("no rows")
	}
	return r.run, r.thread, nil
}

func (h *fakeHost) KeepCover(_ context.Context, f *pb.ScreenFrame) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.covers = append(h.covers, f)
}

// addRun records a run of a thread on a machine.
func (h *fakeHost) addRun(id, machine, state string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.runs[id] = ranOn{
		run:    store.Run{ID: id, ThreadID: "t-" + id, MachineID: pgval.PText(machine), State: state, Harness: "claude"},
		thread: store.Thread{ID: "t-" + id, Title: "Thread of " + id},
	}
}

// desktopChanges lists the desktop.changed events as "reason id state driver".
func (h *fakeHost) desktopChanges() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.events {
		if c := e.ev.GetDesktopChanged(); c != nil {
			out = append(out, c.Reason+" "+c.Desktop.Id+" "+c.Desktop.State+" "+c.Desktop.Driver)
		}
	}
	return out
}

// screens lists the screen events on thread streams as "stream driving".
func (h *fakeHost) screens() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.events {
		if sc := e.ev.GetScreen(); sc != nil {
			out = append(out, e.stream+" "+sc.Driving)
		}
	}
	return out
}

// fakeLink records the events pushed to a connected computer.
type fakeLink struct {
	mu     sync.Mutex
	events []*pb.Event
	err    error
}

func (l *fakeLink) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, ev)
	return l.err
}

func (l *fakeLink) Close(string) {}

func (l *fakeLink) all() []*pb.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]*pb.Event(nil), l.events...)
}

// lastWatch is the last ScreenWatch the computer was sent, or nil.
func (l *fakeLink) lastWatch() *pb.ScreenWatch {
	evs := l.all()
	for _, ev := range slices.Backward(evs) {
		if w := ev.GetScreenWatch(); w != nil {
			return w
		}
	}
	return nil
}

// inputs lists the screen input actions the computer was sent.
func (l *fakeLink) inputs() []string {
	var out []string
	for _, ev := range l.all() {
		if in := ev.GetScreenInput(); in != nil {
			out = append(out, in.Action)
		}
	}
	return out
}

// fakeViewer is one connected app.
type fakeViewer struct {
	id     string
	mu     sync.Mutex
	frames []*pb.ScreenFrame
}

func (v *fakeViewer) ViewerID() string  { return v.id }
func (v *fakeViewer) Who() who.Identity { return who.Identity{UserID: "u-" + v.id} }
func (v *fakeViewer) Push(_ context.Context, ev *pb.Event) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if f := ev.GetScreenFrame(); f != nil {
		v.frames = append(v.frames, f)
	}
	return nil
}

func (v *fakeViewer) got() []*pb.ScreenFrame {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]*pb.ScreenFrame(nil), v.frames...)
}

type fakeStepUp struct{ ok bool }

func (f *fakeStepUp) SteppedUp(context.Context, who.Identity) bool { return f.ok }

// fakeMachines is the store's machines table: m1 runs sandboxes and shows its real screen, with both switches on;
// m9 is approved but never connected.
type fakeMachines map[string]store.Machine

func (f fakeMachines) GetMachine(_ context.Context, id string) (store.Machine, error) {
	m, ok := f[id]
	if !ok {
		return store.Machine{}, errors.New("no rows")
	}
	return m, nil
}

func (f fakeMachines) ListMachines(context.Context) ([]store.Machine, error) {
	var out []store.Machine
	for _, m := range f {
		out = append(out, m)
	}
	slices.SortFunc(out, func(a, b store.Machine) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

const allOn = `{"desktops":true,"hostScreen":true,"hostOn":true,"agentsOnHost":true}`

// rig is a Service with a stand-in store, one connected computer m1 and one live run r1 on it.
type rig struct {
	s    *Service
	h    *fakeHost
	link *fakeLink
	m    *computers.Machine
	auth *fakeStepUp
}

func newRig(cfg Config) *rig {
	h := &fakeHost{runs: map[string]ranOn{}}
	h.addRun("r1", "m1", "running")
	online := computers.NewOnline()
	l := &fakeLink{}
	m := computers.NewMachine("m1", "one", l)
	online.Add(m)
	auth := &fakeStepUp{}
	s := New(cfg, nil, auth, online, h)
	s.q = fakeMachines{
		"m1": {ID: "m1", Name: "one", Status: "approved", Facts: []byte(allOn)},
		"m9": {ID: "m9", Name: "far", Status: "approved", Facts: []byte(allOn)},
	}
	return &rig{s: s, h: h, link: l, m: m, auth: auth}
}

// lendHost puts r1 on m1's real screen, as a computer thread there would be.
func (r *rig) lendHost() {
	r.s.desks["host:m1"] = &pb.Desktop{Id: "host:m1", Machine: "m1", Kind: "host", Standing: true, State: "ready", Run: "r1"}
}

// wantCode fails unless err is a wire error with this code.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	_ = wireErr(t, err, code)
}

// wireErr is err as the wire error with this code it must be.
func wireErr(t *testing.T, err error, code string) *wire.Error {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error = %v, want a wire error with code %s", err, code)
	}
	if we.Code != code {
		t.Fatalf("error code = %s (%s), want %s", we.Code, we.Message, code)
	}
	return we
}

// eventually polls cond until it holds or two seconds pass.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}
