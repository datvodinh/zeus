package egress

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestEnvForPointsEveryProxyVariableAtTheURLAndSkipsOnlyRawLoopback(t *testing.T) {
	t.Parallel()
	env := EnvFor("http://127.0.0.1:9")
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY"} {
		if env[k] != "http://127.0.0.1:9" {
			t.Errorf("%s = %q", k, env[k])
		}
	}
	for _, k := range []string{"NO_PROXY", "no_proxy"} {
		if env[k] != "127.0.0.1,::1" {
			t.Errorf("%s = %q: names like localhost must go through the proxy", k, env[k])
		}
	}
}

func TestProxyEnvUsesItsOwnAddress(t *testing.T) {
	t.Parallel()
	p := startProxy(t, allowLoopback())
	if !strings.HasPrefix(p.URL, "http://127.0.0.1:") {
		t.Fatalf("the proxy listens on %q, not on loopback", p.URL)
	}
	if p.Env()["HTTPS_PROXY"] != p.URL {
		t.Fatalf("Env points at %q, not %q", p.Env()["HTTPS_PROXY"], p.URL)
	}
}

func TestARequestThatIsNotAProxyRequestIsRefused(t *testing.T) {
	t.Parallel()
	d := allowLoopback()
	p := startProxy(t, d)
	res, err := http.Get(p.URL + "/anything")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", res.StatusCode)
	}
	if d.count() != 0 {
		t.Fatal("the policy was asked about a request with no host")
	}
}

func TestRefuseNamesTheHostAndGivesADefaultReason(t *testing.T) {
	t.Parallel()
	cases := []struct{ reason, want string }{
		{"", "Blocked by the egress proxy: evil.test: not on this run's network allowlist\n"},
		{"ask the owner", "Blocked by the egress proxy: evil.test: ask the owner\n"},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		refuse(w, "evil.test", c.reason)
		if w.Code != http.StatusForbidden || w.Header().Get("X-Egress-Refused") != "evil.test" {
			t.Errorf("status %d, X-Egress-Refused %q", w.Code, w.Header().Get("X-Egress-Refused"))
		}
		if body, _ := io.ReadAll(w.Body); string(body) != c.want {
			t.Errorf("body %q, want %q", body, c.want)
		}
	}
}

func TestCheckAsksOnceForAnAllowedHostWhateverItsCase(t *testing.T) {
	t.Parallel()
	d := &decider{allow: map[string]bool{"api.example.com": true}}
	p := startProxy(t, d)
	for _, host := range []string{"api.example.com", "API.Example.COM", "api.example.com"} {
		if ok, _ := p.check(context.Background(), host); !ok {
			t.Fatalf("%s refused", host)
		}
	}
	if d.count() != 1 {
		t.Fatalf("the policy was asked %d times, want 1", d.count())
	}
}

func TestCheckAsksAgainForAHostThatWasRefused(t *testing.T) {
	t.Parallel()
	d := &decider{reason: "not yet"}
	p := startProxy(t, d)
	if ok, reason := p.check(context.Background(), "later.example.com"); ok || reason != "not yet" {
		t.Fatalf("check = %v, %q", ok, reason)
	}
	d.mu.Lock()
	d.allow = map[string]bool{"later.example.com": true}
	d.mu.Unlock()
	if ok, _ := p.check(context.Background(), "later.example.com"); !ok {
		t.Fatal("a refusal was remembered: the host stays blocked after the policy allows it")
	}
	if d.count() != 2 {
		t.Fatalf("the policy was asked %d times, want 2", d.count())
	}
}

func TestConcurrentChecksOfOneHostAskThePolicyOnce(t *testing.T) {
	t.Parallel()
	d := &decider{allow: map[string]bool{"api.example.com": true}}
	p := startProxy(t, d)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if ok, _ := p.check(context.Background(), "api.example.com"); !ok {
				t.Error("refused")
			}
		})
	}
	wg.Wait()
	if d.count() != 1 {
		t.Fatalf("the policy was asked %d times, want 1", d.count())
	}
}
