package host

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

func newPassing() (*passing, *io.PipeReader) {
	r, w := io.Pipe()
	return &passing{
		in: w, cancel: func() {}, head: make(chan struct{}), done: make(chan struct{}), header: http.Header{},
		room: make(chan struct{}, 1), more: make(chan struct{}, 1),
	}, r
}

func TestAHandlerAheadOfTheBrokerWaitsUntilAPieceIsRead(t *testing.T) {
	t.Parallel()
	p, _ := newPassing()
	if _, err := p.Write(make([]byte, 4*tunnel.HTTPPiece)); err != nil {
		t.Fatal(err)
	}
	wrote := make(chan error, 1)
	go func() {
		_, err := p.Write([]byte("late"))
		wrote <- err
	}()
	select {
	case err := <-wrote:
		t.Fatalf("the write did not wait for the broker (err %v)", err)
	case <-time.After(50 * time.Millisecond):
	}
	if got := len(p.next(tunnel.HTTPPiece)); got != tunnel.HTTPPiece {
		t.Fatalf("a piece of %d bytes, want %d", got, tunnel.HTTPPiece)
	}
	wake(p.room)
	select {
	case err := <-wrote:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the write still waits after the broker read a piece")
	}
}

func TestAHandlerAheadOfTheBrokerStopsWhenTheRequestEnds(t *testing.T) {
	t.Parallel()
	p, _ := newPassing()
	if _, err := p.Write(make([]byte, 4*tunnel.HTTPPiece)); err != nil {
		t.Fatal(err)
	}
	close(p.done)
	if _, err := p.Write([]byte("late")); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("err %v, want a closed pipe", err)
	}
}

func TestOpeningARequestIsRefused(t *testing.T) {
	t.Parallel()
	stopped, _ := newService(t)
	running, _ := runningService(t)
	cases := []struct {
		name string
		s    *Service
		body string
		want string
	}{
		{"the project side is not running", stopped, `{"method":"GET","path":"/v1/files/p/raw"}`, "unavailable"},
		{"not JSON", running, `GET /v1/files`, "bad_request"},
		{"cut short", running, `{"method":"GET","pa`, "bad_request"},
		{"a method that is not one", running, `{"method":"GE T","path":"/x"}`, "bad_request"},
		{"a path that does not parse", running, `{"method":"GET","path":"http://[::1"}`, "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			id, err := c.s.httpOpen([]byte(c.body))
			wantCode(t, err, c.want)
			if id != nil || len(c.s.passing) != 0 {
				t.Fatalf("a refused request was kept: id %q, %d waiting", id, len(c.s.passing))
			}
		})
	}
}

// handled puts a request in the service as an open one whose handler is the test.
func handled(s *Service, id string) *passing {
	p, r := newPassing()
	go func() { _, _ = io.Copy(io.Discard, r) }()
	s.mu.Lock()
	s.passing[id] = p
	s.mu.Unlock()
	return p
}

func TestARequestTheBrokerGivesUpIsForgottenAndItsHandlerToldSo(t *testing.T) {
	t.Parallel()
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	for _, kind := range []string{tunnel.KindHTTPHead, tunnel.KindHTTPRead, tunnel.KindHTTPDrop} {
		t.Run(kind, func(t *testing.T) {
			s, _ := newService(t)
			p := handled(s, "hp_1")
			told := make(chan struct{})
			p.cancel = func() { close(told) }
			_, err := s.httpStep(gone, &pb.HostFrame{Kind: kind, Stream: "hp_1"})
			if kind != tunnel.KindHTTPDrop && !errors.Is(err, context.Canceled) {
				t.Fatalf("err %v, want the broker's giving up", err)
			}
			select {
			case <-told:
			default:
				t.Fatal("the handler's context was not ended")
			}
			if _, err := p.in.Write([]byte("more")); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("the body is still open: %v", err)
			}
			if _, err := s.httpStep(t.Context(), &pb.HostFrame{Kind: tunnel.KindHTTPRead, Stream: "hp_1"}); code(err) != "not_found" {
				t.Fatalf("the request is still known: %v", err)
			}
		})
	}
}
