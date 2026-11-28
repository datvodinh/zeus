package inbox

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Agents work on their own: an install, a build and a branch push run without a card in every environment's default
// mode; pushing to the default branch is the one confirmation; an always-blocked step is refused with no card.
// Settings can raise an environment to "ask for installs and deploys" or "ask every step".
func TestAgentsWorkOnTheirOwn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Env: "dev", Scenario: kit.WorkerEnvs})
	b.Pair(app, stack.MachineOpts{Name: "stg-box", Role: "code", Env: "staging", Scenario: kit.WorkerEnvs})

	if got := kit.Settings(app).EnvDefaults; got["dev"] != "auto" || got["staging"] != "auto" || got["prod"] != "auto" {
		t.Fatalf("defaults %v", got)
	}
	runs := func(title string) {
		t.Helper()
		th := kit.StartThread(t, app, pr.Id, title)
		if ap := kit.AskedFor(t, app, th); ap != nil {
			t.Fatalf("%s asked: %+v", title, ap)
		}
		kit.WaitFinished(t, app, th.Id, 1)
		if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Status != "completed" {
			t.Fatalf("%s: %+v", title, tc)
		}
	}

	// 1. Installs and builds run on dev and staging without asking.
	runs("start: dev install")
	runs("start: stg install")
	runs("start: stg build")

	// 2. Pushing to main is the one confirmation; "always" is not saved for it.
	th := kit.StartThread(t, app, pr.Id, "start: dev push")
	ap := kit.AskedFor(t, app, th)
	if ap == nil || ap.Action != "push" || !strings.Contains(ap.Detail, "git push origin main") {
		t.Fatalf("push card %+v", ap)
	}
	if err := kit.Resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	if rules := app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules(); len(rules) != 0 {
		t.Fatalf("saved a rule for the short list: %+v", rules)
	}
	th = kit.StartThread(t, app, pr.Id, "start: dev push again")
	if ap := kit.AskedFor(t, app, th); ap == nil {
		t.Fatal("the second push to main did not confirm")
	} else {
		_ = kit.Resolve(app, ap.Id, "deny", "once", nil)
	}
	kit.WaitFinished(t, app, th.Id, 1)

	// 3. Always blocked: refused at once, with a reason and no card.
	th = kit.StartThread(t, app, pr.Id, "start: dev force")
	if ap := kit.AskedFor(t, app, th); ap != nil {
		t.Fatalf("a blocked step raised a card: %+v", ap)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "never allowed") {
		t.Fatalf("force push %+v", tc)
	}

	// 4. Staging asks for installs and deploys; dev asks every step.
	kit.SaveSettings(app, func(s *pb.Settings) {
		s.EnvDefaults = map[string]string{"dev": "ask_every", "staging": "ask_installs"}
	})
	if got := kit.Settings(app).EnvDefaults; got["dev"] != "ask_every" || got["staging"] != "ask_installs" || got["prod"] != "auto" {
		t.Fatalf("saved defaults %v", got)
	}
	for _, title := range []string{"start: stg install", "start: dev build"} {
		th := kit.StartThread(t, app, pr.Id, title)
		ap := kit.AskedFor(t, app, th)
		if ap == nil || ap.Machine == "" {
			t.Fatalf("%s did not ask: %+v", title, ap)
		}
		_ = kit.Resolve(app, ap.Id, "deny", "once", nil)
		kit.WaitFinished(t, app, th.Id, 1)
	}
	runs("start: stg build")

	// 5. The retired "ask for risky steps" reads as working on their own.
	kit.SaveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"dev": "ask_risky"} })
	if got := kit.Settings(app).EnvDefaults["dev"]; got != "auto" {
		t.Fatalf("ask_risky reads as %q", got)
	}
	runs("start: dev build again")
}

