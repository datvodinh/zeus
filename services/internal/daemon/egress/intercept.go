package egress

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Swap has the proxy end TLS for the hosts of conns and put each value in for its stand-in in requests to them, and
// the stand-in back for the value in their answers. roots are what it checks the real hosts against. It writes the
// files that make the run trust its CA into dir and returns the variables that point clients at them. Every other
// host stays a tunnel the proxy cannot read.
func (p *Proxy) Swap(conns []Connector, roots *x509.CertPool, dir string) (map[string]string, error) {
	ca, err := newRunCA()
	if err != nil {
		return nil, err
	}
	env, err := writeTrust(dir, ca.pem())
	if err != nil {
		return nil, err
	}
	tc := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	dial := (&net.Dialer{Timeout: 30 * time.Second}).DialContext
	p.mu.Lock()
	p.conns, p.ca = conns, ca
	p.up = &http.Transport{DialContext: dial, TLSClientConfig: tc, ForceAttemptHTTP2: true, ResponseHeaderTimeout: 5 * time.Minute}
	// An upgrade (a WebSocket) needs HTTP/1.1 to the host as well.
	p.up1 = &http.Transport{DialContext: dial, TLSClientConfig: tc.Clone(), TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}, ResponseHeaderTimeout: 5 * time.Minute}
	p.mu.Unlock()
	return env, nil
}

// intercept answers a CONNECT to a bound host: it ends the run's TLS with a certificate from the run's CA and
// serves the requests inside, each sent on to host over TLS checked against the real roots.
func (p *Proxy) intercept(w http.ResponseWriter, host, port string) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no hijack", http.StatusInternalServerError)
		return
	}
	cert, err := p.ca.leaf(host)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	down, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	_, _ = down.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	tc := tls.Server(&bufConn{Conn: down, r: buf.Reader}, &tls.Config{Certificates: []tls.Certificate{*cert}, NextProtos: []string{"http/1.1"}, MinVersion: tls.VersionTLS12})
	ln := newOneListener(tc)
	srv := &http.Server{
		Handler:           &swapHandler{p: p, host: host, target: net.JoinHostPort(host, port)},
		ReadHeaderTimeout: 30 * time.Second,
		ConnState: func(_ net.Conn, s http.ConnState) {
			if s == http.StateClosed || s == http.StateHijacked {
				_ = ln.Close()
			}
		},
	}
	go func() { _ = srv.Serve(ln) }()
}

// swapHandler sends the run's requests to one bound host with the values in.
type swapHandler struct {
	p            *Proxy
	host, target string
}

// hopHeaders are not passed on. Accept-Encoding is dropped so the answer comes back readable to swap.
var hopHeaders = []string{"Proxy-Connection", "Proxy-Authorization", "Keep-Alive", "Te", "Trailer", "Accept-Encoding"}

// maxBuffered is the largest body swapped whole, keeping its length; a larger one streams.
const maxBuffered = 16 << 20

