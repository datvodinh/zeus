package artifacts

import (
	"strings"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const plainCoord = `{"rules":[
 {"match":["chat.message","start: "],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// deployToken is a connection's value the thread was never given: only the broker's gate knows it.
const deployToken = "tok-e2e-artifact-0123456789"

const leakWorker = `{"rules":[
 {"match":["start: leak"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/deploy artifacts/keys artifacts/ssh && printf '# Deploy\\n\\nThe token is ` + deployToken + `\\n' > artifacts/deploy/index.md && printf '# Keys\\nghp_abcdefghijklmnopqrstuvwxyz0123456789\\n' > artifacts/keys/index.md && printf '# SSH\\n' > artifacts/ssh/index.md && printf 'key\\n' > artifacts/ssh/id_rsa","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/deploy","kind":"doc","title":"Deploy"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/keys","kind":"doc","title":"Keys"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/ssh","kind":"doc","title":"SSH"}},
   {"text":"Tried."}]}
]}`

// T1.7: a secret never reaches an artifact. A connection's value the run was never given is refused by the broker,
// which knows every value of the workspace; a key's shape and a file named like secrets are refused on the computer
// before anything leaves it. Each refusal names the file and line, never the value, and the apps get nothing.
func TestASecretNeverReachesAnArtifact(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy", Description: "The deploy service",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_TOKEN", Value: deployToken}},
	}})
	b.StartCoordinator(plainCoord)
	pr := kit.NewProject(t, app, "Shop")
	m := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: leakWorker})
	th := kit.StartThread(t, app, pr.Id, "start: leak")
	kit.WaitIdle(t, app, pr.Id, th.Id)

	publishes := mcpCalls(m, "artifact_publish")
	if len(publishes) != 3 {
		t.Fatalf("publishes %v", publishes)
	}
	for i, says := range []string{
		"index.md line 3 holds the value of a connection",
		"index.md line 2 holds what looks like a key or a token",
		"id_rsa is named like a file of secrets",
	} {
		res, _ := publishes[i]["result"].(string)
		if publishes[i]["is_error"] != true || !strings.Contains(res, says) || strings.Contains(res, deployToken) || strings.Contains(res, "ghp_") {
			t.Errorf("publish %d answered %v, want a refusal saying %q", i, publishes[i], says)
		}
	}
	for _, ev := range app.Events("chat:" + pr.Id) {
		if ev.GetArtifactChanged() != nil {
			t.Fatalf("an artifact reached the apps: %v", ev)
		}
	}
}
