package host

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/project/side"
	"example.com/app/services/internal/seam/remote"
)

// passing is one HTTP request the broker passed on (tunnel.KindHTTPOpen): its body comes in through in, and the
// handler's answer goes out through out.
type passing struct {
	in     *io.PipeWriter
	cancel context.CancelFunc
	// head is closed once the handler set its status; done once it returned.
	head chan struct{}
	done chan struct{}

	mu     sync.Mutex
	status int
	header http.Header
	out    bytes.Buffer
	// room wakes the handler when the broker read a piece, and more when the handler wrote one.
	room, more chan struct{}
}

func (p *passing) Header() http.Header { return p.header }

func (p *passing) WriteHeader(status int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.status == 0 {
		p.status = status
		close(p.head)
	}
}

// Write keeps at most a few pieces waiting for the broker, so a large answer is never held whole.
func (p *passing) Write(b []byte) (int, error) {
	p.WriteHeader(http.StatusOK)
	for {
		p.mu.Lock()
		if p.out.Len() < 4*tunnel.HTTPPiece {
			p.out.Write(b)
			p.mu.Unlock()
			wake(p.more)
			return len(b), nil
		}
		p.mu.Unlock()
		select {
		case <-p.room:
		case <-p.done:
			return 0, io.ErrClosedPipe
		}
	}
}

// next takes up to n bytes of the answer that wait for the broker, as a copy of its own: what the buffer hands out
// is only good until the handler writes again, and the handler writes while the piece is on its way.
func (p *passing) next(n int) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return bytes.Clone(p.out.Next(n))
}

func wake(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// routes are the handlers of the project side that runs now, for an app's request and for a computer's.
func routes(sd *side.Side) (app, machine *http.ServeMux) {
	app, machine = http.NewServeMux(), http.NewServeMux()
	for pattern, h := range sd.AppRoutes() {
		app.Handle(pattern, h)
	}
	for pattern, h := range sd.MachineRoutes() {
		machine.Handle(pattern, h)
	}
	return app, machine
}

// httpOpen starts the handler for a request the broker passed on and names the request.
func (s *Service) httpOpen(body []byte) ([]byte, error) {
	sd, err := s.running()
	if err != nil {
		return nil, err
	}
	var open tunnel.HTTPOpen
	if json.Unmarshal(body, &open) != nil {
		return nil, wire.Errf("bad_request", "the request does not parse")
	}
	// The request lives until its answer is read or given up, not as long as the frame that opened it.
	ctx, cancel := context.WithCancel(context.Background())
	if open.Machine != "" {
		ctx = remote.AsMachine(ctx, open.Machine)
	}
	in, out := io.Pipe()
	target := open.Path
	if open.Query != "" {
		target += "?" + open.Query
	}
	req, err := http.NewRequestWithContext(ctx, open.Method, target, in)
	if err != nil {
		cancel()
		return nil, wire.Errf("bad_request", "the request does not parse")
	}
	req.ContentLength = open.Length
	for k, v := range open.Header {
		req.Header.Set(k, v)
	}
	p := &passing{
		in: out, cancel: cancel, head: make(chan struct{}), done: make(chan struct{}), header: http.Header{},
		room: make(chan struct{}, 1), more: make(chan struct{}, 1),
	}
	app, machine := routes(sd)
	mux := app
	if open.Machine != "" {
		mux = machine
	}
	id := ids.New("hp")
	s.mu.Lock()
	s.passing[id] = p
	s.mu.Unlock()
	go func() {
		mux.ServeHTTP(p, req)
		p.WriteHeader(http.StatusOK)
		close(p.done)
		// The handler wants no more of the body: the broker hears "done" at its next piece.
		_ = in.CloseWithError(io.ErrClosedPipe)
		wake(p.more)
	}()
	return []byte(id), nil
}

// httpStep serves the steps after the open.
func (s *Service) httpStep(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	s.mu.Lock()
	p := s.passing[f.Stream]
	s.mu.Unlock()
	if p == nil {
		return nil, wire.Errf("not_found", "no such request")
	}
	forget := func() {
		p.cancel()
		_ = p.in.CloseWithError(io.ErrClosedPipe)
		s.mu.Lock()
		delete(s.passing, f.Stream)
		s.mu.Unlock()
	}
	switch f.Kind {
	case tunnel.KindHTTPWrite:
		// A short write means the handler stopped reading: it has its answer.
		if n, _ := p.in.Write(f.Body); n < len(f.Body) {
			return []byte("done"), nil
		}
		return nil, nil
	case tunnel.KindHTTPHead:
		_ = p.in.Close()
		select {
		case <-p.head:
		case <-ctx.Done():
			forget()
			return nil, ctx.Err()
		}
		p.mu.Lock()
		head := tunnel.HTTPHead{Status: p.status, Header: map[string]string{}}
		for k := range p.header {
			head.Header[k] = p.header.Get(k)
		}
		p.mu.Unlock()
		return json.Marshal(head)
	case tunnel.KindHTTPRead:
		for {
			if piece := p.next(tunnel.HTTPPiece); len(piece) > 0 {
				wake(p.room)
				return piece, nil
			}
			select {
			case <-p.done:
				p.mu.Lock()
				left := p.out.Len()
				p.mu.Unlock()
				if left == 0 {
					forget()
					return nil, nil
				}
			case <-p.more:
			case <-ctx.Done():
				forget()
				return nil, ctx.Err()
			}
		}
	default:
		forget()
		return nil, nil
	}
}
