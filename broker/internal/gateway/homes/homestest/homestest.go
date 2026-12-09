// Package homestest is what tests outside homes share: a homes service on a test database and stand-ins for the
// computers that hold projects, each answering the broker over a real tunnel.
package homestest

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam/remote"
)

// Fleet is a homes service and the computers connected to it.
type Fleet struct {
	Homes  *homes.Service
	Online *computers.Online
	Pool   *pgxpool.Pool
}

// New is a homes service on pool with no computer connected.
func New(pool *pgxpool.Pool) *Fleet {
	online := computers.NewOnline()
	h := homes.New(pool, online, eventlog.New(pool), "inbox", "projects", &remote.Server{Online: online}, slog.New(slog.DiscardHandler))
	return &Fleet{Homes: h, Online: online, Pool: pool}
}

// Answer is what a computer says to a frame the broker sent it.
type Answer func(f *pb.HostFrame) ([]byte, error)

// Computer is one connected computer: its end of the tunnel.
type Computer struct {
	ID  string
	d   *computers.Machine
	tun *tunnel.Tunnel
	fl  *Fleet

	mu     sync.Mutex
	got    []*pb.HostFrame
	answer Answer
	events func(ev *pb.Event)
}

type link struct{ c *Computer }

func (l link) Push(_ context.Context, ev *pb.Event) error {
	if f := ev.GetHostFrame(); f != nil {
		l.c.tun.Got(context.Background(), proto.Clone(f).(*pb.HostFrame))
		return nil
	}
	l.c.mu.Lock()
	events := l.c.events
	l.c.mu.Unlock()
	if events != nil {
		events(ev)
	}
	return nil
}

func (link) Close(string) {}

// Events has fn take what the broker pushes to the computer's daemon socket beside tunnel frames.
func (c *Computer) Events(fn func(ev *pb.Event)) {
	c.mu.Lock()
	c.events = fn
	c.mu.Unlock()
}

// Connect is a computer that is connected but whose project side does not run yet.
func (fl *Fleet) Connect(t testing.TB, id string, answer Answer) *Computer {
	t.Helper()
	c := &Computer{ID: id, fl: fl, answer: answer}
	c.d = computers.NewMachine(id, "name of "+id, link{c})
	c.tun = tunnel.New(func(ctx context.Context, f *pb.HostFrame) error {
		fl.Homes.FromHost(ctx, c.d, proto.Clone(f).(*pb.HostFrame))
		return nil
	}, c.serve, 5*time.Second)
	fl.Online.Add(c.d)
	t.Cleanup(c.tun.Close)
	return c
}

func (c *Computer) serve(_ context.Context, f *pb.HostFrame) ([]byte, error) {
	c.mu.Lock()
	c.got = append(c.got, f)
	answer := c.answer
	c.mu.Unlock()
	if f.Kind == tunnel.KindMirror || f.Kind == tunnel.KindWatched {
		return nil, nil
	}
	var body []byte
	var err error
	if answer != nil {
		body, err = answer(f)
	}
	if f.Kind == tunnel.KindStreamHead && body == nil && err == nil {
		// A computer with nothing on a stream; the broker asks every one that says hello.
		return []byte("0"), nil
	}
	return body, err
}

// Open has the computer's project side say hello with a records schema, and waits until the broker routes to it.
func (c *Computer) Open(t testing.TB, schema float64) {
	t.Helper()
	st, err := structpb.NewStruct(map[string]any{"schema": schema})
	if err != nil {
		t.Fatalf("hello: %v", err)
	}
	body, err := proto.Marshal(st)
	if err != nil {
		t.Fatalf("hello: %v", err)
	}
	if _, err := c.tun.Call(t.Context(), &pb.HostFrame{Kind: tunnel.KindHello, Body: body}); err != nil {
		t.Fatalf("hello: %v", err)
	}
	Eventually(t, c.ID+" runs its project side", func() bool { return c.fl.Homes.Running(c.ID) })
}

// Run is Connect and Open with schema 1.
func (fl *Fleet) Run(t testing.TB, id string, answer Answer) *Computer {
	t.Helper()
	c := fl.Connect(t, id, answer)
	c.Open(t, 1)
	return c
}

// Leave ends the computer's connection.
func (c *Computer) Leave() {
	c.fl.Online.Remove(c.d)
	c.fl.Homes.MachineGone(context.Background(), c.d)
}

// Frames are the frames of the given kinds the computer took so far, in order; every frame when none is named.
func (c *Computer) Frames(kinds ...string) []*pb.HostFrame {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*pb.HostFrame
	for _, f := range c.got {
		if len(kinds) == 0 {
			out = append(out, f)
		}
		for _, k := range kinds {
			if f.Kind == k {
				out = append(out, f)
			}
		}
	}
	return out
}

// Hold records that a project's records are on a computer, with the row that computer sent.
func (fl *Fleet) Hold(t testing.TB, machine string, pr *pb.Project) {
	t.Helper()
	if err := fl.Homes.SetProjectHome(t.Context(), pr.Id, machine); err != nil {
		t.Fatalf("SetProjectHome: %v", err)
	}
	fl.Homes.SaveProject(t.Context(), pr)
}

// Eventually polls until ok holds, and fails the test when it does not within a few seconds.
func Eventually(t testing.TB, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}
