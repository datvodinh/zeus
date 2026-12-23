package workplace

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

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
