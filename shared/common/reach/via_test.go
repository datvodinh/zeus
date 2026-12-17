package reach

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// broker is a public plain-HTTP address that hands /v1/via to a Listener, and a TLS server on that Listener.
type broker struct {
	public *httptest.Server
	l      *Listener
	pool   *x509.CertPool
}

func newBroker(t *testing.T, inner http.Handler) *broker {
	t.Helper()
	l := NewListener()
	mux := http.NewServeMux()
	mux.Handle(Path, l)
	public := httptest.NewServer(mux)
	daemon := httptest.NewUnstartedServer(inner)
	daemon.Listener = l
	daemon.StartTLS()
	pool := x509.NewCertPool()
	pool.AddCert(daemon.Certificate())
	t.Cleanup(func() {
		daemon.CloseClientConnections()
		daemon.Close()
		public.CloseClientConnections()
		public.Close()
	})
	return &broker{public: public, l: l, pool: pool}
}

func TestDialFailsWhenThePublicAddressDoesNotTakeTheConnection(t *testing.T) {
	t.Parallel()
	plain := httptest.NewServer(http.NotFoundHandler())
	defer plain.Close()
	tr := Transport(Prefix+plain.URL, &tls.Config{MinVersion: tls.VersionTLS13})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if c, err := tr.DialContext(ctx, "tcp", "ignored:443"); err == nil {
		_ = c.Close()
		t.Fatal("dialed through an address that serves no WebSocket there")
	}
	done, stop := context.WithCancel(context.Background())
	stop()
	b := newBroker(t, http.NotFoundHandler())
	if c, err := Transport(Prefix+b.public.URL, nil).DialContext(done, "tcp", "ignored:443"); err == nil {
		_ = c.Close()
		t.Fatal("dialed with a context that had ended")
	}
}

func TestAcceptEndsWhenTheListenerCloses(t *testing.T) {
	t.Parallel()
	l := NewListener()
	errc := make(chan error, 1)
	go func() {
		_, err := l.Accept()
		errc <- err
	}()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-errc:
		if err == nil {
			t.Fatal("Accept returned a connection from a closed listener")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Accept still waits on a closed listener")
	}
	if l.Addr().Network() != "websocket" || l.Addr().String() != Path {
		t.Fatalf("Addr = %s %s", l.Addr().Network(), l.Addr())
	}
}

func TestAPlainRequestToTheViaPathIsRefused(t *testing.T) {
	t.Parallel()
	b := newBroker(t, http.NotFoundHandler())
	res, err := http.Get(b.public.URL + Path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 400 {
		t.Fatalf("a request that is no WebSocket got status %d", res.StatusCode)
	}
}
