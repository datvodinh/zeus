package workplace

import (
	"cmp"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/egress"
)

// last is the value exec gives a process for key: the last one in env.
func last(env []string, key string) string {
	v := ""
	for _, kv := range env {
		if k, val, _ := strings.Cut(kv, "="); k == key {
			v = val
		}
	}
	return v
}

// Bug: with bubblewrap, threads never started from the integration branch: the fetch ran on the computer with the
// run's bridge proxy, which exists only inside its namespace. Property: whatever both environments hold, the fetch
// gets the run's proxy as this computer reaches it, and every other variable as the run has it.
func TestTheBaseFetchUsesTheProxyThisComputerReaches(t *testing.T) {
	keys := []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "NO_PROXY", "no_proxy", "GIT_CONFIG_COUNT", "GIT_TERMINAL_PROMPT", "STRIPE_API_KEY", "HOME"}
	values := []string{"", "http://127.0.0.1:3128", "http://127.0.0.1:41234", "127.0.0.1,::1", "*", "0", "sk_test_x"}
	envOf := func(t *rapid.T, label string) map[string]string {
		return rapid.MapOf(rapid.SampledFrom(keys), rapid.SampledFrom(values)).Draw(t, label)
	}
	rapid.Check(t, func(t *rapid.T) {
		host, run := envOf(t, "computer"), envOf(t, "run")
		var hostEnv []string
		for k, v := range host {
			hostEnv = append(hostEnv, k+"="+v)
		}
		proxy := egress.EnvFor(rapid.SampledFrom([]string{"http://127.0.0.1:41234", "http://127.0.0.1:50000"}).Draw(t, "proxy"))
		env := baseEnv(hostEnv, run, proxy)
		for k, want := range proxy {
			if got := last(env, k); got != want {
				t.Fatalf("%s is %q, want the proxy this computer reaches, %q", k, got, want)
			}
		}
		for k, want := range run {
			if _, isProxy := proxy[k]; isProxy {
				continue
			}
			if got := last(env, k); got != want {
				t.Fatalf("%s is %q, want the run's %q", k, got, want)
			}
		}
	})
}

// Bug: a thread whose saved work could not be restored started from the default branch, or from the first commit that the
// clone ever had. Property: whatever checkout a thread has, and with saved work that cannot be restored or without any, it
// starts at what its base branch is on origin then, or the default branch when there is no such branch.
func TestAThreadStartsFromItsBaseBranch(t *testing.T) {
	t.Parallel()
	origin := gitRepo(t)
	heads := map[string]string{"main": git(t, origin, "rev-parse", "HEAD")}
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "-q", origin, checkout)
	b := remoteAt(origin)
	b.HTTP = http.NotFoundHandler()
	places := newPlaces(t, b, Config{Repos: fixed(map[string]string{"acme/named": checkout})})
	threads := 0
	rapid.Check(t, func(rt *rapid.T) {
		if branch := rapid.SampledFrom([]string{"", "main", "integration"}).Draw(rt, "a commit on"); branch != "" {
			git(t, origin, "checkout", "-q", "-B", branch, cmp.Or(heads[branch], heads["main"]))
			heads[branch] = commit(t, origin, fmt.Sprintf("c%d", threads))
			git(t, origin, "checkout", "-q", "main")
		}
		threads++
		a := assigned(fmt.Sprintf("r%d", threads), "codex")
		a.Thread.Needs = &pb.Needs{Repo: rapid.SampledFrom([]string{"acme/named", "acme/web"}).Draw(rt, "repository")}
		a.BaseBranch = rapid.SampledFrom([]string{"main", "integration", "no-such-branch"}).Draw(rt, "base branch")
		if rapid.Bool().Draw(rt, "with saved work") {
			a.Checkpoint = &pb.Checkpoint{Id: "ck1"}
		}
		p := places.Open(a, Stream{})
		defer p.Close()
		if err := p.folder(t.Context()); err != nil {
			rt.Fatal(err)
		}
		if a.Checkpoint != nil != (p.RestoreError() != "") {
			rt.Fatalf("why it could not be restored: %q", p.RestoreError())
		}
		var d *doors.Doors
		if p.Behind() {
			if _, there := heads[a.BaseBranch]; there && a.Thread.Needs.Repo == "acme/web" {
				rt.Fatal("the branch is fetched once more")
			}
			d = opened(t, p)
		}
		if err := p.FromBase(t.Context(), d); err != nil {
			rt.Fatal(err)
		}
		want, there := heads[a.BaseBranch]
		if !there {
			want = heads["main"]
			if a.Thread.Needs.Repo == "acme/named" && a.Checkpoint == nil {
				want = git(t, checkout, "rev-parse", "HEAD") // a checkout of yours stays where you have it
			}
		}
		if got := git(t, p.Cwd(), "rev-parse", "HEAD"); got != want {
			rt.Fatalf("it starts from %q, want %q", git(t, p.Cwd(), "log", "-1", "--format=%s %d"), git(t, origin, "log", "-1", "--format=%s %d", want))
		}
	})
}
