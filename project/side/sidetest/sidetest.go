// Package sidetest builds the whole project side on a real database for integration tests, with fakes only for
// what lies outside the module: the control side and the computers' sockets.
package sidetest

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/side"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// World is one project side and what it is built on.
type World struct {
	Side    *side.Side
	Pool    *pgxpool.Pool
	Q       *store.Queries
	Log     *eventlog.Log
	Online  *computers.Online
	Control *Control
	// Credentials are the connections the control side would list for runs.
	Credentials *Credentials
	// Hook is in the project side's queries once that was started again (Again).
	Hook  *Hook
	blobs *blob.Store
	its   *pgxpool.Pool // the project side's own, with the hook
}

// New builds a project side on a new migrated database that is dropped when the test ends.
func New(t testing.TB) *World {
	t.Helper()
	pool := dbtest.Pool(t)
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatalf("sidetest: open blobs: %v", err)
	}
	w := &World{
		Pool: pool, Q: store.New(pool), Log: eventlog.New(pool), Online: computers.NewOnline(),
		Control: &Control{}, Credentials: &Credentials{}, blobs: blobs,
	}
	w.build(pool, w.Q, w.Log)
	return w
}

func (w *World) build(pool *pgxpool.Pool, q *store.Queries, log *eventlog.Log) {
	w.Side = side.New(side.Config{}.WithDefaults(), side.Deps{
		Pool: pool, Q: q, Log: log, Blobs: w.blobs, Online: w.Online,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Leases: outside{}, Logins: w.Control, Credentials: w.Credentials, Models: outside{}, StepUp: outside{}, GitHub: outside{},
		Control: w.Control,
	})
}

// Again has another project side over the same records and computers, with a hook in its queries. The one before it is
// not told.
func (w *World) Again(t testing.TB) {
	t.Helper()
	old := w.its
	w.Hook = &Hook{}
	w.its = w.Hook.Pool(t, w.Pool)
	w.build(w.its, store.New(w.its), eventlog.New(w.its))
	if old != nil {
		go old.Close() // waits for whoever still is at something
	}
}

// Project adds a project.
func (w *World) Project(t testing.TB, id, name string) store.Project {
	t.Helper()
	p, err := w.Q.CreateProject(context.Background(), store.CreateProjectParams{ID: id, Name: name})
	if err != nil {
		t.Fatalf("sidetest: create project: %v", err)
	}
	w.allowAll(t)
	return p
}

// allowAll lets every project use every computer, as before a project asked for one: what a project does with a
// computer it must ask for is tested where a test takes the access away again (AskFirst).
func (w *World) allowAll(t testing.TB) {
	t.Helper()
	if _, err := w.Pool.Exec(context.Background(), `UPDATE projects SET machines = ARRAY(SELECT id FROM machines WHERE status = 'approved')`); err != nil {
		t.Fatalf("sidetest: allow machines: %v", err)
	}
}

// AskFirst takes every computer away from a project but the one its coordinator runs on, so it asks for the others.
func (w *World) AskFirst(t testing.TB, project string) {
	t.Helper()
	if _, err := w.Pool.Exec(context.Background(), `UPDATE projects SET machines = '{}' WHERE id = $1`, project); err != nil {
		t.Fatalf("sidetest: ask first: %v", err)
	}
}

// Machine adds an approved computer that has these harnesses and connects it. The link holds what is pushed to it.
func (w *World) Machine(t testing.TB, id, name string, harnesses ...string) (*computers.Machine, *Link) {
	t.Helper()
	return w.machine(t, id, name, "agent", harnesses)
}

// Worker adds an approved, connected computer that code threads are placed on: it has Claude Code and room for two.
func (w *World) Worker(t testing.TB, id, name string) (*computers.Machine, *Link) {
	t.Helper()
	return w.machine(t, id, name, "code", []string{"claude-code"})
}

func (w *World) machine(t testing.TB, id, name, role string, harnesses []string) (*computers.Machine, *Link) {
	t.Helper()
	ctx := context.Background()
	facts, _ := json.Marshal(computers.Facts{Harnesses: harnesses, Capacity: 2, AllAgents: true})
	if _, err := w.Q.CreateMachine(ctx, store.CreateMachineParams{ID: id, Name: name, Role: role, Os: "linux", Arch: "arm64", Facts: facts, PublicKey: []byte(id)}); err != nil {
		t.Fatalf("sidetest: create machine: %v", err)
	}
	if _, err := w.Q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: id, Status: "approved"}); err != nil {
		t.Fatalf("sidetest: approve machine: %v", err)
	}
	w.allowAll(t)
	l := NewLink()
	m := computers.NewMachine(id, name, l)
	w.Online.Add(m)
	return m, l
}

// Events are a stream's events from its start, in order.
func (w *World) Events(t testing.TB, stream string) []*pb.StreamEvent {
	t.Helper()
	evs, err := w.Log.Since(context.Background(), stream, 0, 10000)
	if err != nil {
		t.Fatalf("sidetest: read %s: %v", stream, err)
	}
	return evs
}

// Link is a connected computer's socket: it keeps what the project side pushes.
type Link struct {
	events chan *pb.Event
	// Fail makes every push fail, as a socket that broke does.
	Fail error
}

// NewLink is the socket of a computer that connects.
func NewLink() *Link { return &Link{events: make(chan *pb.Event, 64)} }

// Push takes one event for the computer.
func (l *Link) Push(_ context.Context, ev *pb.Event) error {
	if l.Fail != nil {
		return l.Fail
	}
	select {
	case l.events <- ev:
	default:
	}
	return nil
}

// Close does nothing: the link has no socket.
func (*Link) Close(string) {}

// Pushed takes everything pushed so far and not yet read, in order, without waiting.
func (l *Link) Pushed() []*pb.Event {
	var out []*pb.Event
	for {
		select {
		case ev := <-l.events:
			out = append(out, ev)
		default:
			return out
		}
	}
}

// Next waits for the next pushed event that keep accepts, and fails the test when none comes in time.
func (l *Link) Next(t testing.TB, keep func(*pb.Event) bool) *pb.Event {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case ev := <-l.events:
			if keep(ev) {
				return ev
			}
		case <-deadline:
			t.Fatal("sidetest: the computer was pushed no such event within 10s")
			return nil
		}
	}
}
