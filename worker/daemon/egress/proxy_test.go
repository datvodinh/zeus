package egress

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPlainHTTPToAnAllowedHostIsSentOnWithoutProxyHeaders(t *testing.T) {
	t.Parallel()
	var got *http.Request
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		body, _ := io.ReadAll(r.Body)
		w.Header().Add("X-Up", "one")
		w.Header().Add("X-Up", "two")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write(append([]byte("echo:"), body...))
	}))
	t.Cleanup(up.Close)
	d := allowLoopback()
	c := clientVia(t, startProxy(t, d), nil)
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, up.URL+"/path?q=1", strings.NewReader("hello"))
	req.Header.Set("Proxy-Authorization", "Basic c2VjcmV0")
	req.Header.Set("X-Kept", "yes")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusTeapot || string(body) != "echo:hello" {
		t.Fatalf("status %d body %q", res.StatusCode, body)
	}
	if v := res.Header.Values("X-Up"); len(v) != 2 {
		t.Fatalf("answer headers %v, want both values", v)
	}
	if got.URL.RequestURI() != "/path?q=1" || got.Header.Get("X-Kept") != "yes" {
		t.Fatalf("upstream saw %s with X-Kept %q", got.URL.RequestURI(), got.Header.Get("X-Kept"))
	}
	if got.Header.Get("Proxy-Authorization") != "" {
		t.Fatal("the proxy's own credentials reached the host")
	}
	if len(d.asked) != 1 || d.asked[0] != "127.0.0.1" {
		t.Fatalf("the policy was asked about %v, want the host without its port", d.asked)
	}
}

func TestPlainHTTPToARefusedHostNeverReachesIt(t *testing.T) {
	t.Parallel()
	reached := false
	up := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	t.Cleanup(up.Close)
	c := clientVia(t, startProxy(t, &decider{reason: "ask the owner"}), nil)
	res, err := c.Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusForbidden || res.Header.Get("X-Egress-Refused") != "127.0.0.1" {
		t.Fatalf("status %d, X-Egress-Refused %q", res.StatusCode, res.Header.Get("X-Egress-Refused"))
	}
	if !strings.Contains(string(body), "ask the owner") {
		t.Fatalf("the reason is not shown to the run: %q", body)
	}
	if reached {
		t.Fatal("a refused request reached the host")
	}
}

func TestPlainHTTPToAHostThatIsDownIsABadGateway(t *testing.T) {
	t.Parallel()
	c := clientVia(t, startProxy(t, allowLoopback()), nil)
	res, err := c.Get("http://127.0.0.1:" + closedPort(t) + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", res.StatusCode)
	}
}

func TestConnectToAnAllowedHostIsATunnelTheProxyDoesNotOpen(t *testing.T) {
	t.Parallel()
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write(append([]byte("tls:"), body...))
	}))
	t.Cleanup(up.Close)
	d := allowLoopback()
	// The client trusts only the host's own certificate, so an answer proves the proxy did not end TLS itself.
	c := clientVia(t, startProxy(t, d), serverRoots(up))
	for range 2 {
		res, err := c.Post(up.URL, "text/plain", strings.NewReader("ping"))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if string(body) != "tls:ping" {
			t.Fatalf("body %q", body)
		}
	}
	if d.count() != 1 {
		t.Fatalf("the policy was asked %d times, want once a host", d.count())
	}
}