func (h *swapHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	out, back := h.p.swapsFor(h.host)
	req, err := h.outbound(r, out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	h.p.mu.Lock()
	rt := h.p.up
	if req.Header.Get("Upgrade") != "" {
		rt = h.p.up1
	}
	h.p.mu.Unlock()
	res, err := rt.RoundTrip(req)
	if err != nil {
		http.Error(w, "Egress proxy: "+h.host+": "+back.str(err.Error()), http.StatusBadGateway)
		return
	}
	if res.StatusCode == http.StatusSwitchingProtocols {
		upgrade(w, res, back)
		return
	}
	defer func() { _ = res.Body.Close() }()
	for k, vs := range res.Header {
		if k == "Content-Length" {
			continue
		}
		for _, v := range vs {
			w.Header().Add(k, back.str(v))
		}
	}
	w.WriteHeader(res.StatusCode)
	copyFlushing(w, back.reader(res.Body))
}

// outbound is r as it goes to the host: the stand-ins in its path, query, headers and body swapped for values.
func (h *swapHandler) outbound(r *http.Request, sw *replacer) (*http.Request, error) {
	u, err := url.ParseRequestURI(sw.str(r.URL.RequestURI()))
	if err != nil {
		return nil, err
	}
	u.Scheme, u.Host = "https", h.target
	var body io.Reader
	size := int64(-1)
	switch {
	case r.Body == nil || r.Body == http.NoBody || r.ContentLength == 0:
	case r.ContentLength > 0 && r.ContentLength <= maxBuffered:
		b, err := io.ReadAll(io.LimitReader(r.Body, maxBuffered))
		if err != nil {
			return nil, err
		}
		b = sw.bytes(b)
		body, size = bytes.NewReader(b), int64(len(b))
	default:
		body = sw.reader(r.Body)
	}
	out, err := http.NewRequestWithContext(r.Context(), r.Method, u.String(), body) //nolint:gosec // G704: a proxy sends requests on by design; the host is the CONNECT target, which passed the run's network policy
	if err != nil {
		return nil, err
	}
	if body != nil {
		out.ContentLength = size
	}
	for k, vs := range r.Header {
		if skipHeader(k, r) {
			continue
		}
		for _, v := range vs {
			out.Header.Add(k, swapHeader(k, v, sw))
		}
	}
	out.Host = h.host
	if _, port, _ := net.SplitHostPort(h.target); port != "443" {
		out.Host = h.target
	}
	return out, nil
}

func skipHeader(k string, r *http.Request) bool {
	for _, h := range hopHeaders {
		if strings.EqualFold(k, h) {
			return true
		}
	}
	// Connection and Upgrade go on only for an upgrade.
	if strings.EqualFold(k, "Connection") || strings.EqualFold(k, "Upgrade") {
		return r.Header.Get("Upgrade") == ""
	}
	return false
}

// swapHeader swaps a header's value; a Basic authorization is opened, swapped and closed again.
func swapHeader(k, v string, sw *replacer) string {
	if strings.EqualFold(k, "Authorization") {
		if enc, ok := strings.CutPrefix(v, "Basic "); ok {
			if raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(enc)); err == nil {
				return "Basic " + base64.StdEncoding.EncodeToString(sw.bytes(raw))
			}
		}
	}
	return sw.str(v)
}

// upgrade passes a switched connection (a WebSocket) on as it is, once its answer is swapped back.
func upgrade(w http.ResponseWriter, res *http.Response, back *replacer) {
	up, ok := res.Body.(io.ReadWriteCloser)
	hj, ok2 := w.(http.Hijacker)
	if !ok || !ok2 {
		_ = res.Body.Close()
		http.Error(w, "cannot switch protocols", http.StatusBadGateway)
		return
	}
	down, buf, err := hj.Hijack()
	if err != nil {
		_ = up.Close()
		return
	}
	_, _ = fmt.Fprintf(down, "HTTP/1.1 %s\r\n", res.Status)
	for k, vs := range res.Header {
		for _, v := range vs {
			_, _ = fmt.Fprintf(down, "%s: %s\r\n", k, back.str(v))
		}
	}
	_, _ = io.WriteString(down, "\r\n")
	go func() {
		defer func() { _ = up.Close(); _ = down.Close() }()
		done := make(chan struct{}, 2)
		go func() { _, _ = io.Copy(up, buf); done <- struct{}{} }()
		go func() { _, _ = io.Copy(down, up); done <- struct{}{} }()
		<-done
	}()
}

// copyFlushing copies an answer to the run as it arrives, so a stream (server-sent events) is not held back.
func copyFlushing(w http.ResponseWriter, r io.Reader) {
	f, _ := w.(http.Flusher)
	b := make([]byte, 32<<10)
	for {
		n, err := r.Read(b)
		if n > 0 {
			if _, werr := w.Write(b[:n]); werr != nil {
				return
			}
			if f != nil {
				f.Flush()
			}
		}
		if err != nil {
			return
		}
	}
}

// bufConn reads what the CONNECT's reader already holds before the connection itself.
type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// oneListener hands out one connection, then waits until it is closed.
type oneListener struct {
	ch   chan net.Conn
	done chan struct{}
	once sync.Once
	addr net.Addr
}

func newOneListener(c net.Conn) *oneListener {
	l := &oneListener{ch: make(chan net.Conn, 1), done: make(chan struct{}), addr: c.LocalAddr()}
	l.ch <- c
	return l
}

func (l *oneListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *oneListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *oneListener) Addr() net.Addr { return l.addr }
