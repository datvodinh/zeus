package daemon

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/coder/websocket"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// tlsBroker is a broker's daemon listener on loopback: it presents a server certificate of the authority with the
// CA behind it, and serves each route as a socket.
type tlsBroker struct {
	srv *httptest.Server

	mu    sync.Mutex
	conns []*wire.Conn
	reqs  []*pb.Request
	seen  chan struct{}
}

// newTLSBroker serves path as a socket; onConn runs for each connection before it is read, serve answers requests.
func newTLSBroker(t *testing.T, a *authority, path string, onConn func(*wire.Conn), serve func(*wire.Conn, *pb.Request) (*pb.Response, error)) *tlsBroker {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b := &tlsBroker{seen: make(chan struct{}, 1)}
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
			b.mu.Lock()
			b.reqs = append(b.reqs, req)
			b.mu.Unlock()
			select {
			case b.seen <- struct{}{}:
			default:
			}
			return serve(c, req)
		}
		b.mu.Lock()
		b.conns = append(b.conns, c)
		b.mu.Unlock()
		if onConn != nil {
			onConn(c)
		}
		_ = c.Serve(r.Context())
	})
	b.srv = httptest.NewUnstartedServer(mux)
	b.srv.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{{Certificate: [][]byte{a.issue(t, pub, x509.ExtKeyUsageServerAuth), a.cert.Raw}, PrivateKey: key}},
		ClientAuth:   tls.RequestClientCert,
	}
	b.srv.StartTLS()
	t.Cleanup(b.srv.Close)
	return b
}

func (b *tlsBroker) all() []*pb.Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*pb.Request(nil), b.reqs...)
}

func (b *tlsBroker) connections() []*wire.Conn {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*wire.Conn(nil), b.conns...)
}

// challenge sends a connection the nonce it must sign.
func challenge(c *wire.Conn, nonce string) {
	go func() {
		_ = c.Push(context.Background(), &pb.Event{Kind: &pb.Event_Challenge{Challenge: &pb.Challenge{Nonce: nonce}}})
	}()
}
