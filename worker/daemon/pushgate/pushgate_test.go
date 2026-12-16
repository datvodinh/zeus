package pushgate

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// broker is a stand-in for the broker's gate: it records what reaches it and serves the push with git itself.
type broker struct {
	mu   sync.Mutex
	seen []string
	root string
	srv  *httptest.Server
}

func startBroker(t *testing.T) *broker {
	t.Helper()
	b := &broker{root: t.TempDir()}
	backend := filepath.Join(strings.TrimSpace(gitOut(t, "", "--exec-path")), "git-http-backend")
	b.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		b.seen = append(b.seen, r.Method+" "+r.URL.RequestURI()+" "+r.Header.Get("Authorization"))
		b.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer permit-1" {
			http.Error(w, "no permit to push to acme/web from this computer", http.StatusForbidden)
			return
		}
		rest, ok := strings.CutPrefix(r.URL.Path, "/v1/push/acme/web/")
		if !ok {
			http.NotFound(w, r)
			return
		}
		r.URL.Path = "/acme/web.git/" + rest
		h := &cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + b.root, "GIT_HTTP_EXPORT_ALL=1", "REMOTE_USER=x-access-token"}}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(b.srv.Close)
	return b
}

func (b *broker) requests() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.seen...)
}

func (b *broker) forwarder() *Forwarder {
	return &Forwarder{Broker: func() (*http.Client, string, error) { return b.srv.Client(), b.srv.URL, nil }}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// gitEnv is the configuration a run's git has: pushes go to the gate through proxy, and the credential helper
// answers the gate's host with a permit.
func gitEnv(proxy, permit string) []string {
	kv := append(GitConfig(), ProxyConfig(proxy), [2]string{"credential.helper", "!f() { test \"$1\" = get && echo username=x-push-permit && echo password=" + permit + "; }; f"})
	env := append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0", fmt.Sprintf("GIT_CONFIG_COUNT=%d", len(kv)))
	for i, c := range kv {
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, c[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, c[1]))
	}
	return env
}

func work(t *testing.T, b *broker) string {
	t.Helper()
	bare := filepath.Join(b.root, "acme", "web.git")
	gitOut(t, "", "init", "-q", "--bare", bare)
	dir := t.TempDir()
	gitOut(t, dir, "init", "-q", "-b", "main")
	gitOut(t, dir, "-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "-q", "--allow-empty", "-m", "work")
	gitOut(t, dir, "remote", "add", "origin", "https://github.example/acme/web.git")
	return dir
}

func push(dir string, env []string, ref string) (string, error) {
	cmd := exec.Command("git", "push", "origin", ref)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// git's push of an https remote goes to the gate's host through the daemon's proxy, asks for a permit, and lands
// through the broker with it; fetches never come this way.
func TestAPushGoesThroughTheGateWithItsPermit(t *testing.T) {
	b := startBroker(t)
	proxy, stop, err := Serve(b.forwarder())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	dir := work(t, b)
	if out, err := push(dir, gitEnv(proxy, "permit-1"), "HEAD:refs/heads/thread/t1"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(gitOut(t, filepath.Join(b.root, "acme", "web.git"), "log", "-1", "--format=%s", "thread/t1")); got != "work" {
		t.Fatalf("the branch has %q", got)
	}
	seen := b.requests()
	if len(seen) != 2 || seen[0] != "GET /v1/push/acme/web/info/refs?service=git-receive-pack Bearer permit-1" ||
		!strings.HasPrefix(seen[1], "POST /v1/push/acme/web/git-receive-pack Bearer permit-1") {
		t.Fatalf("the broker saw %q", seen)
	}
	if out, err := push(dir, gitEnv(proxy, "permit-2"), "HEAD:refs/heads/thread/t2"); err == nil || !strings.Contains(out, "no permit to push") {
		t.Fatalf("a push with a permit the broker refuses: %v\n%s", err, out)
	}
}

func TestTheForwarderTakesOnlyPushes(t *testing.T) {
	b := startBroker(t)
	f := b.forwarder()
	cases := []struct {
		name, method, target, auth string
		want                       int
	}{
		{"no permit yet", http.MethodGet, "/github.com/acme/web.git/info/refs?service=git-receive-pack", "", http.StatusUnauthorized},
		{"a fetch", http.MethodGet, "/github.com/acme/web.git/info/refs?service=git-upload-pack", "permit-1", http.StatusForbidden},
		{"a fetch's pack", http.MethodPost, "/github.com/acme/web.git/git-upload-pack", "permit-1", http.StatusForbidden},
		{"no repository", http.MethodGet, "/github.com/acme/info/refs?service=git-receive-pack", "permit-1", http.StatusForbidden},
		{"a dotted owner", http.MethodGet, "/github.com/../web.git/info/refs?service=git-receive-pack", "permit-1", http.StatusNotFound},
		{"an escaped slash", http.MethodGet, "/github.com/acme/w%2Fb.git/info/refs?service=git-receive-pack", "permit-1", http.StatusForbidden},
		{"no host", http.MethodGet, "/acme/web.git/info/refs?service=git-receive-pack", "permit-1", http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(c.method, "http://push.gate.invalid"+c.target, nil)
			if c.auth != "" {
				req.SetBasicAuth("x-push-permit", c.auth)
			}
			w := httptest.NewRecorder()
			f.ServeHTTP(w, req)
			if w.Code != c.want {
				t.Fatalf("status %d, want %d: %s", w.Code, c.want, w.Body)
			}
			if c.want == http.StatusUnauthorized && !strings.HasPrefix(w.Header().Get("WWW-Authenticate"), "Basic") {
				t.Fatalf("no challenge: %v", w.Header())
			}
		})
	}
	if seen := b.requests(); len(seen) != 0 {
		t.Fatalf("the broker was asked %q", seen)
	}
}

func TestTheGatesProxyReachesOnlyTheGate(t *testing.T) {
	b := startBroker(t)
	proxy, stop, err := Serve(b.forwarder())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	u, _ := url.Parse(proxy)
	tr := &http.Transport{Proxy: http.ProxyURL(u)}
	t.Cleanup(tr.CloseIdleConnections)
	res, err := (&http.Client{Transport: tr}).Get("http://example.com/acme/web.git/info/refs?service=git-receive-pack")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "only reaches") || len(b.requests()) != 0 {
		t.Fatalf("status %d: %s", res.StatusCode, body)
	}
}
