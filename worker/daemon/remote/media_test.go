package remote

import (
	"context"
	"crypto/x509"
	"net"
	"sync"
	"testing"

	"github.com/quic-go/quic-go"

	"example.com/app/shared/media"
)

// fakeMedia is the media process's end of the link: it checks the hellos, and keeps what each stream delivers.
type fakeMedia struct {
	t      *testing.T
	ln     *quic.Listener
	mu     sync.Mutex
	conn   *quic.Conn
	peer   *x509.Certificate
	hellos []media.Hello
	video  chan media.Frame
	audio  chan media.Frame
	ctl    chan *quic.Stream
	closed chan struct{}
}

func newFakeMedia(t *testing.T, p *pki) *fakeMedia {
	t.Helper()
	ln, err := quic.ListenAddr("127.0.0.1:0", p.serverTLS(media.ALPN), &quic.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m := &fakeMedia{
		t: t, ln: ln, video: make(chan media.Frame, 1024), audio: make(chan media.Frame, 1024),
		ctl: make(chan *quic.Stream, 4), closed: make(chan struct{}, 4),
	}
	t.Cleanup(func() { _ = ln.Close() })
	go m.serve()
	return m
}

func (m *fakeMedia) addr() string { return m.ln.Addr().(*net.UDPAddr).String() }

// end closes the computer's link, as the media process does with a session the broker closed.
func (m *fakeMedia) end() {
	m.mu.Lock()
	defer m.mu.Unlock()
	_ = m.conn.CloseWithError(0, "session closed")
}

func (m *fakeMedia) serve() {
	for {
		conn, err := m.ln.Accept(context.Background())
		if err != nil {
			return
		}
		m.mu.Lock()
		m.conn = conn
		m.peer = conn.ConnectionState().TLS.PeerCertificates[0]
		m.mu.Unlock()
		go func() {
			<-conn.Context().Done()
			m.closed <- struct{}{}
		}()
		go m.control(conn)
		go m.ups(conn)
	}
}

func (m *fakeMedia) control(conn *quic.Conn) {
	s, err := conn.AcceptStream(context.Background())
	if err != nil {
		return
	}
	h, err := media.ReadHello(s)
	if err != nil {
		return
	}
	m.mu.Lock()
	m.hellos = append(m.hellos, h)
	m.mu.Unlock()
	m.ctl <- s
}

func (m *fakeMedia) ups(conn *quic.Conn) {
	for {
		s, err := conn.AcceptUniStream(context.Background())
		if err != nil {
			return
		}
		go func() {
			h, err := media.ReadHello(s)
			if err != nil {
				return
			}
			m.mu.Lock()
			m.hellos = append(m.hellos, h)
			m.mu.Unlock()
			out := m.video
			if h.Stream == media.StreamAudio {
				out = m.audio
			}
			rd := media.NewReader(s)
			for {
				r, err := rd.Next()
				if err != nil {
					return
				}
				r.Frame.Payload = append([]byte(nil), r.Frame.Payload...)
				out <- r.Frame
			}
		}()
	}
}
