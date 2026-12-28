package inbox

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Agents work on their own: an install, a build, a deploy and a branch push run without a card in the default mode;
// pushing to the default branch is the one confirmation; an always-blocked step is refused with no card. Settings
// can raise the mode to "ask for installs and deploys" or "ask every step", and allowing never takes a passkey.
func TestAgentsWorkOnTheirOwn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: kit.WorkerSteps})

	if got := kit.Settings(app).AgentMode; got != "auto" {
		t.Fatalf("default mode %q", got)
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

	// 1. Installs, builds and deploys run without asking.
	runs("start: install")
	runs("start: build")
	runs("start: deploy")

	// 2. Pushing to main is the one confirmation; "always" is not saved for it.
	th := kit.StartThread(t, app, pr.Id, "start: push")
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
	th = kit.StartThread(t, app, pr.Id, "start: push again")
	if ap := kit.AskedFor(t, app, th); ap == nil {
		t.Fatal("the second push to main did not confirm")
	} else {
		_ = kit.Resolve(app, ap.Id, "deny", "once", nil)
	}
	kit.WaitFinished(t, app, th.Id, 1)

	// 3. Always blocked: refused at once, with a reason and no card.
	th = kit.StartThread(t, app, pr.Id, "start: force")
	if ap := kit.AskedFor(t, app, th); ap != nil {
		t.Fatalf("a blocked step raised a card: %+v", ap)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "never allowed") {
		t.Fatalf("force push %+v", tc)
	}

	// 4. "Ask for installs and deploys" asks for those and lets a build run; allowing needs no passkey.
	kit.SaveSettings(app, func(s *pb.Settings) { s.AgentMode = "ask_installs" })
	if got := kit.Settings(app).AgentMode; got != "ask_installs" {
		t.Fatalf("saved mode %q", got)
	}
	th = kit.StartThread(t, app, pr.Id, "start: deploy again")
	ap = kit.AskedFor(t, app, th)
	if ap == nil || ap.Machine == "" {
		t.Fatalf("a deploy did not ask: %+v", ap)
	}
	if err := kit.Resolve(app, ap.Id, "allow", "once", nil); err != nil {
		t.Fatalf("allow: %v", err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	runs("start: build again")

	// 5. "Ask before every step" asks for a build too.
	kit.SaveSettings(app, func(s *pb.Settings) { s.AgentMode = "ask_every" })
	th = kit.StartThread(t, app, pr.Id, "start: build once more")
	if ap := kit.AskedFor(t, app, th); ap == nil {
		t.Fatal("a build did not ask in ask before every step")
	} else {
		_ = kit.Resolve(app, ap.Id, "deny", "once", nil)
	}
	kit.WaitFinished(t, app, th.Id, 1)

	// 6. The retired "ask for risky steps" reads as working on their own.
	kit.SaveSettings(app, func(s *pb.Settings) { s.AgentMode = "ask_risky" })
	if got := kit.Settings(app).AgentMode; got != "auto" {
		t.Fatalf("ask_risky reads as %q", got)
	}
	runs("start: build at last")
}

// "Always allow" rules (with "ask every step" on): the sheet's pattern and expiry are kept, they are
// listed, they stop at expiry, and deleting one asks again.
func TestAlwaysAllowRules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: kit.WorkerSteps})
	kit.SaveSettings(app, func(s *pb.Settings) { s.AgentMode = "ask_every" })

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
