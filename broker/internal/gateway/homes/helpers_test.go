package homes

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam/remote"
)

const (
	inboxStream    = "inbox"
	projectsStream = "projects"
)

// noDatabase is a pool whose every query fails at once: nothing listens on the port. A unit test uses it for the
// paths that must hold without the broker's records.
func noDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func newService(t *testing.T, pool *pgxpool.Pool) *Service {
	t.Helper()
	online := computers.NewOnline()
	return New(pool, online, eventlog.New(pool), inboxStream, projectsStream, &remote.Server{Online: online}, slog.New(slog.DiscardHandler))
}

// link is a computer's daemon socket as the broker sees it: host frames go to the far end, the rest is kept.
type link struct {
	mu     sync.Mutex
	events []*pb.Event
	frame  func(f *pb.HostFrame)
	err    error
}

func (l *link) Push(ctx context.Context, ev *pb.Event) error {
	l.mu.Lock()
	err, frame := l.err, l.frame
	l.mu.Unlock()
	if err := cmp.Or(err, ctx.Err()); err != nil {
		return err
	}
	if f := ev.GetHostFrame(); f != nil && frame != nil {
		frame(proto.Clone(f).(*pb.HostFrame))
		return nil
	}
	l.mu.Lock()
	l.events = append(l.events, ev)
	l.mu.Unlock()
	return nil
}

func (*link) Close(string) {}

// far is a computer whose project side runs: its end of the tunnel, answering with answer.
type far struct {
	t    *testing.T
	s    *Service
	d    *computers.Machine
	link *link
	tun  *tunnel.Tunnel

	mu     sync.Mutex
	got    []*pb.HostFrame
	answer func(f *pb.HostFrame) ([]byte, error)
}

// connect is a new daemon session of a computer, online, with its end of the tunnel.
func connect(t *testing.T, s *Service, id string) *far {
	t.Helper()
	f := &far{t: t, s: s, link: &link{}}
	f.d = computers.NewMachine(id, "name of "+id, f.link)
	f.tun = tunnel.New(func(ctx context.Context, fr *pb.HostFrame) error {
		s.FromHost(ctx, f.d, proto.Clone(fr).(*pb.HostFrame))
		return nil
	}, func(_ context.Context, fr *pb.HostFrame) ([]byte, error) {
		f.mu.Lock()
		f.got = append(f.got, fr)
		answer := f.answer
		f.mu.Unlock()
		if answer == nil {
			return nil, nil
		}
		return answer(fr)
	}, 5*time.Second)
	f.link.frame = func(fr *pb.HostFrame) { f.tun.Got(context.Background(), fr) }
	s.online.Add(f.d)
	t.Cleanup(f.tun.Close)
	return f
}

func (f *far) answers(answer func(fr *pb.HostFrame) ([]byte, error)) {
	f.mu.Lock()
	f.answer = answer
	f.mu.Unlock()
}

// frames are the frames of a kind the computer took so far.
func (f *far) frames(kind string) []*pb.HostFrame {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*pb.HostFrame
	for _, fr := range f.got {
		if fr.Kind == kind {
			out = append(out, fr)
		}
	}
	return out
}

// told is how often the computer took a frame of a kind for one request.
func (f *far) told(kind, stream string) (n int) {
	for _, fr := range f.frames(kind) {
		if fr.Stream == stream {
			n++
		}
	}
	return n
}

// call asks the broker over the tunnel, as the computer's project side does.
func (f *far) call(kind string, body []byte) ([]byte, error) {
	return f.tun.Call(f.t.Context(), &pb.HostFrame{Kind: kind, Body: body})
}

// goes ends the computer's daemon session, as its socket closing does.
func (f *far) goes() {
	f.s.online.Remove(f.d)
	f.s.MachineGone(context.Background(), f.d)
}

// ready is a connected computer the broker routes to, without the mirror a real one takes first.
func ready(t *testing.T, s *Service, id string) *far {
	t.Helper()
	f := connect(t, s, id)
	h := s.of(f.d)
	s.mu.Lock()
	h.greeted, h.ready = true, true
	s.mu.Unlock()
	return f
}

// eventually polls until ok holds, and fails the test when it does not on the slowest machine either.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func wantCode(t *testing.T, err error, code string) *wire.Error {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
	return we
}

func wantAway(t *testing.T, err error) {
	t.Helper()
	if we := wantCode(t, err, "unavailable"); we.Reason != "away" {
		t.Fatalf("reason = %q, want away", we.Reason)
	}
}

func marshal(t *testing.T, m proto.Message) []byte {
	t.Helper()
	b, err := proto.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}
