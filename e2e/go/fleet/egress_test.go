package fleet

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Every connection a run makes goes through its egress proxy, and agents reach any host without a card: the first
// contact is a quiet Details line. Settings > Network blocks hosts (and cloud metadata is always blocked) with a 403
// from the proxy; "only listed hosts" brings back the allowlist, where a schedule's grant still adds its hosts.
func TestEgressThroughTheProxy(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "hello from %s", strings.Split(r.Host, ":")[0])
	}))
	defer site.Close()
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, "secure hello") }))
	defer tls.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(site.URL, "http://"))
	_, tport, _ := net.SplitHostPort(strings.TrimPrefix(tls.URL, "https://"))
	get := func(host string) string {
		return fmt.Sprintf(`curl -s -m 20 -w ' %%{http_code}' http://%s.localhost:%s/`, host, port)
	}
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: docs"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch docs"}},{"text":"fetched"}]},
 {"match":["start: other"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch other"}},{"text":"fetched"}]},
 {"match":["start: metadata"],"steps":[{"tool":"Bash","input":{"command":"curl -s -m 20 -w ' %%{http_code}' http://169.254.169.254/latest/meta-data/","description":"Read metadata"}},{"text":"fetched"}]},
 {"match":["start: secure"],"steps":[{"tool":"Bash","input":{"command":"curl -sk -m 20 https://secure.localhost:%s/","description":"Fetch over TLS"}},{"text":"fetched"}]}
]}`, get("docs"), get("other"), tport)

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Web")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, HostScripts: true})
	noCards := func(what string) {
		t.Helper()
		if aps := app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals(); len(aps) > 0 {
			t.Fatalf("%s raised a card: %+v", what, aps[0])
		}
	}

	// 1. A new host just works; the first contact is a quiet line in Details.
	th := kit.StartThread(t, app, pr.Id, "start: docs")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); !strings.Contains(tc.Output, "hello from docs.localhost 200") {
		t.Fatalf("fetch: %q", tc.Output)
	}
	var reached *pb.StreamEvent
	for _, ev := range app.Events("thread:" + th.Id) {
		if q := ev.GetQuietLine(); q != nil && q.Text == "Reached docs.localhost" {
			reached = ev
		}
	}
	if reached == nil || reached.Visibility != "details" {
		t.Fatalf("first-contact line %+v", reached)
	}
	noCards("a new host")

	// 2. TLS goes through CONNECT, also without a card.
	th = kit.StartThread(t, app, pr.Id, "start: secure")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Output != "secure hello" {
		t.Fatalf("TLS fetch: %q", tc.Output)
	}

	// 3. Cloud metadata and the block list are refused by the proxy, with no card.
	th = kit.StartThread(t, app, pr.Id, "start: metadata")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); !strings.Contains(tc.Output, "169.254.169.254") || !strings.HasSuffix(strings.TrimSpace(tc.Output), "403") {
		t.Fatalf("metadata fetch: %q", tc.Output)
	}
	kit.SaveSettings(app, func(s *pb.Settings) { s.Network = &pb.NetworkSettings{Blocked: []string{"Other.localhost"}} })
	th = kit.StartThread(t, app, pr.Id, "start: other")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); !strings.Contains(tc.Output, "Blocked by the egress proxy: other.localhost") || !strings.HasSuffix(strings.TrimSpace(tc.Output), "403") {
		t.Fatalf("blocked fetch: %q", tc.Output)
	}
	noCards("a blocked host")

	// 4. Only listed hosts on dev: a scheduled script reaches its grant's host, and the rest is refused at once.
	kit.SaveSettings(app, func(s *pb.Settings) { s.Network = &pb.NetworkSettings{ListedOnly: map[string]bool{"dev": true}} })
	sc := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Ping", Every: "6h", Kind: "script", Notify: "never",
		Run: get("status") + "; echo; " + get("granted"), Egress: []string{"granted.localhost"},
	})
	start := time.Now()
	_, _ = kit.ActSchedule(app, sc.Id, "run_now")
	runs := kit.WaitRuns(t, app, sc.Id, "ping ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if d := time.Since(start); d > 30*time.Second {
		t.Fatalf("an unattended run waited %s", d)
	}
	if !strings.Contains(runs[0].Log, "status.localhost") || !strings.Contains(runs[0].Log, " 403") || !strings.Contains(runs[0].Log, "hello from granted.localhost 200") {
		t.Fatalf("scheduled fetch log %q", runs[0].Log)
	}
	th = kit.StartThread(t, app, pr.Id, "start: docs")
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); !strings.HasSuffix(strings.TrimSpace(tc.Output), "403") {
		t.Fatalf("unlisted fetch: %q", tc.Output)
	}
	noCards("only listed hosts")
}

// Where bubblewrap works, an agent runs in its own network namespace: a tool that ignores the proxy settings cannot
// connect anywhere, and the proxy (with its block list) is the only way out. Elsewhere the proxy settings are
// all there is, and the computer says so.
func TestAgentNetworkOnlyThroughTheProxy(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "hello from %s", strings.Split(r.Host, ":")[0])
	}))
	defer site.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(site.URL, "http://"))
	cmd := fmt.Sprintf(`(curl -s -m 5 --noproxy '*' http://127.0.0.1:%[1]s/ >/dev/null && echo direct-open || echo direct-blocked); `+
		`(env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u ALL_PROXY curl -s -m 5 http://plain.localhost:%[1]s/ >/dev/null && echo unset-open || echo unset-blocked); `+
		`curl -s -m 20 -w ' %%{http_code}' http://docs.localhost:%[1]s/`, port)
	worker := fmt.Sprintf(`{"rules":[{"match":["start: fetch"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch"}},{"text":"fetched"}]}]}`, cmd)

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Web")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker})
	var jailed bool
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "box" {
			jailed = m.Sandbox
		}
	}

	th := kit.StartThread(t, app, pr.Id, "start: fetch")
	kit.WaitFinished(t, app, th.Id, 1)
	out := kit.ToolBy(app, th.Id, "Bash").Output
	if !strings.Contains(out, "hello from docs.localhost 200") {
		t.Fatalf("proxied fetch: %q", out)
	}
	want := []string{"direct-blocked", "unset-blocked"}
	if !jailed {
		want = []string{"direct-open"}
		t.Log("bubblewrap cannot make a network namespace on this computer; the jailed half runs in CI")
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Fatalf("no %q in %q", w, out)
		}
	}
}
