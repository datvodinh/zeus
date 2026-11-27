package e2e

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// "start: <env> …" starts a code thread in that environment.
const coordEnvs = `{"rules":[
 {"match":["chat.message","start: stg"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","env":"staging"}}}]},
 {"match":["chat.message","start: prod"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","env":"prod"}}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerEnvs = `{"rules":[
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
func askedFor(t *testing.T, app *stack.App, th *pb.Thread) *pb.Approval {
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

func settings(app *stack.App) *pb.Settings {
	return app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
}

func saveSettings(app *stack.App, f func(*pb.Settings)) {
	st := settings(app)
	f(st)
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
}

func resolve(app *stack.App, id, decision, scope string, rule *pb.RuleInfo) error {
	_, err := app.Try(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: id, Decision: decision, Scope: scope, Rule: rule}})
	return err
}

// Agents work on their own: an install, a build and a branch push run without a card in every environment's default
// mode; pushing to the default branch is the one confirmation; an always-blocked step is refused with no card.
// Settings can raise an environment to "ask for installs and deploys" or "ask every step".
func TestAgentsWorkOnTheirOwn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Shop")
	b.StartCoordinator(coordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Env: "dev", Scenario: workerEnvs})
	b.Pair(app, stack.MachineOpts{Name: "stg-box", Role: "code", Env: "staging", Scenario: workerEnvs})

	if got := settings(app).EnvDefaults; got["dev"] != "auto" || got["staging"] != "auto" || got["prod"] != "auto" {
		t.Fatalf("defaults %v", got)
	}
	runs := func(title string) {
		t.Helper()
		th := startThread(t, app, pr.Id, title)
		if ap := askedFor(t, app, th); ap != nil {
			t.Fatalf("%s asked: %+v", title, ap)
		}
		waitFinished(t, app, th.Id, 1)
		if tc := toolBy(app, th.Id, "Bash"); tc.Status != "completed" {
			t.Fatalf("%s: %+v", title, tc)
		}
	}

	// 1. Installs and builds run on dev and staging without asking.
	runs("start: dev install")
	runs("start: stg install")
	runs("start: stg build")

	// 2. Pushing to main is the one confirmation; "always" is not saved for it.
	th := startThread(t, app, pr.Id, "start: dev push")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Action != "push" || !strings.Contains(ap.Detail, "git push origin main") {
		t.Fatalf("push card %+v", ap)
	}
	if err := resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	if rules := app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules(); len(rules) != 0 {
		t.Fatalf("saved a rule for the short list: %+v", rules)
	}
	th = startThread(t, app, pr.Id, "start: dev push again")
	if ap := askedFor(t, app, th); ap == nil {
		t.Fatal("the second push to main did not confirm")
	} else {
		_ = resolve(app, ap.Id, "deny", "once", nil)
	}
	waitFinished(t, app, th.Id, 1)

	// 3. Always blocked: refused at once, with a reason and no card.
	th = startThread(t, app, pr.Id, "start: dev force")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("a blocked step raised a card: %+v", ap)
	}
	waitFinished(t, app, th.Id, 1)
	if tc := toolBy(app, th.Id, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "never allowed") {
		t.Fatalf("force push %+v", tc)
	}

	// 4. Staging asks for installs and deploys; dev asks every step.
	saveSettings(app, func(s *pb.Settings) {
		s.EnvDefaults = map[string]string{"dev": "ask_every", "staging": "ask_installs"}
	})
	if got := settings(app).EnvDefaults; got["dev"] != "ask_every" || got["staging"] != "ask_installs" || got["prod"] != "auto" {
		t.Fatalf("saved defaults %v", got)
	}
	for _, title := range []string{"start: stg install", "start: dev build"} {
		th := startThread(t, app, pr.Id, title)
		ap := askedFor(t, app, th)
		if ap == nil || ap.Machine == "" {
			t.Fatalf("%s did not ask: %+v", title, ap)
		}
		_ = resolve(app, ap.Id, "deny", "once", nil)
		waitFinished(t, app, th.Id, 1)
	}
	runs("start: stg build")

	// 5. The retired "ask for risky steps" reads as working on their own.
	saveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"dev": "ask_risky"} })
	if got := settings(app).EnvDefaults["dev"]; got != "auto" {
		t.Fatalf("ask_risky reads as %q", got)
	}
	runs("start: dev build again")
}

