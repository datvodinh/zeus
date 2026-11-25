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

// Settings › Defaults by environment: dev asks for risky steps, staging also for installs and deploys,
// production for every step; each can be raised to "ask every step".
func TestEnvironmentDefaults(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Shop")
	b.StartCoordinator(coordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Env: "dev", Scenario: workerEnvs})
	b.Pair(app, stack.MachineOpts{Name: "stg-box", Role: "code", Env: "staging", Scenario: workerEnvs})

	st := settings(app)
	if st.EnvDefaults["dev"] != "ask_risky" && st.EnvDefaults["dev"] != "" {
		t.Fatalf("dev default %q", st.EnvDefaults["dev"])
	}

	// 1. Dev: an install inside the thread's folder runs without asking.
	th := startThread(t, app, pr.Id, "start: dev install")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("dev install asked: %+v", ap)
	}
	waitFinished(t, app, th.Id, 1)
	if tc := toolBy(app, th.Id, "Bash"); tc.Status != "completed" {
		t.Fatalf("dev install %+v", tc)
	}

	// 2. Staging: a build runs, an install asks.
	th = startThread(t, app, pr.Id, "start: stg build")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("staging build asked: %+v", ap)
	}
	waitFinished(t, app, th.Id, 1)
	th = startThread(t, app, pr.Id, "start: stg install")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Env != "staging" || ap.Action != "shell" || !strings.Contains(ap.Detail, "npm install") || ap.Machine == "" {
		t.Fatalf("staging install card %+v", ap)
	}
	if err := resolve(app, ap.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)

	// 3. Raise both to "ask every step": the same builds now ask.
	saveSettings(app, func(s *pb.Settings) {
		if s.EnvDefaults == nil {
			s.EnvDefaults = map[string]string{}
		}
		s.EnvDefaults["dev"], s.EnvDefaults["staging"] = "ask_every", "ask_every"
	})
	if got := settings(app).EnvDefaults; got["dev"] != "ask_every" || got["staging"] != "ask_every" {
		t.Fatalf("saved defaults %v", got)
	}
	for _, title := range []string{"start: dev build", "start: stg build"} {
		th := startThread(t, app, pr.Id, title)
		ap := askedFor(t, app, th)
		if ap == nil || !strings.Contains(ap.Detail, "echo built") {
			t.Fatalf("%s under ask every step: %+v", title, ap)
		}
		_ = resolve(app, ap.Id, "deny", "once", nil)
		waitFinished(t, app, th.Id, 1)
	}

	// 4. Back to the defaults: dev builds run again.
	saveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"dev": "ask_risky", "staging": "ask_installs"} })
	th = startThread(t, app, pr.Id, "start: dev build again")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("dev build asked after reset: %+v", ap)
	}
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

// Production asks for every step, and approving one takes the passkey (unless Settings says hold only);
// production is never always-allowed.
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

	// 1. Even a build inside the folder asks, as a high-risk production card.
	th := startThread(t, app, pr.Id, "start: prod build")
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
		t.Fatalf("prod build %+v", tc)
	}
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.Env == "prod" {
			t.Fatalf("saved a production rule %+v", r)
		}
	}
	th = startThread(t, app, pr.Id, "start: prod build two")
	ap = askedFor(t, app, th)
	if ap == nil {
		t.Fatal("prod build ran without asking after always")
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

// "Always allow" rules: the sheet's pattern and expiry are kept, they are listed, they stop at expiry, and
// deleting one asks again.
func TestAlwaysAllowRules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Shop")
	b.StartCoordinator(coordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Scenario: workerEnvs})

	// 1. Always allow for five seconds.
	th := startThread(t, app, pr.Id, "start: push one")
	ap := askedFor(t, app, th)
	if ap == nil || ap.Action != "push" {
		t.Fatalf("push card %+v", ap)
	}
	until := time.Now().Add(5 * time.Second).UnixMilli()
	if err := resolve(app, ap.Id, "allow", "always", &pb.RuleInfo{Pattern: "git push origin *", ExpiresMs: until}); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, th.Id, 1)
	rules := app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules()
	if len(rules) != 1 || rules[0].Pattern != "git push origin *" || rules[0].Action != "push" || rules[0].ExpiresMs != until || rules[0].Project != pr.Id || rules[0].CreatedBy == "" {
		t.Fatalf("rules %+v", rules)
	}

	// 2. Inside the window it runs without asking.
	th = startThread(t, app, pr.Id, "start: push two")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("asked inside the window: %+v", ap)
	}

	// 3. After expiry it asks again.
	time.Sleep(time.Until(time.UnixMilli(until)) + time.Second)
	th = startThread(t, app, pr.Id, "start: push three")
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
	th = startThread(t, app, pr.Id, "start: push four")
	if ap := askedFor(t, app, th); ap != nil {
		t.Fatalf("asked with a lasting rule: %+v", ap)
	}
	app.Do(&pb.Request_RuleDelete{RuleDelete: &pb.RuleDelete{Id: id}})
	th = startThread(t, app, pr.Id, "start: push five")
	if ap := askedFor(t, app, th); ap == nil {
		t.Fatal("deleted rule still allowed")
	}
}

// Approving a production computer from Machines, or moving one to production there, is a production approval too:
// without the passkey in the last two minutes the broker refuses it, as it does on the Inbox card.
func TestProductionMachineFromMachinesNeedsThePasskey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Env: "dev"})
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "new-box", Role: "code", Env: "dev"}}).GetSetupCode()
	b.PairPending(stack.MachineOpts{Name: "new-box", Role: "code"}, sc.Code)
	ids := map[string]string{}
	stack.Eventually(t, 20*time.Second, "both machines listed", func() bool {
		for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			ids[m.Name] = m.Id
		}
		return ids["dev-box"] != "" && ids["new-box"] != ""
	})

	toProd := &pb.MachineDecide{Machine: ids["dev-box"], Decision: "update", Env: "prod"}
	approveProd := &pb.MachineDecide{Machine: ids["new-box"], Decision: "approve", Env: "prod", Harnesses: []string{"claude-code"}}
	for _, md := range []*pb.MachineDecide{toProd, approveProd} {
		if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: md}); err == nil || !strings.Contains(err.Error(), "passkey") {
			t.Fatalf("%s %s without the passkey: %v", md.Decision, md.Machine, err)
		}
	}
	// Moving within dev and staging needs nothing.
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: ids["dev-box"], Decision: "update", Env: "staging"}})

	stepUp(t, br)
	for _, md := range []*pb.MachineDecide{toProd, approveProd} {
		app.Do(&pb.Request_MachineDecide{MachineDecide: md})
	}
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Env != "prod" {
			t.Fatalf("%s is %s", m.Name, m.Env)
		}
	}
}
