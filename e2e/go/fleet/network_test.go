package fleet

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Settings > Network as the apps save it: the whole Settings message with the block list changed. A `*.` pattern
// blocks every host under it, an entry that is not a host is refused with reason host and nothing is saved, and
// "only listed hosts" refuses a host the block list does not name.
func TestNetworkFromSettings(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "hello from %s", strings.Split(r.Host, ":")[0])
	}))
	defer site.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(site.URL, "http://"))
	get := func(host string) string {
		return fmt.Sprintf(`curl -s -m 20 -w ' %%{http_code}' http://%s:%s/`, host, port)
	}
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: ads"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch ads"}},{"text":"fetched"}]},
 {"match":["start: docs"],"steps":[{"tool":"Bash","input":{"command":%q,"description":"Fetch docs"}},{"text":"fetched"}]}
]}`, get("eu.ads.localhost"), get("docs.localhost"))

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Web")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, HostScripts: true})
	fetch := func(prompt string) string {
		t.Helper()
		th := kit.StartThread(t, app, pr.Id, prompt)
		kit.WaitFinished(t, app, th.Id, 1)
		return strings.TrimSpace(kit.ToolBy(app, th.Id, "Bash").Output)
	}
	save := func(n *pb.NetworkSettings) error {
		st := kit.Settings(app)
		st.Network = n
		_, err := app.Try(&pb.Request_SettingsSet{SettingsSet: st})
		return err
	}

	// 1. Add a Host: the pattern is saved as the policy reads it, and a run cannot reach a host under it.
	if err := save(&pb.NetworkSettings{Blocked: []string{" *.Ads.localhost "}}); err != nil {
		t.Fatalf("save the block list: %v", err)
	}
	if got := kit.Settings(app).GetNetwork().GetBlocked(); !slices.Equal(got, []string{"*.ads.localhost"}) {
		t.Fatalf("blocked = %q", got)
	}
	if out := fetch("start: ads"); !strings.Contains(out, "Blocked by the egress proxy: eu.ads.localhost") || !strings.HasSuffix(out, "403") {
		t.Fatalf("blocked fetch: %q", out)
	}
	if out := fetch("start: docs"); out != "hello from docs.localhost 200" {
		t.Fatalf("a host the list does not name: %q", out)
	}

	// 2. An entry that is not a host is refused, and the list stays as it was.
	err := save(&pb.NetworkSettings{Blocked: []string{"*.ads.localhost", "ftp://files.acme.com"}})
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "bad_request" || re.Reason != "host" || re.Message != "ftp://files.acme.com is not a host" {
		t.Fatalf("a URL in the block list: %v", err)
	}
	if got := kit.Settings(app).GetNetwork().GetBlocked(); !slices.Equal(got, []string{"*.ads.localhost"}) {
		t.Fatalf("after a refusal blocked = %q", got)
	}

	// 3. Only Listed Hosts: a host outside the listed ones is refused too.
	if err := save(&pb.NetworkSettings{Blocked: []string{"*.ads.localhost"}, OnlyListedHosts: true}); err != nil {
		t.Fatalf("save only listed hosts: %v", err)
	}
	if out := fetch("start: docs"); !strings.HasSuffix(out, "403") {
		t.Fatalf("unlisted fetch: %q", out)
	}
}