// connect sends a raw CONNECT and returns the proxy's status line and whole answer.
func connect(t *testing.T, p *Proxy, target string) (status, rest string) {
	t.Helper()
	conn, err := net.Dial("tcp", strings.TrimPrefix(p.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := io.WriteString(conn, "CONNECT "+target+" HTTP/1.1\r\nHost: "+target+"\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(conn)
	status, rest, _ = strings.Cut(string(b), "\r\n")
	return status, rest
}

func TestConnectToARefusedHostIsForbiddenWithTheReason(t *testing.T) {
	t.Parallel()
	d := &decider{}
	p := startProxy(t, d)
	status, rest := connect(t, p, "blocked.example.com:443")
	if !strings.Contains(status, "403") {
		t.Fatalf("status line %q, want 403", status)
	}
	if !strings.Contains(rest, "X-Egress-Refused: blocked.example.com") || !strings.Contains(rest, "not on this run's network allowlist") {
		t.Fatalf("answer %q", rest)
	}
	if len(d.asked) != 1 || d.asked[0] != "blocked.example.com" {
		t.Fatalf("the policy was asked about %v", d.asked)
	}
}

func TestConnectWithoutAPortAsksThePolicyAboutTheBareHost(t *testing.T) {
	t.Parallel()
	d := &decider{}
	status, _ := connect(t, startProxy(t, d), "blocked.example.com")
	if !strings.Contains(status, "403") {
		t.Fatalf("status line %q, want 403", status)
	}
	if len(d.asked) != 1 || d.asked[0] != "blocked.example.com" {
		t.Fatalf("the policy was asked about %v", d.asked)
	}
}

func TestConnectToAHostThatIsDownIsABadGateway(t *testing.T) {
	t.Parallel()
	status, _ := connect(t, startProxy(t, allowLoopback()), "127.0.0.1:"+closedPort(t))
	if !strings.Contains(status, "502") {
		t.Fatalf("status line %q, want 502", status)
	}
}

func TestCloseStopsTheProxy(t *testing.T) {
	t.Parallel()
	p, err := Start(allowLoopback().decide, "")
	if err != nil {
		t.Fatal(err)
	}
	p.Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, err := net.Dial("tcp", strings.TrimPrefix(p.URL, "http://"))
		if err != nil {
			return
		}
		_ = conn.Close()
		if time.Now().After(deadline) {
			t.Fatal("the proxy still accepts connections after Close")
		}
		runtime.Gosched()
	}
}

func unixSocket(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the sandbox that reaches the proxy over a unix socket exists on Linux and macOS only")
	}
	// A socket path is capped near 100 bytes, which a test's own temp dir can pass on macOS.
	dir, err := os.MkdirTemp("", "eg") //nolint:usetesting // t.TempDir is too long a path for a unix socket on macOS
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "s")
}

func TestTheBridgeCarriesASandboxedRunToTheProxysUnixSocket(t *testing.T) {
	t.Parallel()
	sock := unixSocket(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "through") }))
	t.Cleanup(up.Close)
	p, err := Start(allowLoopback().decide, sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serveBridge(ctx, ln, sock) }()
	bridged := &Proxy{URL: "http://" + ln.Addr().String()}
	res, err := clientVia(t, bridged, nil).Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if string(body) != "through" {
		t.Fatalf("body %q", body)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("the bridge ended with %v when its context was cancelled", err)
	}
}

func TestStartFailsWhenTheUnixSocketCannotBeMade(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the unix socket is used on Linux and macOS only")
	}
	if _, err := Start(allowLoopback().decide, filepath.Join(t.TempDir(), "missing", "s")); err == nil {
		t.Fatal("no error for a socket in a folder that does not exist")
	}
}

func TestRunBridgedReturnsTheCommandsExitCode(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"0", "3"} {
		t.Setenv("EGRESS_TEST_EXIT", code)
		got := RunBridged(t.Context(), "127.0.0.1:0", "unused", []string{self})
		if want := int(code[0] - '0'); got != want {
			t.Errorf("exit code %d, want %d", got, want)
		}
	}
}

func TestRunBridgedRefusesWhatItCannotStart(t *testing.T) {
	t.Parallel()
	if got := RunBridged(t.Context(), "127.0.0.1:0", "unused", nil); got != 2 {
		t.Errorf("no command: %d, want 2", got)
	}
	if got := RunBridged(t.Context(), "256.0.0.1:bad", "unused", []string{"true"}); got != 127 {
		t.Errorf("a bad listen address: %d, want 127", got)
	}
	missing := filepath.Join(t.TempDir(), "no-such-command")
	if got := RunBridged(t.Context(), "127.0.0.1:0", "unused", []string{missing}); got != 127 {
		t.Errorf("a missing command: %d, want 127", got)
	}
}
