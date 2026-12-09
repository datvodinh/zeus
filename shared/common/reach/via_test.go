package reach

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

func (b *broker) client(t *testing.T) (*http.Client, string) {
	t.Helper()
	daemonURL := Prefix + b.public.URL
	tr := Transport(daemonURL, &tls.Config{RootCAs: b.pool, MinVersion: tls.VersionTLS13})
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: 20 * time.Second}, Base(daemonURL)
}

func TestRequestsThroughThePublicAddressReachTheDaemonListenerOverTLS(t *testing.T) {
	t.Parallel()
	b := newBroker(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			http.Error(w, "no TLS inside", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("X-Path", r.URL.Path)
		_, _ = w.Write(body)
	}))
	c, base := b.client(t)
	if !strings.HasPrefix(base, "https://") {
		t.Fatalf("base is %q", base)
	}
	for _, size := range []int{0, 1, 70_000, 3 << 20} {
		body := bytes.Repeat([]byte{byte(size)}, size)
		res, err := c.Post(base+"/v1/thing", "application/octet-stream", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%d bytes: %v", size, err)
		}
		got, err := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if err != nil || res.StatusCode != http.StatusOK || res.Header.Get("X-Path") != "/v1/thing" || !bytes.Equal(got, body) {
			t.Fatalf("%d bytes: status %d, %d bytes back, %v", size, res.StatusCode, len(got), err)
		}
	}
}

func TestTheInnerCertificateIsStillChecked(t *testing.T) {
	t.Parallel()
	b := newBroker(t, http.NotFoundHandler())
	daemonURL := Prefix + b.public.URL
	tr := Transport(daemonURL, &tls.Config{RootCAs: x509.NewCertPool(), MinVersion: tls.VersionTLS13})
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: 20 * time.Second}
	res, err := c.Get(Base(daemonURL) + "/")
	if err == nil {
		_ = res.Body.Close()
		t.Fatal("a certificate from an unknown CA was accepted")
	}
	if _, ok := errors.AsType[*tls.CertificateVerificationError](err); !ok {
		t.Fatalf("err = %v, want a certificate error", err)
	}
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

// streams returns the two ends of one connection made through a Listener.
func streams(t *testing.T) (client, server net.Conn) {
	t.Helper()
	l := NewListener()
	mux := http.NewServeMux()
	mux.Handle(Path, l)
	public := httptest.NewServer(mux)
	t.Cleanup(public.Close)
	t.Cleanup(func() { _ = l.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := Transport(Prefix+public.URL, nil).DialContext(ctx, "tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	server, err = l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })
	return client, server
}

func TestAReadDeadlineEndsThatReadAndNotTheConnection(t *testing.T) {
	t.Parallel()
	client, server := streams(t)
	if err := server.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	_, err := server.Read(make([]byte, 8))
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("Read = %v, want a deadline error", err)
	}
	if err := server.SetReadDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Write([]byte("still here")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 10)
	if _, err := io.ReadFull(server, buf); err != nil || string(buf) != "still here" {
		t.Fatalf("after the deadline: %q, %v", buf, err)
	}
}

func TestMessagesAreReadAsOneStreamOfBytes(t *testing.T) {
	t.Parallel()
	client, server := streams(t)
	go func() {
		for _, part := range []string{"ab", "cdef", "g"} {
			_, _ = client.Write([]byte(part))
		}
	}()
	buf := make([]byte, 7)
	_ = server.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(server, buf); err != nil || string(buf) != "abcdefg" {
		t.Fatalf("read %q, %v", buf, err)
	}
	if client.LocalAddr().String() != Path || server.RemoteAddr().Network() != "websocket" {
		t.Fatalf("addresses: %s, %s", client.LocalAddr(), server.RemoteAddr().Network())
	}
}

func TestClosingOneEndEndsTheOthersReadAndWritesFailAfterClose(t *testing.T) {
	t.Parallel()
	client, server := streams(t)
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	if _, err := client.Write([]byte("x")); err == nil {
		t.Fatal("a write on a closed connection went out")
	}
	_ = server.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := server.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("the other end's read = %v, want the end of the stream", err)
	}
}
