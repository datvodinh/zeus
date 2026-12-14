package connections

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const callRule = `{"rules":[
 {"match":["chat.message","start: call"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","secrets":["stripe"]}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// heard is what an outside host was sent.
type heard struct {
	mu   sync.Mutex
	reqs []string
}

func (h *heard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	h.reqs = append(h.reqs, r.Method+" "+r.URL.RequestURI()+" auth="+r.Header.Get("Authorization"))
	h.mu.Unlock()
	_, _ = io.WriteString(w, "charged\n")
}

func (h *heard) all() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return strings.Join(h.reqs, "\n")
}

// No stand-ins (connectors P7, D20): the host a connection names gets the value itself, and is on the thread's
// allowlist once you allow the connection. The run trusts no CA of its own, and the transcript shows no value.
func TestNoStandIns(t *testing.T) {
	host := &heard{}
	srv := httptest.NewServer(host)
	t.Cleanup(srv.Close)
	// A name, so the call goes through the run's proxy and its allowlist: raw loopback addresses skip the proxy.
	url := strings.Replace(srv.URL, "127.0.0.1", "stripe.localhost", 1)

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.StartCoordinator(callRule)
	pr := kit.NewProject(t, app, "Shop")
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "stripe", Description: about, Hosts: []string{"Stripe.localhost"},
		Values: []*pb.CredentialValue{{Key: "STRIPE_API_KEY", Value: apiKey}},
	}})
	for _, ci := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
		if ci.Name == "stripe" && strings.Join(ci.Hosts, ",") != "stripe.localhost" {
			t.Fatalf("stripe is listed with hosts %v", ci.Hosts)
		}
	}
	cmd := func(c string) string {
		return fmt.Sprintf(`{"tool":"Bash","input":{"command":%q,"description":"call"}}`, c)
	}
	scenario := `{"rules":[{"match":["start: call"],"steps":[` + strings.Join([]string{
		cmd(kit.SourceWhenAllowed("STRIPE_API_KEY") + `curl -sS -H "Authorization: Bearer $STRIPE_API_KEY" ` + url + `/v1/charges`),
		cmd(`echo "trust:${SSL_CERT_FILE}${NODE_EXTRA_CA_CERTS}${CURL_CA_BUNDLE}${REQUESTS_CA_BUNDLE}${GIT_SSL_CAINFO}:end"`),
	}, ",") + `,{"text":"Called."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})
	th := kit.StartThread(t, app, pr.Id, "start: call")
	kit.AllowConnection(t, app, th.Id, "stripe")
	kit.WaitIdle(t, app, pr.Id, th.Id)

	if got := host.all(); !strings.Contains(got, "GET /v1/charges auth=Bearer "+apiKey) {
		t.Fatalf("the host heard %q, want the value itself", got)
	}
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "network" && a.Thread == th.Id {
			t.Fatalf("the run was asked about %s, a host of a connection it was allowed", a.Detail)
		}
	}
	var shown strings.Builder
	for _, ev := range app.Events("thread:" + th.Id) {
		shown.WriteString(ev.String())
	}
	s := shown.String()
	if strings.Contains(s, apiKey) {
		t.Fatal("the value reached what the thread shows")
	}
	if !strings.Contains(s, "charged") || !strings.Contains(s, "trust::end") {
		t.Fatalf("the thread does not show the call, or the run trusts a CA of its own: %.3000s", s)
	}
}
