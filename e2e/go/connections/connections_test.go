// Package connections tests connections: an outside system your agents may use, kept as a description and several
// values.
package connections

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordRule = `{"rules":[
 {"match":["chat.message","start: charge"],"steps":[
   {"mcp":"connections","args":{}},
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","secrets":["stripe"]}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const (
	apiKey  = "sk_test_e2e_connection_0123456789"
	webhook = "whsec_e2e_connection_0123456789"
	account = "acct_e2e_connection_0123456789"
	about   = "Stripe, the payment provider of the shop: refunds and test charges in its test mode."
)

// A connection holds a description and several values. A plain one's values reach a run as they are; one that is
// not needs the hosts its values go to (TestTheAgentSeesAStandIn). You give each value the variable it reaches a run as; the
// coordinator reads what the connection is for and which variables it has, never a value, and a thread that names
// it gets every value. Changing it keeps the values you do not send again and drops the keys you leave out.
func TestAConnectionHoldsSeveralValuesWithADescription(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	c := b.StartCoordinator(coordRule)

	set := func(cs *pb.CredentialSet) error {
		_, err := app.Try(&pb.Request_CredentialSet{CredentialSet: cs})
		return err
	}
	vals := func(kv ...string) []*pb.CredentialValue {
		var out []*pb.CredentialValue
		for i := 0; i+1 < len(kv); i += 2 {
			out = append(out, &pb.CredentialValue{Key: kv[i], Value: kv[i+1]})
		}
		return out
	}
	// What is refused, and why, in the words the sheet shows.
	for _, r := range []struct {
		cs   *pb.CredentialSet
		says string
	}{
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Values: vals("STRIPE_API_KEY", apiKey)}, "Say what the connection is for"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about}, "at least one value"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about, Values: vals("stripe-key", apiKey)}, "is not a variable name"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about, Values: vals("ANTHROPIC_API_KEY", apiKey)}, "ANTHROPIC_API_KEY is a model key"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about, Values: vals("STRIPE_API_KEY", apiKey, "STRIPE_API_KEY", webhook)}, "twice"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about, Values: vals("STRIPE_API_KEY", "")}, "STRIPE_API_KEY needs a value"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Description: about, Values: vals("STRIPE_API_KEY", apiKey)}, "Say where the connection is used"},
		{&pb.CredentialSet{Kind: "connection", Name: "stripe", Description: about, Hosts: []string{"https://api.stripe.com/v1"}, Values: vals("STRIPE_API_KEY", apiKey)}, "is not a host name"},
	} {
		if err := set(r.cs); err == nil || !strings.Contains(err.Error(), r.says) {
			t.Fatalf("want %q, got %v", r.says, err)
		}
	}
	if err := set(&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about, Values: vals("STRIPE_API_KEY", apiKey, "STRIPE_WEBHOOK_SECRET", webhook)}); err != nil {
		t.Fatal(err)
	}
	listed := func() *pb.CredentialInfo {
		for _, ci := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
			if ci.Kind == "connection" && ci.Name == "stripe" {
				return ci
			}
		}
		t.Fatal("stripe is not listed")
		return nil
	}
	keys := func(ci *pb.CredentialInfo) string {
		var ks []string
		for _, k := range ci.Keys {
			ks = append(ks, k.Key+":"+k.Hint)
		}
		return strings.Join(ks, " ")
	}
	if ci := listed(); ci.Description != about || keys(ci) != "STRIPE_API_KEY:6789 STRIPE_WEBHOOK_SECRET:6789" {
		t.Fatalf("listed %q with %q", ci.Description, keys(ci))
	}
	// The values are one secret in OpenBao, under the workspace's own path; the database holds none of them.
	ws := b.Strings(`SELECT id FROM public.workspaces WHERE schema_name = current_schema()`)
	if got := kit.BaoSecret(t, "workspaces/"+ws[0]+"/connectors/stripe"); got["STRIPE_API_KEY"] != apiKey || got["STRIPE_WEBHOOK_SECRET"] != webhook {
		t.Fatalf("OpenBao holds %d values for stripe", len(got))
	}

	// The coordinator reads what the connection is for and its variables, then a thread names it.
	m := b.Pair(app, stack.MachineOpts{
		Name: "worker", Role: "code",
		Scenario: `{"rules":[{"match":["start: charge"],"steps":[{"text":"Charging."},{"sleep_ms":60000},{"text":"never"}]}]}`,
	})
	th := kit.StartThread(t, app, pr.Id, "start: charge")
	kit.AllowConnection(t, app, th.Id, "stripe")
	app.Wait("thread:"+th.Id, 30*time.Second, "the agent's words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	var seen string
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		if call["tool"] == "connections" {
			seen, _ = call["result"].(string)
		}
	}
	for _, want := range []string{`"stripe"`, about, "STRIPE_API_KEY", "STRIPE_WEBHOOK_SECRET", "needs.secrets"} {
		if !strings.Contains(seen, want) {
			t.Fatalf("the connections tool said %s, want %q in it", seen, want)
		}
	}
	if strings.Contains(seen, apiKey) || strings.Contains(seen, webhook) {
		t.Fatal("the connections tool shows a value")
	}

	// The run gets every value, each as its own variable.
	runs := kit.RunsOf(t, app, th.Id)
	if len(runs) != 1 {
		t.Fatalf("runs %v", runs)
	}
	m.Proc.Stop()
	// The project's computer learns who is connected from the broker's mirror: it answers the raw daemon once it saw
	// the worker go and come back.
	app.Wait("fleet", 20*time.Second, "the worker is off", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "computer.offline" && ev.GetComputer().GetMachine().GetName() == "worker"
	})
	raw := m.Raw(b)
	stack.Eventually(t, 10*time.Second, "the project's computer sees the worker back", func() bool {
		_, err := raw.Try(&pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: runs[0].Id}})
		return err == nil
	})
	lease := func() map[string]string {
		return raw.Do(&pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: runs[0].Id}}).GetLease().GetEnv()
	}
	if env := lease(); len(env) != 2 || env["STRIPE_API_KEY"] != apiKey || env["STRIPE_WEBHOOK_SECRET"] != webhook {
		t.Fatalf("the lease holds %d variables, want both values", len(env))
	}

	// A change: the key kept without its value keeps it, a new key is added, the key left out goes.
	if err := set(&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about + " Live keys never.", Values: vals("STRIPE_API_KEY", "", "STRIPE_ACCOUNT", account)}); err != nil {
		t.Fatal(err)
	}
	if ci := listed(); keys(ci) != "STRIPE_ACCOUNT:6789 STRIPE_API_KEY:6789" || !strings.HasSuffix(ci.Description, "Live keys never.") {
		t.Fatalf("after the change: %q, %q", keys(ci), ci.Description)
	}
	if env := lease(); len(env) != 2 || env["STRIPE_API_KEY"] != apiKey || env["STRIPE_ACCOUNT"] != account {
		t.Fatalf("after the change the lease holds %d variables", len(env))
	}
	// A change of scope only sends no values and keeps them all.
	if err := set(&pb.CredentialSet{Kind: "connection", Name: "stripe", Plain: true, Description: about, Machines: []string{"worker"}}); err != nil {
		t.Fatal(err)
	}
	if ci := listed(); len(ci.Keys) != 2 || len(ci.Machines) != 1 {
		t.Fatalf("after a scope change: %d keys, computers %v", len(ci.Keys), ci.Machines)
	}

	// Removing it removes its values.
	app.Do(&pb.Request_CredentialRevoke{CredentialRevoke: &pb.CredentialRevoke{Kind: "connection", Name: "stripe", Delete: true}})
	if n := b.Strings(`SELECT count(*)::text FROM credential_values`); n[0] != "0" {
		t.Fatalf("values left after the connection was removed: %v", n)
	}
	for _, s := range []string{"thread:" + th.Id, "chat:" + pr.Id, "fleet", "inbox"} {
		for _, ev := range app.Events(s) {
			if strings.Contains(ev.String(), apiKey) || strings.Contains(ev.String(), webhook) || strings.Contains(ev.String(), account) {
				t.Fatalf("a value leaked into %s", s)
			}
		}
	}
}
