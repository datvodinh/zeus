package e2e

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Every connection a run makes goes through its egress proxy. Hosts off the allowlist wait in the Inbox while the
// connection is held; "allow this host" becomes a visible rule; denied hosts get a 403 from the proxy; scheduled runs
// are refused at once but still leave the card; a schedule's grant allows its hosts without asking.
func TestEgressThroughTheProxy(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "hello from %s", strings.Split(r.Host, ":")[0])
	}))
	defer site.Close()
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = fmt.Fprint(w, "secure hello") }))
	defer tls.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(site.URL, "http://"))
	_, tport, _ := net.SplitHostPort(strings.TrimPrefix(tls.URL, "https://"))
	get := func(host string) string {
		return fmt.Sprintf(`curl -s -m 150 -w ' %%{http_code}' http://%s.localhost:%s/`, host, port)
	}
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: docs"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch docs"}},{"text":"fetched"}]},
 {"match":["start: other"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch other"}},{"text":"fetched"}]},
 {"match":["start: secure"],"steps":[{"tool":"Bash","input":{"command":"curl -sk -m 150 https://secure.localhost:%s/","description":"Fetch over TLS"}},{"text":"fetched"}]}
]}`, get("docs"), get("other"), tport)

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Web")
	b.StartCoordinator(coordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, HostScripts: true})

	// 1. A new host waits in the Inbox while curl waits; "allow this host for dev" lets it through and saves a rule.
	th := startThread(t, app, pr.Id, "start: docs")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Action != "network" || ap.Detail != "docs.localhost" || ap.Env != "dev" {
		t.Fatalf("network card %+v", ap)
	}
	if err := resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	if tc := toolBy(app, th.Id, "Bash"); !strings.Contains(tc.Output, "hello from docs.localhost 200") {
		t.Fatalf("allowed fetch: %q", tc.Output)
	}
	var rule *pb.RuleInfo
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.Action == "network" {
			rule = r
		}
	}
	if rule == nil || rule.Pattern != "docs.localhost" || rule.Env != "dev" {
		t.Fatalf("network rule %+v", rule)
	}
	// The rule holds for the next run without asking.
	th = startThread(t, app, pr.Id, "start: docs")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("asked again: %+v", ap)
	}

	// 2. Denied: the proxy answers 403 and the run goes on.
	th = startThread(t, app, pr.Id, "start: other")
	ap = askedFor(t, app, th)
	if ap == nil || ap.Detail != "other.localhost" {
		t.Fatalf("other card %+v", ap)
	}
	_ = resolve(app, ap.Id, "deny", "once", nil)
	waitFinished(t, app, th.Id, 1)
	if tc := toolBy(app, th.Id, "Bash"); !strings.Contains(tc.Output, "Blocked by the egress proxy: other.localhost") || !strings.HasSuffix(strings.TrimSpace(tc.Output), "403") {
		t.Fatalf("denied fetch: %q", tc.Output)
	}

	// 3. TLS goes through CONNECT; allow once covers this run only.
	th = startThread(t, app, pr.Id, "start: secure")
	ap = askedFor(t, app, th)
	if ap == nil || ap.Detail != "secure.localhost" {
		t.Fatalf("secure card %+v", ap)
	}
	_ = resolve(app, ap.Id, "allow", "once", nil)
	waitFinished(t, app, th.Id, 1)
	if tc := toolBy(app, th.Id, "Bash"); tc.Output != "secure hello" {
		t.Fatalf("TLS fetch: %q", tc.Output)
	}

	// 4. A scheduled script is refused at once, and the card waits for next time; its grant's hosts just work.
	sc := setSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Ping", Every: "6h", Kind: "script", Notify: "never",
		Run: get("status") + "; echo; " + get("granted"), Egress: []string{"granted.localhost"}})
	start := time.Now()
	_, _ = actSchedule(app, sc.Id, "run_now")
	runs := waitRuns(t, app, sc.Id, "ping ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if d := time.Since(start); d > 30*time.Second {
		t.Fatalf("an unattended run waited %s", d)
	}
	if !strings.Contains(runs[0].Log, "status.localhost") || !strings.Contains(runs[0].Log, " 403") || !strings.Contains(runs[0].Log, "hello from granted.localhost 200") {
		t.Fatalf("scheduled fetch log %q", runs[0].Log)
	}
	var card *pb.Approval
	for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
		if a.Action == "network" && a.Detail == "status.localhost" {
			card = a
		}
	}
	if card == nil {
		t.Fatal("no card left for the scheduled run's host")
	}
	_ = resolve(app, card.Id, "allow", "always", nil)
	_, _ = actSchedule(app, sc.Id, "run_now")
	runs = waitRuns(t, app, sc.Id, "ping ran again", func(r []*pb.ScheduleRun) bool { return len(r) == 2 && r[0].State == "succeeded" })
	if !strings.Contains(runs[0].Log, "hello from status.localhost 200") {
		t.Fatalf("after allowing: %q", runs[0].Log)
	}
}

// Where bubblewrap works, an agent runs in its own network namespace: a tool that ignores the proxy settings cannot
// connect anywhere, and the proxy (with its Inbox questions) is the only way out. Elsewhere the proxy settings are
// all there is, and the computer says so.
func TestAgentNetworkOnlyThroughTheProxy(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "hello from %s", strings.Split(r.Host, ":")[0])
	}))
	defer site.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(site.URL, "http://"))
	cmd := fmt.Sprintf(`(curl -s -m 5 --noproxy '*' http://127.0.0.1:%[1]s/ >/dev/null && echo direct-open || echo direct-blocked); `+
		`(env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u ALL_PROXY curl -s -m 5 http://plain.localhost:%[1]s/ >/dev/null && echo unset-open || echo unset-blocked); `+
		`curl -s -m 150 -w ' %%{http_code}' http://docs.localhost:%[1]s/`, port)
	worker := fmt.Sprintf(`{"rules":[{"match":["start: fetch"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch"}},{"text":"fetched"}]}]}`, cmd)

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Web")
	b.StartCoordinator(coordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker})
	var jailed bool
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "box" {
			jailed = m.Sandbox
		}
	}

	th := startThread(t, app, pr.Id, "start: fetch")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Action != "network" || ap.Detail != "docs.localhost" {
		t.Fatalf("network card %+v", ap)
	}
	if err := resolve(app, ap.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	out := toolBy(app, th.Id, "Bash").Output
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
