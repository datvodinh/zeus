package kit

import (
	"encoding/json"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// "start: <env> …" starts a code thread in that environment.
const CoordEnvs = `{"rules":[
 {"match":["chat.message","start: stg"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","env":"staging"}}}]},
 {"match":["chat.message","start: prod"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","env":"prod"}}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const WorkerEnvs = `{"rules":[
 {"match":["install"],"steps":[
   {"tool":"Bash","input":{"command":"npm install left-pad >/dev/null 2>&1; echo installed","description":"Install a package"}},
   {"text":"install step done"}]},
 {"match":["push"],"steps":[
   {"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Push"}},
   {"text":"push step done"}]},
 {"match":["deploy"],"steps":[
   {"tool":"Bash","input":{"command":"echo shipped > deploy.log; echo deployed","description":"Deploy"}},
   {"text":"deploy step done"}]},
 {"match":["force"],"steps":[
   {"tool":"Bash","input":{"command":"git push --force origin nowhere 2>/dev/null; echo forced","description":"Force push"}},
   {"text":"force step done"}]},
 {"match":["build"],"steps":[
   {"tool":"Bash","input":{"command":"echo built > out.txt && echo built","description":"Build"}},
   {"text":"build step done"}]}
]}`

// askedFor waits for the thread's Inbox card, or returns nil once the thread finished without asking.
func AskedFor(t *testing.T, app *stack.App, th *pb.Thread) *pb.Approval {
	t.Helper()
	var ap *pb.Approval
	stack.Eventually(t, 30*time.Second, "card or finish for "+th.Title, func() bool {
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th.Id {
				ap = a.Approval
				return true
			}
		}
		for _, ev := range app.Events("thread:" + th.Id) {
			if ev.GetThreadFinished() != nil {
				return true
			}
		}
		return false
	})
	return ap
}

func Settings(app *stack.App) *pb.Settings {
	return app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
}

func SaveSettings(app *stack.App, f func(*pb.Settings)) {
	st := Settings(app)
	f(st)
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
}

func Resolve(app *stack.App, id, decision, scope string, rule *pb.RuleInfo) error {
	_, err := app.Try(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: id, Decision: decision, Scope: scope, Rule: rule}})
	return err
}

// stepUp confirms with the passkey on this browser's session (good for two minutes).
func StepUp(t *testing.T, br *stack.Browser) {
	t.Helper()
	st, body := br.Post("/v1/auth/stepup/begin", nil)
	if st != 200 {
		t.Fatalf("step-up begin %d %s", st, body)
	}
	cred, err := br.Passkey.Get(body)
	if err != nil {
		t.Fatal(err)
	}
	if st, body := br.Post("/v1/auth/stepup/finish", json.RawMessage(cred)); st != 200 {
		t.Fatalf("step-up finish %d %s", st, body)
	}
}
