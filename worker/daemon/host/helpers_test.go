package host

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/project/blob"
	"example.com/app/project/side"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// broker stands in for the broker's end of the daemon connection: it keeps every frame the service sends.
type broker struct {
	mu     sync.Mutex
	frames []*pb.HostFrame
	got    chan *pb.HostFrame
	fail   error
}

func (b *broker) call(_ context.Context, req *pb.Request) (*pb.Response, error) {
	if b.fail != nil {
		return nil, b.fail
	}
	f := req.GetHostFrame()
	b.mu.Lock()
	b.frames = append(b.frames, f)
	b.mu.Unlock()
	select {
	case b.got <- f:
	default:
	}
	return &pb.Response{}, nil
}

// next waits for the next frame the service sent.
func (b *broker) next(t *testing.T) *pb.HostFrame {
	t.Helper()
	select {
	case f := <-b.got:
		return f
	case <-time.After(10 * time.Second):
		t.Fatal("the service sent no frame")
		return nil
	}
}

func (b *broker) sent() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.frames)
}

// newService is a project side that was never opened: no records, no database.
func newService(t *testing.T) (*Service, *broker) {
	t.Helper()
	b := &broker{got: make(chan *pb.HostFrame, 64)}
	s := New(t.TempDir(), b.call, slog.New(slog.DiscardHandler))
	t.Cleanup(s.tun.Close)
	return s, b
}

// runningService has a project side with no database behind it: enough for what is decided before the records
// are read (routing, refusals), and nothing that reads them may be called.
func runningService(t *testing.T) (*Service, *broker) {
	t.Helper()
	s, b := newService(t)
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.blobs = blobs
	s.side = side.New(side.Config{}.WithDefaults(), side.Deps{Blobs: blobs, Online: computers.NewOnline(), Logger: s.log})
	return s, b
}

// code is the refusal code of err, "" for none and "internal" for an error that carries no code.
func code(err error) string {
	if err == nil {
		return ""
	}
	if we, ok := errors.AsType[*wire.Error](err); ok {
		return we.Code
	}
	return "internal"
}

func frame(kind, body string) *pb.HostFrame {
	return &pb.HostFrame{Kind: kind, Body: []byte(body)}
}

// wantCode fails unless err carries the refusal code.
func wantCode(t *testing.T, err error, want string) {
	t.Helper()
	if got := code(err); got != want {
		t.Fatalf("refusal %q (%v), want %q", got, err, want)
	}
}

// packed is the records of a copy as they are kept: each a frame with its length before it.
func packed(t *testing.T, frames ...*pb.HostFrame) []byte {
	t.Helper()
	var out bytes.Buffer
	for _, f := range frames {
		body, err := proto.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := record(&out, body); err != nil {
			t.Fatal(err)
		}
	}
	return out.Bytes()
}

// unpacked reads the records of a kept copy back.
func unpacked(t *testing.T, b []byte) []*pb.HostFrame {
	t.Helper()
	var out []*pb.HostFrame
	for len(b) > 0 {
		if len(b) < 4 || len(b)-4 < int(binary.BigEndian.Uint32(b)) {
			t.Fatalf("the copy ends inside a record: %d bytes left", len(b))
		}
		n := int(binary.BigEndian.Uint32(b))
		f := &pb.HostFrame{}
		if err := proto.Unmarshal(b[4:4+n], f); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
		b = b[4+n:]
	}
	return out
}

// keptCopy is the copy of a project as it lies in the store.
func keptCopy(t *testing.T, s *Service, project string) ([]byte, error) {
	t.Helper()
	s.copies.mu.Lock()
	defer s.copies.mu.Unlock()
	store, err := s.copyStore()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err = store.Get(project, project, &buf)
	return buf.Bytes(), err
}
