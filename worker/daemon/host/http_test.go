package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestTheFirstStatusAHandlerSetsIsKept(t *testing.T) {
	t.Parallel()
	p, _ := newPassing()
	p.WriteHeader(http.StatusNotFound)
	p.WriteHeader(http.StatusOK)
	if _, err := p.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if p.status != http.StatusNotFound {
		t.Fatalf("status %d, want 404", p.status)
	}
	select {
	case <-p.head:
	default:
		t.Fatal("the head is not ready after the status was set")
	}
}

func TestAWriteWithNoStatusAnswers200(t *testing.T) {
	t.Parallel()
	p, _ := newPassing()
	if _, err := p.Write([]byte("body")); err != nil {
		t.Fatal(err)
	}
	if p.status != http.StatusOK {
		t.Fatalf("status %d, want 200", p.status)
	}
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

func TestAStepOfARequestThatWasNeverOpenedIsNotFound(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	for _, kind := range []string{tunnel.KindHTTPWrite, tunnel.KindHTTPHead, tunnel.KindHTTPRead, tunnel.KindHTTPDrop} {
		_, err := s.serve(t.Context(), &pb.HostFrame{Kind: kind, Stream: "hp_none"})
		wantCode(t, err, "not_found")
	}
}

// answer drives one passed request to its end as the broker does and returns the head and the body.
func answer(t *testing.T, s *Service, open tunnel.HTTPOpen, body []byte) (tunnel.HTTPHead, []byte) {
	t.Helper()
	ctx := t.Context()
	raw, _ := json.Marshal(open)
	id, err := s.serve(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPOpen, Body: raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(body) > 0 {
		if _, err := s.serve(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPWrite, Stream: string(id), Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	raw, err = s.serve(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPHead, Stream: string(id)})
	if err != nil {
		t.Fatal(err)
	}
	var head tunnel.HTTPHead
	if err := json.Unmarshal(raw, &head); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for {
		piece, err := s.serve(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPRead, Stream: string(id)})
		if err != nil {
			t.Fatal(err)
		}
		if len(piece) == 0 {
			break
		}
		got = append(got, piece...)
	}
	if _, err := s.serve(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPRead, Stream: string(id)}); code(err) != "not_found" {
		t.Fatalf("a request read to its end is still known: %v", err)
	}
	return head, got
}

func TestARequestForNoRouteIsAnswered404ThroughTheTunnel(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	head, body := answer(t, s, tunnel.HTTPOpen{Method: http.MethodGet, Path: "/v1/nothing", Query: "a=1"}, nil)
	if head.Status != http.StatusNotFound {
		t.Fatalf("status %d, want 404", head.Status)
	}
	if !bytes.Contains(body, []byte("404")) || head.Header["Content-Type"] == "" {
		t.Fatalf("the answer is not the 404 page: %q %v", body, head.Header)
	}
}

func TestABodySentToAHandlerThatAnsweredAlreadyIsNotWaitedFor(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	raw, _ := json.Marshal(tunnel.HTTPOpen{Method: http.MethodPost, Path: "/v1/nothing", Length: 5})
	id, err := s.httpOpen(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.httpStep(t.Context(), &pb.HostFrame{Kind: tunnel.KindHTTPWrite, Stream: string(id), Body: []byte("hello")})
	if err != nil || string(got) != "done" {
		t.Fatalf("answer %q, %v; want done", got, err)
	}
}

func TestAnAppAndAComputerEachReachOnlyTheirOwnRoutes(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	app, machine := routes(s.side)
	cases := []struct {
		method, path string
		app, machine bool
	}{
		{http.MethodGet, "/v1/threads/t1/cover", true, false},
		{http.MethodGet, "/v1/threads/t1/steps/3", true, false},
		{http.MethodPost, "/v1/files/p1/upload", true, false},
		{http.MethodGet, "/v1/files/p1/thumb", true, false},
		{http.MethodPut, "/v1/checkpoints/r1", false, true},
		{http.MethodGet, "/v1/checkpoints/r1", false, true},
		{http.MethodGet, "/v1/files/r1", false, true},
		{http.MethodPut, "/v1/files/r1/raw", false, true},
		{http.MethodDelete, "/v1/files/r1/raw", false, true},
		{http.MethodGet, "/v1/files/x/raw", true, true},
		{http.MethodDelete, "/v1/threads/t1/cover", false, false},
		{http.MethodGet, "/", false, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		_, ap := app.Handler(r)
		_, mp := machine.Handler(r)
		if (ap != "") != c.app || (mp != "") != c.machine {
			t.Errorf("%s %s: app route %q, computer route %q; want app %v, computer %v", c.method, c.path, ap, mp, c.app, c.machine)
		}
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

func TestALargeAnswerComesBackWholeInPiecesNoLargerThanOne(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	p := handled(s, "hp_big")
	want := make([]byte, 3*tunnel.HTTPPiece+123)
	for i := range want {
		want[i] = byte(i * 7)
	}
	go func() {
		p.Header().Set("Content-Type", "application/octet-stream")
		p.WriteHeader(http.StatusPartialContent)
		for at := 0; at < len(want); at += 100_000 {
			_, _ = p.Write(want[at:min(at+100_000, len(want))])
		}
		close(p.done)
		wake(p.more)
	}()
	raw, err := s.httpStep(t.Context(), &pb.HostFrame{Kind: tunnel.KindHTTPHead, Stream: "hp_big"})
	if err != nil {
		t.Fatal(err)
	}
	var head tunnel.HTTPHead
	if err := json.Unmarshal(raw, &head); err != nil {
		t.Fatal(err)
	}
	if head.Status != http.StatusPartialContent || head.Header["Content-Type"] != "application/octet-stream" {
		t.Fatalf("head %+v", head)
	}
	var got []byte
	for {
		piece, err := s.httpStep(t.Context(), &pb.HostFrame{Kind: tunnel.KindHTTPRead, Stream: "hp_big"})
		if err != nil {
			t.Fatal(err)
		}
		if len(piece) > tunnel.HTTPPiece {
			t.Fatalf("a piece of %d bytes", len(piece))
		}
		if len(piece) == 0 {
			break
		}
		got = append(got, piece...)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%d bytes came back, not the %d written", len(got), len(want))
	}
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
