package reach

import (
	"context"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// stream is a WebSocket as a net.Conn: what is written goes out as binary messages and what arrives is read as one
// stream of bytes. A read deadline that passes ends that read and nothing else, which the HTTP server relies on
// when it hands a connection over (the library's own net.Conn ends the connection for good there).
type stream struct {
	ws *websocket.Conn
	// in is where reads come from: the pump fills its other end, one message after another, as fast as they are read.
	in      net.Conn
	life    context.Context //nolint:containedctx // the connection's own lifetime
	end     context.CancelFunc
	wmu     sync.Mutex
	wdead   atomic.Pointer[time.Time]
	once    sync.Once
	onClose func()
}

func newStream(ws *websocket.Conn, onClose func()) *stream {
	// Messages are read as they come, never held whole, so their size needs no limit.
	ws.SetReadLimit(-1)
	in, fill := net.Pipe()
	s := &stream{ws: ws, in: in, onClose: onClose}
	s.life, s.end = context.WithCancel(context.Background())
	go func() {
		defer func() { _ = fill.Close() }()
		for {
			typ, r, err := s.ws.Reader(s.life)
			if err != nil || typ != websocket.MessageBinary {
				return
			}
			if _, err := io.Copy(fill, r); err != nil {
				return
			}
		}
	}()
	return s
}

func (s *stream) Read(p []byte) (int, error) { return s.in.Read(p) }

func (s *stream) Write(p []byte) (int, error) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	ctx := s.life
	if d := s.wdead.Load(); d != nil && !d.IsZero() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, *d)
		defer cancel()
	}
	if err := s.ws.Write(ctx, websocket.MessageBinary, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (s *stream) Close() error {
	var err error
	s.once.Do(func() {
		s.end()
		_ = s.in.Close()
		err = s.ws.CloseNow()
		if s.onClose != nil {
			s.onClose()
		}
	})
	return err
}

func (s *stream) LocalAddr() net.Addr  { return addr{} }
func (s *stream) RemoteAddr() net.Addr { return addr{} }

func (s *stream) SetDeadline(t time.Time) error {
	_ = s.SetWriteDeadline(t)
	return s.SetReadDeadline(t)
}

func (s *stream) SetReadDeadline(t time.Time) error { return s.in.SetReadDeadline(t) }

func (s *stream) SetWriteDeadline(t time.Time) error {
	s.wdead.Store(&t)
	return nil
}

type addr struct{}

func (addr) Network() string { return "websocket" }
func (addr) String() string  { return Path }
