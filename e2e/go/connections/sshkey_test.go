package connections

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const deployRule = `{"rules":[
 {"match":["chat.message","start: deploy"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","secrets":["deploy"]}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// An SSH key in a connector reaches the run through an SSH agent of its own: ssh-add lists it, ssh and git sign
// with it, and no variable of the run holds it.
func TestSSHKeyThroughAnAgent(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	key := string(pem.EncodeToMemory(block))
	pub, _ := ssh.NewPublicKey(priv.Public())
	public := strings.Fields(string(ssh.MarshalAuthorizedKey(pub)))[1]
	// A line from the middle of the key: none of it may reach what the agent sees.
	lines := strings.Split(strings.TrimSpace(key), "\n")
	middle := lines[len(lines)/2]

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.StartCoordinator(deployRule)
	pr := kit.NewProject(t, app, "Shop")
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy", Plain: true, Description: "The deploy key of the shop's servers: ssh deploy@shop.example.",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_KEY", Value: key}, {Key: "DEPLOY_HOST", Value: "shop.example"}},
	}})
	cmd := func(c string) string {
		return fmt.Sprintf(`{"tool":"Bash","input":{"command":%q,"description":"look"}}`, c)
	}
	scenario := `{"rules":[{"match":["start: deploy"],"steps":[` + strings.Join([]string{
		cmd(kit.SourceWhenAllowed("DEPLOY_HOST") + `printenv DEPLOY_KEY || echo "no DEPLOY_KEY"; [ "$DEPLOY_HOST" = shop.example ] && echo host-matches`),
		cmd(`set -a; . "$CONNECTORS_FILE"; set +a; ssh-add -L`),
		cmd(`env | grep -c "PRIVATE KEY" || true`),
	}, ",") + `,{"text":"Looked."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})
	th := kit.StartThread(t, app, pr.Id, "start: deploy")
	kit.AllowConnection(t, app, th.Id, "deploy")
	kit.WaitIdle(t, app, pr.Id, th.Id)

	var shown strings.Builder
	for _, ev := range app.Events("thread:" + th.Id) {
		shown.WriteString(ev.String())
	}
	s := shown.String()
	for _, want := range []string{"no DEPLOY_KEY", "host-matches", public, "DEPLOY_KEY"} {
		if !strings.Contains(s, want) {
			t.Fatalf("the thread does not show %q: %.3000s", want, s)
		}
	}
	if strings.Contains(s, middle) {
		t.Fatal("the private key reached what the agent sees")
	}
}
