// Package egress is the per-run egress proxy. Every outbound connection a run makes goes through it: HTTP
// CONNECT for TLS and absolute-URI requests for plain HTTP. The proxy resolves DNS itself, so a run never needs a
// resolver, and asks Decide once per host. Inside a sandbox the proxy is reached over a unix socket bound in,
// so the run has no other way out.
package egress

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Decide answers whether a run may reach host; reason is shown to the run when it may not.
type Decide func(ctx context.Context, host string) (ok bool, reason string)

// Proxy is one run's egress proxy.
type Proxy struct {
	decide Decide
	// URL is the proxy address for HTTP(S)_PROXY on the host (http://127.0.0.1:port).
	URL string
	lns []net.Listener

	mu      sync.Mutex
	allowed map[string]bool
	waits   map[string]*sync.Mutex
	srv     *http.Server
	passes  map[string]http.Handler
}

// Start listens on a free localhost port, and on unixSock when it is not empty.
func Start(decide Decide, unixSock string) (*Proxy, error) {
	p := &Proxy{decide: decide, allowed: map[string]bool{}, waits: map[string]*sync.Mutex{}}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	p.lns = append(p.lns, ln)
	p.URL = "http://" + ln.Addr().String()
	if unixSock != "" {
		ul, err := net.Listen("unix", unixSock)
		if err != nil {
			_ = ln.Close()
			return nil, err
		}
		p.lns = append(p.lns, ul)
	}
	p.srv = &http.Server{Handler: p, ReadHeaderTimeout: 30 * time.Second}
	for _, l := range p.lns {
		go func() { _ = p.srv.Serve(l) }()
	}
	return p, nil
}

// Pass has h answer plain HTTP requests for host instead of the network: a host only this daemon answers.
func (p *Proxy) Pass(host string, h http.Handler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.passes == nil {
		p.passes = map[string]http.Handler{}
	}
	p.passes[strings.ToLower(host)] = h
}

func (p *Proxy) passFor(host string) http.Handler {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.passes[strings.ToLower(host)]
}

// Close stops the proxy and every open tunnel.
func (p *Proxy) Close() { _ = p.srv.Close() }

// Env is the environment that points a process at the proxy.
func (p *Proxy) Env() map[string]string { return EnvFor(p.URL) }

// EnvFor points a process at a proxy URL (inside a sandbox, the bridge).
func EnvFor(url string) map[string]string {
	return map[string]string{
		"HTTPS_PROXY": url, "https_proxy": url, "HTTP_PROXY": url, "http_proxy": url, "ALL_PROXY": url,
		// Only raw loopback addresses skip the proxy; names (localhost included) go through it and its allowlist.
		"NO_PROXY": "127.0.0.1,::1", "no_proxy": "127.0.0.1,::1",
	}
}

// check decides a host once; concurrent requests for the same host wait for the first answer.
func (p *Proxy) check(ctx context.Context, host string) (bool, string) {
	host = strings.ToLower(host)
	p.mu.Lock()
	if p.allowed[host] {
		p.mu.Unlock()
		return true, ""
	}
	w := p.waits[host]
	if w == nil {
		w = &sync.Mutex{}
		p.waits[host] = w
	}
	p.mu.Unlock()
	w.Lock()
	defer w.Unlock()
	p.mu.Lock()
	done := p.allowed[host]
	p.mu.Unlock()
	if done {
		return true, ""
	}
	ok, reason := p.decide(ctx, host)
	if ok {
		p.mu.Lock()
		p.allowed[host] = true
		p.mu.Unlock()
	}
	return ok, reason
}

func refuse(w http.ResponseWriter, host, reason string) {
	if reason == "" {
		reason = "not on this run's network allowlist"
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Egress-Refused", host)
	w.WriteHeader(http.StatusForbidden)
	_, _ = io.WriteString(w, "Blocked by the egress proxy: "+host+": "+reason+"\n")
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.connect(w, r)
		return
	}
	if r.URL.Host == "" {
		http.Error(w, "this is an egress proxy", http.StatusBadRequest)
		return
	}
	host := r.URL.Hostname()
	if h := p.passFor(host); h != nil {
		h.ServeHTTP(w, r)
		return
	}
	if ok, reason := p.check(r.Context(), host); !ok {
		refuse(w, host, reason)
		return
	}
	out := r.Clone(r.Context())
	out.RequestURI = ""
	for _, h := range []string{"Proxy-Connection", "Proxy-Authorization", "Connection", "Keep-Alive", "Te", "Trailer", "Upgrade"} {
		out.Header.Del(h)
	}
	res, err := transport.RoundTrip(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = res.Body.Close() }()
	for k, vs := range res.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(res.StatusCode)
	_, _ = io.Copy(w, res.Body)
}

var transport = &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 30 * time.Second}).DialContext, ResponseHeaderTimeout: 5 * time.Minute}

func (p *Proxy) connect(w http.ResponseWriter, r *http.Request) {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		host, port = r.Host, "443"
	}
	if p.passFor(host) != nil {
		refuse(w, host, "this computer answers it over plain HTTP only")
		return
	}
	if ok, reason := p.check(r.Context(), host); !ok {
		refuse(w, host, reason)
		return
	}
	up, err := (&net.Dialer{Timeout: 30 * time.Second}).DialContext(r.Context(), "tcp", net.JoinHostPort(host, port))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		_ = up.Close()
		http.Error(w, "no hijack", http.StatusInternalServerError)
		return
	}
	down, buf, err := hj.Hijack()
	if err != nil {
		_ = up.Close()
		return
	}
	_, _ = down.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	go pipe(up, down, buf)
}

func pipe(up, down net.Conn, buf *bufio.ReadWriter) {
	defer func() { _ = up.Close(); _ = down.Close() }()
	done := make(chan struct{}, 2)
	go func() {
		if n := buf.Reader.Buffered(); n > 0 {
			b, _ := buf.Peek(n)
			_, _ = up.Write(b)
		}
		_, _ = io.Copy(up, down)
		done <- struct{}{}
	}()
	go func() { _, _ = io.Copy(down, up); done <- struct{}{} }()
	<-done
}

// serveBridge forwards each connection on a TCP listener inside a sandbox to the proxy's unix socket. The sandbox has
// only loopback, so this is its one way out.
func serveBridge(ctx context.Context, ln net.Listener, unixSock string) error {
	go func() { <-ctx.Done(); _ = ln.Close() }()
	for {
		c, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go func() {
			up, err := net.Dial("unix", unixSock)
			if err != nil {
				_ = c.Close()
				return
			}
			go func() { _, _ = io.Copy(up, c); _ = up.Close() }()
			_, _ = io.Copy(c, up)
			_ = c.Close()
		}()
	}
}

// RunBridged is the sandbox's first process: it starts the bridge, then runs argv and returns its exit code.
func RunBridged(ctx context.Context, listen, unixSock string, argv []string) int {
	if len(argv) == 0 {
		return 2
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		_, _ = os.Stderr.WriteString("egress bridge: " + err.Error() + "\n")
		return 127
	}
	bctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _ = serveBridge(bctx, ln, unixSock) }()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		if ee.ExitCode() >= 0 {
			return ee.ExitCode()
		}
		return 128
	default:
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		return 127
	}
}