// Production runs builds on its own but confirms deploys, and approving one takes the passkey (unless Settings says
// hold only); production is never always-allowed.
func TestProductionNeedsThePasskey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordEnvs)
	// Pairing a production computer is itself a production approval: confirm on another signed-in browser.
	// Confirming is per session, so the first browser stays unconfirmed.
	brP := b.NewBrowser()
	brP.Passkey = br.Passkey
	if st := brP.SignIn(); st != 200 {
		t.Fatalf("sign-in %d", st)
	}
	appP := brP.Open()
	appP.Subscribe("fleet", "inbox")
	kit.StepUp(t, brP)
	b.Pair(appP, stack.MachineOpts{Name: "prod-box", Role: "code", Env: "prod", Scenario: kit.WorkerEnvs})

	// 1. A build runs without asking; a deploy asks, as a high-risk production card.
	th := kit.StartThread(t, app, pr.Id, "start: prod build")
	if ap := kit.AskedFor(t, app, th); ap != nil {
		t.Fatalf("prod build asked: %+v", ap)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	th = kit.StartThread(t, app, pr.Id, "start: prod deploy")
	ap := kit.AskedFor(t, app, th)
	if ap == nil || ap.Env != "prod" || ap.Risk != "high" {
		t.Fatalf("prod card %+v", ap)
	}
	// 2. Allow without the passkey is refused; deny never needs it.
	if err := kit.Resolve(app, ap.Id, "allow", "once", nil); err == nil || !strings.Contains(err.Error(), "passkey") {
		t.Fatalf("prod allow without step-up: %v", err)
	}
	// 3. Confirm with the passkey, then allow "always": it runs, and no production rule is saved.
	kit.StepUp(t, br)
	if err := kit.Resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Status != "completed" {
		t.Fatalf("prod deploy %+v", tc)
	}
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.Env == "prod" {
			t.Fatalf("saved a production rule %+v", r)
		}
	}
	th = kit.StartThread(t, app, pr.Id, "start: prod deploy two")
	ap = kit.AskedFor(t, app, th)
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
	if err := kit.Resolve(app2, ap.Id, "allow", "once", nil); err == nil {
		t.Fatal("a fresh session approved production without the passkey")
	}

	// 5. Settings › Approve production with: Hold to Approve only.
	kit.SaveSettings(app2, func(s *pb.Settings) { s.ApproveProdWith = "hold" })
	if err := kit.Resolve(app2, ap.Id, "allow", "once", nil); err != nil {
		t.Fatalf("hold only: %v", err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
}

// "Always allow" rules (for an environment set to "ask every step"): the sheet's pattern and expiry are kept, they are
// listed, they stop at expiry, and deleting one asks again.
func TestAlwaysAllowRules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordEnvs)
	b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Scenario: kit.WorkerEnvs})
	kit.SaveSettings(app, func(s *pb.Settings) { s.EnvDefaults = map[string]string{"dev": "ask_every"} })

	// 1. Always allow for five seconds.
	th := kit.StartThread(t, app, pr.Id, "start: build one")
	ap := kit.AskedFor(t, app, th)
	if ap == nil || ap.Action != "shell" {
		t.Fatalf("build card %+v", ap)
	}
	until := time.Now().Add(5 * time.Second).UnixMilli()
	if err := kit.Resolve(app, ap.Id, "allow", "always", &pb.RuleInfo{Pattern: "echo built*", ExpiresMs: until}); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	rules := app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules()
	if len(rules) != 1 || rules[0].Pattern != "echo built*" || rules[0].Action != "shell" || rules[0].ExpiresMs != until || rules[0].Project != pr.Id || rules[0].CreatedBy == "" {
		t.Fatalf("rules %+v", rules)
	}

	// 2. Inside the window it runs without asking.
	th = kit.StartThread(t, app, pr.Id, "start: build two")
	if ap := kit.AskedFor(t, app, th); ap != nil {
		t.Fatalf("asked inside the window: %+v", ap)
	}

	// 3. After expiry it asks again.
	time.Sleep(time.Until(time.UnixMilli(until)) + time.Second)
	th = kit.StartThread(t, app, pr.Id, "start: build three")
	ap = kit.AskedFor(t, app, th)
	if ap == nil {
		t.Fatal("expired rule still allowed")
	}

	// 4. A rule without expiry, then deleted: it asks again.
	if err := kit.Resolve(app, ap.Id, "allow", "always", nil); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	var id string
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.ExpiresMs == 0 {
			id = r.Id
		}
	}
	if id == "" {
		t.Fatal("no lasting rule saved")
	}
	th = kit.StartThread(t, app, pr.Id, "start: build four")
	if ap := kit.AskedFor(t, app, th); ap != nil {
		t.Fatalf("asked with a lasting rule: %+v", ap)
	}
	app.Do(&pb.Request_RuleDelete{RuleDelete: &pb.RuleDelete{Id: id}})
	th = kit.StartThread(t, app, pr.Id, "start: build five")
	if ap := kit.AskedFor(t, app, th); ap == nil {
		t.Fatal("deleted rule still allowed")
	}
}
