package pushgate

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const writeToken = "ghs_write"

// git runs git in dir with no configuration of the computer's own, and its combined output.
func git(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func must(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git(t, dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return out
}

// upstream is a git host with acme/web that takes pushes only with the App's write token.
func upstream(t *testing.T) (url, root string) {
	t.Helper()
	root = t.TempDir()
	bare := filepath.Join(root, "acme", "web.git")
	must(t, "", "init", "-q", "--bare", "-b", "main", bare)
	seed := t.TempDir()
	must(t, seed, "init", "-q", "-b", "main")
	must(t, seed, "-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "-q", "--allow-empty", "-m", "start")
	must(t, seed, "push", "-q", bare, "main")
	backend := filepath.Join(must(t, "", "--exec-path"), "git-http-backend")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pass, _ := r.BasicAuth(); pass != writeToken {
			w.Header().Set("WWW-Authenticate", `Basic realm="GitHub"`)
			http.Error(w, "bad credentials", http.StatusUnauthorized)
			return
		}
		h := &cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1", "REMOTE_USER=x-access-token"}}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, root
}

// gate is a Service in front of the upstream, whose computers name themselves in a header, as a test.
func gate(t *testing.T, web string) (*Service, string, *[]string) {
	t.Helper()
	var audits []string
	s := &Service{
		Machine: func(r *http.Request) (string, int, string) {
			if m := r.Header.Get("X-Machine"); m != "" {
				return m, 0, ""
			}
			return "", http.StatusUnauthorized, "no certificate"
		},
		Token: func(context.Context, string) (string, error) { return writeToken, nil },
		Web:   func() string { return web },
		Audit: func(_ context.Context, actor, action string, _ any) { audits = append(audits, actor+" "+action) },
	}
	mux := http.NewServeMux()
	for pattern, h := range s.Routes() {
		mux.HandleFunc(pattern, h)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return s, srv.URL + "/v1/push/acme/web", &audits
}

// work is a clone of the upstream with one commit on top of main.
func work(t *testing.T, web string) string {
	t.Helper()
	dir := t.TempDir()
	must(t, dir, "-c", "http.extraHeader=Authorization: Basic "+basic(writeToken), "clone", "-q", web+"/acme/web.git", ".")
	must(t, dir, "-c", "user.name=w", "-c", "user.email=w@example.com", "commit", "-q", "--allow-empty", "-m", "work")
	return dir
}

func basic(token string) string {
	return base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
}

// push pushes refspec from dir through the gate as machine with permit.
func push(t *testing.T, dir, to, machine, permit, refspec string) (string, error) {
	t.Helper()
	return git(t, dir, "-c", "http.extraHeader=Authorization: Bearer "+permit, "-c", "http.extraHeader=X-Machine: "+machine,
		"push", to, refspec)
}

func headOf(t *testing.T, root, ref string) string {
	t.Helper()
	out, err := git(t, filepath.Join(root, "acme", "web.git"), "rev-parse", "--verify", "-q", ref)
	if err != nil {
		return ""
	}
	return out
}

func TestAPushToTheThreadsOwnBranchPassesWithTheAppsToken(t *testing.T) {
	t.Parallel()
	web, root := upstream(t)
	s, to, audits := gate(t, web)
	dir := work(t, web)
	permit := s.Issue("m1", "acme/web", []string{"refs/heads/thread/t1"})
	if out, err := push(t, dir, to, "m1", permit, "HEAD:refs/heads/thread/t1"); err != nil {
		t.Fatalf("own branch: %v: %s", err, out)
	}
	if got, want := headOf(t, root, "refs/heads/thread/t1"), must(t, dir, "rev-parse", "HEAD"); got != want {
		t.Fatalf("thread/t1 at %q, want %q", got, want)
	}
	if len(*audits) == 0 || (*audits)[len(*audits)-1] != "machine:m1 git.push" {
		t.Fatalf("audits %v", *audits)
	}
}

func TestAPushToAnyOtherRefIsRefusedWhole(t *testing.T) {
	t.Parallel()
	web, root := upstream(t)
	s, to, _ := gate(t, web)
	dir := work(t, web)
	main := headOf(t, root, "refs/heads/main")
	permit := s.Issue("m1", "acme/web", []string{"refs/heads/thread/t1"})
	for _, refspec := range []string{"HEAD:main", "HEAD:refs/heads/zeus/integration", "HEAD:refs/tags/v1"} {
		out, err := push(t, dir, to, "m1", permit, refspec)
		if err == nil || !strings.Contains(out, "[remote rejected]") || !strings.Contains(out, "pushes go only to thread/t1") {
			t.Fatalf("%s: %v: %s", refspec, err, out)
		}
	}
	out, err := git(t, dir, "-c", "http.extraHeader=Authorization: Bearer "+permit, "-c", "http.extraHeader=X-Machine: m1",
		"push", to, "HEAD:refs/heads/thread/t1", "HEAD:main")
	if err == nil || !strings.Contains(out, "not this thread's") {
		t.Fatalf("own and another branch at once: %v: %s", err, out)
	}
	if headOf(t, root, "refs/heads/main") != main || headOf(t, root, "refs/heads/thread/t1") != "" || headOf(t, root, "refs/tags/v1") != "" {
		t.Fatal("a refused push moved a ref")
	}
}

func TestAPushNeedsAPermitForThatComputerAndRepository(t *testing.T) {
	t.Parallel()
	web, root := upstream(t)
	s, to, audits := gate(t, web)
	dir := work(t, web)
	permit := s.Issue("m1", "acme/web", []string{"refs/heads/thread/t1"})
	other := s.Issue("m1", "acme/api", []string{"refs/heads/thread/t1"})
	cases := map[string][2]string{
		"no permit":          {"m1", "push-permit:nonsense"},
		"another computer":   {"m2", permit},
		"another repository": {"m1", other},
	}
	for name, c := range cases {
		if out, err := push(t, dir, to, c[0], c[1], "HEAD:refs/heads/thread/t1"); err == nil {
			t.Fatalf("%s: the push passed: %s", name, out)
		}
	}
	if headOf(t, root, "refs/heads/thread/t1") != "" {
		t.Fatal("a push with no permit landed")
	}
	for _, a := range *audits {
		if a == "machine:m1 git.push" || a == "machine:m2 git.push" {
			t.Fatalf("a refused push was audited as pushed: %v", *audits)
		}
	}
}

func TestAPermitEnds(t *testing.T) {
	t.Parallel()
	s := &Service{}
	token := s.Issue("m1", "Acme/Web", []string{"refs/heads/thread/t1"})
	if _, ok := s.permit(token, "m1", "acme/web"); !ok {
		t.Fatal("a fresh permit is not live")
	}
	s.mu.Lock()
	p := s.permits[token]
	p.until = p.until.Add(-2 * permitLife)
	s.permits[token] = p
	s.mu.Unlock()
	if _, ok := s.permit(token, "m1", "acme/web"); ok {
		t.Fatal("a permit past its life still lets a push through")
	}
	if _, ok := s.permit(token, "", "acme/web"); ok {
		t.Fatal("a request from no computer passed")
	}
}
