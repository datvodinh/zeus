package reach

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestRequestsShareAConnection: with a broker that is far away a new connection takes longer than a request.
func TestRequestsShareAConnection(t *testing.T) {
	t.Parallel()
	for _, via := range []bool{false, true} {
		var made atomic.Int64
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { time.Sleep(time.Millisecond) }))
		srv.EnableHTTP2 = true
		srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
			if s == http.StateNew {
				made.Add(1)
			}
		}
		url := ""
		if via {
			l := NewListener()
			mux := http.NewServeMux()
			mux.Handle(Path, l)
			public := httptest.NewServer(mux)
			t.Cleanup(public.Close)
			srv.Listener, url = l, Prefix+public.URL
		}
		srv.StartTLS()
		t.Cleanup(srv.Close)
		if !via {
			url = srv.URL
		}
		tr := Web(url, trusts(srv))
		t.Cleanup(tr.CloseIdleConnections)
		c := &http.Client{Transport: tr}
		ask := func() {
			res, err := c.Get(Base(url))
			if err != nil {
				t.Error(err)
				return
			}
			_ = res.Body.Close()
		}
		ask()
		var all sync.WaitGroup
		for range 50 {
			all.Go(ask)
		}
		all.Wait()
		if n := made.Load(); n != 1 {
			t.Errorf("through the public address %v: 51 requests made %d connections", via, n)
		}
	}
}

func trusts(srv *httptest.Server) *tls.Config {
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	return &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: pool, ServerName: "example.com"}
}

// A connection that leads nowhere is not waited for until a request's own time is over, and the next request makes
// another.
func TestADeadConnectionIsNoticed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &pipes{conns: make(chan net.Conn)}
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		srv.EnableHTTP2, srv.Listener = true, l
		srv.StartTLS()
		var dead atomic.Bool
		tr := Web("https://broker.example", trusts(srv))
		tr.DialContext = func(context.Context, string, string) (net.Conn, error) {
			here, there := net.Pipe()
			l.conns <- there
			return &line{Conn: here, dead: &dead}, nil
		}
		c := &http.Client{Transport: tr, Timeout: time.Hour}
		ask := func() error {
			res, err := c.Get("https://broker.example/")
			if err == nil {
				_ = res.Body.Close()
			}
			return err
		}
		if err := ask(); err != nil {
			t.Fatal(err)
		}
		dead.Store(true)
		from := time.Now()
		err := ask()
		if took := time.Since(from); err == nil || took > 3*quiet {
			t.Fatalf("a request on a dead connection: %v after %v", err, took)
		}
		dead.Store(false)
		if err := ask(); err != nil {
			t.Fatalf("the next one: %v", err)
		}
		tr.CloseIdleConnections()
		srv.Close()
	})
}

// line is a connection that can lead nowhere: what is written on it then never comes.
type line struct {
	net.Conn
	dead *atomic.Bool
	gone atomic.Bool
}

func (l *line) Write(p []byte) (int, error) {
	if l.dead.Load() {
		l.gone.Store(true)
	}
	if l.gone.Load() {
		return len(p), nil
	}
	return l.Conn.Write(p)
}

// pipes is a listener whose connections are in memory.
type pipes struct {
	conns chan net.Conn
	once  sync.Once
}

func (l *pipes) Accept() (net.Conn, error) {
	c, ok := <-l.conns
	if !ok {
		return nil, net.ErrClosed
	}
	return c, nil
}

func (l *pipes) Close() error {
	l.once.Do(func() { close(l.conns) })
	return nil
}

func (*pipes) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 443} }