// stepUp confirms with the passkey on this browser's session (good for two minutes).
func stepUp(t *testing.T, br *stack.Browser) {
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

// Production runs builds on its own but confirms deploys, and approving one takes the passkey (unless Settings says
// hold only); production is never always-allowed.
func TestProductionNeedsThePasskey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := newProject(t, app, "Shop")
	b.StartCoordinator(coordEnvs)
	// Pairing a production computer is itself a production approval: confirm on another signed-in browser.
	// Confirming is per session, so the first browser stays unconfirmed.
	brP := b.NewBrowser()
	brP.Passkey = br.Passkey
	if st := brP.SignIn(); st != 200 {
		t.Fatalf("sign-in %d", st)
	}
	appP := brP.Open()
	appP.Subscribe("fleet", "inbox")
	stepUp(t, brP)
	b.Pair(appP, stack.MachineOpts{Name: "prod-box", Role: "code", Env: "prod", Scenario: workerEnvs})

	// 1. A build runs without asking; a deploy asks, as a high-risk production card.
	th := startThread(t, app, pr.Id, "start: prod build")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("prod build asked: %+v", ap)
	}
	waitFinished(t, app, th.Id, 1)
	th = startThread(t, app, pr.Id, "start: prod deploy")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Env != "prod" || ap.Risk != "high" {
		t.Fatalf("prod card %+v", ap)
	}
	// 2. Allow without the passkey is refused; deny never needs it.
	if err := resolve(app, ap.Id, "allow", "once", nil); err == nil || !strings.Contains(err.Error(), "passkey") {
		t.Fatalf("prod allow without step-up: %v", err)
	}
	// 3. Confirm with the passkey, then allow "always": it runs, and no production rule is saved.
	stepUp(t, br)
	if err := resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	if tc := toolBy(app, th.Id, "Bash"); tc.Status != "completed" {
		t.Fatalf("prod deploy %+v", tc)
	}
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.Env == "prod" {
			t.Fatalf("saved a production rule %+v", r)
		}
	}
	th = startThread(t, app, pr.Id, "start: prod deploy two")
	ap = askedFor(t, app, th)
	if ap == nil {
		t.Fatal("prod deploy ran without asking after always")
	}

	// 4. A new sign-in has not confirmed: allow is refused again on that session.
	br2 := b.NewBrowser()
	br2.Passkey = br.Passkey
	if st := br2.SignIn(); st != 200 {
		t.Fatalf("second sign-in %d", st)
	}
	app2 := br2.Open()
	if err := resolve(app2, ap.Id, "allow", "once", nil); err == nil {
		t.Fatal("a fresh session approved production without the passkey")
	}

	// 5. Settings › Approve production with: Hold to Approve only.
	saveSettings(app2, func(s *pb.Settings) { s.ApproveProdWith = "hold" })
	if err := resolve(app2, ap.Id, "allow", "once", nil); err != nil {
		t.Fatalf("hold only: %v", err)
	}
	waitFinished(t, app, th.Id, 1)
}

// "Always allow" rules (for an environment set to "ask every step"): the sheet's pattern and expiry are kept, they are
// listed, they stop at expiry, and deleting one asks again.
func TestAlwaysAllowRules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Shop")
	b.StartCoordinator(coordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Scenario: workerEnvs})
	saveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"dev": "ask_every"} })

	// 1. Always allow for five seconds.
	th := startThread(t, app, pr.Id, "start: build one")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Action != "shell" {
		t.Fatalf("build card %+v", ap)
	}
	until := time.Now().Add(5 * time.Second).UnixMilli()
	if err := resolve(app, ap.Id, "allow", "always", &pb.RuleInfo{Pattern: "echo built*", ExpiresMs: until}); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	rules := app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules()
	if len(rules) != 1 || rules[0].Pattern != "echo built*" || rules[0].Action != "shell" || rules[0].ExpiresMs != until || rules[0].Project != pr.Id || rules[0].CreatedBy == "" {
		t.Fatalf("rules %+v", rules)
	}

	// 2. Inside the window it runs without asking.
	th = startThread(t, app, pr.Id, "start: build two")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("asked inside the window: %+v", ap)
	}

	// 3. After expiry it asks again.
	time.Sleep(time.Until(time.UnixMilli(until)) + time.Second)
	th = startThread(t, app, pr.Id, "start: build three")
	ap = askedFor(t, app, th)
	if ap == nil {
		t.Fatal("expired rule still allowed")
	}

	// 4. A rule without expiry, then deleted: it asks again.
	if err := resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	var id string
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.ExpiresMs == 0 {
			id = r.Id
		}
	}
	if id == "" {
		t.Fatal("no lasting rule saved")
	}
	th = startThread(t, app, pr.Id, "start: build four")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("asked with a lasting rule: %+v", ap)
	}
	app.Do(&pb.Request_RuleDelete{RuleDelete: &pb.RuleDelete{Id: id}})
	th = startThread(t, app, pr.Id, "start: build five")
	if ap := askedFor(t, app, th); ap == nil {
		t.Fatal("deleted rule still allowed")
	}
}
