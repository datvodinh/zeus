package connections

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const fileRule = `{"rules":[
 {"match":["chat.message","start: "],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","secrets":["deploy"]}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const fileToken = "tok-e2e-run-file-0123456789"

// fileRun stores the deploy connection, runs a thread whose agent runs commands, and returns what the thread shows.
func fileRun(t *testing.T, commands ...string) (b *stack.Broker, app *stack.App, th *pb.Thread, shown string) {
	t.Helper()
	b = stack.StartBroker(t, stack.Options{})
	_, app = b.Owner()
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy", Plain: true, Description: "The deploy service of the shop",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_TOKEN", Value: fileToken}},
	}})
	b.StartCoordinator(fileRule)
	pr := kit.NewProject(t, app, "Shop")
	var steps []string
	for _, c := range commands {
		steps = append(steps, fmt.Sprintf(`{"tool":"Bash","input":{"command":%q,"description":"look"}}`, c))
	}
	scenario := `{"rules":[{"match":["start: "],"steps":[` + strings.Join(steps, ",") + `,{"text":"Done."}]}]}`
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: scenario})
	th = kit.StartThread(t, app, pr.Id, "start: deploy")
	kit.AllowConnection(t, app, th.Id, "deploy")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	var sb strings.Builder
	for _, ev := range app.Events("thread:" + th.Id) {
		sb.WriteString(ev.String())
	}
	return b, app, th, sb.String()
}

// A run's connector values are in a file it sources, not in its environment: the agent's process holds none, a
// command that sources the file gets them, the file is the run's user's to read and nobody's to write, and it is
// gone once the thread resolves.
func TestTheRunSourcesItsFile(t *testing.T) {
	_, app, th, shown := fileRun(t,
		`printenv DEPLOY_TOKEN || echo not-in-env-$((1+1))`,
		`stat -c %a "$CONNECTORS_FILE" 2>/dev/null || stat -f %Lp "$CONNECTORS_FILE"; echo "<<$CONNECTORS_FILE>>"`,
		kit.SourceWhenAllowed("DEPLOY_TOKEN")+`[ "$DEPLOY_TOKEN" = "`+fileToken+`" ] && echo token-$((1+1))-matches`,
	)
	for _, want := range []string{"not-in-env-2", "400", "token-2-matches"} {
		if !strings.Contains(shown, want) {
			t.Fatalf("the run does not show %q: %.3000s", want, shown)
		}
	}
	_, after, ok := strings.Cut(shown, "<</")
	if !ok {
		t.Fatal("the run does not name its file")
	}
	path, _, _ := strings.Cut(after, ">>")
	path = "/" + path
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the run's file is not there while the thread is open: %v", err)
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resolve"}})
	stack.Eventually(t, 10*time.Second, "the file is deleted when the thread resolves", func() bool {
		_, err := os.Stat(path)
		return os.IsNotExist(err)
	})
}

// A value a command prints, or the file printed whole, reaches the thread as the name of its variable: the model
// and the transcript never see it.
func TestAPrintedValueIsRedacted(t *testing.T) {
	b, _, _, shown := fileRun(t,
		kit.SourceWhenAllowed("DEPLOY_TOKEN")+`echo "the token is $DEPLOY_TOKEN"; echo "on stderr $DEPLOY_TOKEN" >&2`,
		`cat "$CONNECTORS_FILE"`,
	)
	if strings.Contains(shown, fileToken) {
		t.Fatalf("a value reached the thread: %.3000s", shown)
	}
	for _, want := range []string{"the token is [redacted DEPLOY_TOKEN]", "on stderr [redacted DEPLOY_TOKEN]", "DEPLOY_TOKEN='[redacted DEPLOY_TOKEN]'"} {
		if !strings.Contains(shown, want) {
			t.Fatalf("the run does not show %q: %.3000s", want, shown)
		}
	}
	if strings.Contains(b.Proc.Output(), fileToken) {
		t.Fatal("a value reached the broker's log")
	}
}
