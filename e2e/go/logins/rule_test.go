package logins

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordRule = `{"rules":[
 {"match":["chat.message","start: deploy"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}",
     "needs":{"kind":"code","secrets":["deploy/token"]}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// The rule: the control side stores no model key and no model sign-in, and hands none on. It refuses to store
// either kind, and what a run is given for its thread holds the secrets the thread named and never a variable that
// would sign an agent in, even when a stored secret's name spells one.
func TestTheControlSideHoldsNoModelCredential(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Rule")
	b.StartCoordinator(coordRule)

	const refused = "A model key or sign-in is set on the worker, not stored here"
	for _, c := range []*pb.CredentialSet{
		{Kind: "api_key", Provider: "anthropic", Value: "sk-ant-e2e-rule-secret-0123456789"},
		{Kind: "api_key", Provider: "openai", Value: "sk-proj-e2e-rule-secret-0123456789"},
		{Kind: "api_key", Name: "google/api-key", Value: "AIzaSyE2ERuleSecret0123456789abcdefghij"},
		{Kind: "claude_token", Value: "sk-ant-oat01-e2e-rule-secret-0123456789"},
	} {
		if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: c}); err == nil || !strings.Contains(err.Error(), "bad_request") || !strings.Contains(err.Error(), refused) {
			t.Fatalf("storing a %s: %v", c.Kind, err)
		}
	}
	if n := b.Strings(`SELECT count(*)::text FROM credentials`); n[0] != "0" {
		t.Fatalf("credentials stored after the refusals: %v", n)
	}
	if got := app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials(); len(got) != 0 {
		t.Fatalf("credentials listed: %v", got)
	}

	// A connection is stored; one that holds a model key variable is refused like the kinds above.
	const token, router, anthropic = "tok-e2e-deploy-0123456789", "sk-or-v1-e2e-rule-0123456789", "sk-ant-e2e-rule-named-0123456789"
	connection := func(name, key, value string) *pb.CredentialSet {
		return &pb.CredentialSet{Kind: "connection", Name: name, Plain: true, Description: "The deploy service", Values: []*pb.CredentialValue{{Key: key, Value: value}}}
	}
	app.Do(&pb.Request_CredentialSet{CredentialSet: connection("deploy/token", "DEPLOY_TOKEN", token)})
	for key, value := range map[string]string{"OPENROUTER_API_KEY": router, "ANTHROPIC_API_KEY": anthropic} {
		if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: connection("model", key, value)}); err == nil || !strings.Contains(err.Error(), "is a model key") {
			t.Fatalf("storing %s: %v", key, err)
		}
	}

	m := b.Pair(app, stack.MachineOpts{
		Name: "worker", Role: "code",
		Scenario: `{"rules":[{"match":["start: deploy"],"steps":[{"text":"Deploying."},{"sleep_ms":60000},{"text":"never"}]}]}`,
	})
	th := kit.StartThread(t, app, pr.Id, "start: deploy")
	kit.AllowConnection(t, app, th.Id, "deploy/token")
	app.Wait("thread:"+th.Id, 30*time.Second, "the agent's words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })

	// The agent started on what its computer has, which here is nothing: no key and no token came from the lease.
	starts := kit.Calls(m.Calls(), "start")
	if len(starts) != 1 || starts[0]["has_api_key"] != false || starts[0]["has_oauth"] != false {
		t.Fatalf("the agent's start: %v", starts)
	}
	runs := kit.RunsOf(t, app, th.Id)
	if len(runs) != 1 {
		t.Fatalf("runs %v", runs)
	}
	// What the control side gives that run when its computer asks: the deploy token and nothing else.
	m.Proc.Stop()
	// The project's computer learns who is connected from the broker's mirror: it answers the raw daemon once it saw
	// the worker go and come back.
	app.Wait("fleet", 20*time.Second, "the worker is off", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "computer.offline" && ev.GetComputer().GetMachine().GetName() == "worker"
	})
	raw := m.Raw(b)
	var lease *pb.Lease
	stack.Eventually(t, 10*time.Second, "the project's computer sees the worker back", func() bool {
		res, err := raw.Try(&pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: runs[0].Id}})
		lease = res.GetLease()
		return err == nil
	})
	if len(lease.Env) != 1 || lease.Env["DEPLOY_TOKEN"] != token {
		names := make([]string, 0, len(lease.Env))
		for k := range lease.Env {
			names = append(names, k)
		}
		t.Fatalf("the lease holds %v, want DEPLOY_TOKEN only", names)
	}
	for _, s := range []string{"thread:" + th.Id, "chat:" + pr.Id, "fleet", "inbox"} {
		for _, ev := range app.Events(s) {
			for _, secret := range []string{token, router, anthropic} {
				if strings.Contains(ev.String(), secret) {
					t.Fatalf("a secret leaked into %s", s)
				}
			}
		}
	}
}
