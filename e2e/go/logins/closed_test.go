package logins

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A sign-in's card you close leaves the Inbox of every device, and neither a fresh code nor a restart of the broker
// brings it back while the thread still waits. Sign In does, and so does another thread that needs it.
func TestAClosedSignInStaysClosed(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Codex later")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{
		Name: "cx", Role: "code", Idle: 2 * time.Second,
		Scenario: `{"rules":[{"match":["start: openai"],"steps":[{"text":"Signed in and done."}]}]}`,
		ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"},
	})
	one := kit.StartThread(t, app, pr.Id, "start: openai one")
	kit.WaitState(t, app, pr.Id, one.Id, "needs_you")
	card := loginItem(app)
	shuts := func(app *stack.App) {
		t.Helper()
		app.Do(&pb.Request_SignInClose{SignInClose: &pb.SignInClose{Machine: card.Machine, Harness: "codex"}})
		stack.Eventually(t, 10*time.Second, "the card left", func() bool {
			l := loginItem(app)
			return l.Closed && l.Code == "" && l.ExpiresMs == 1
		})
	}
	shuts(app)

	b.Restart()
	app = br.Open()
	app.Subscribe("inbox", "chat:"+pr.Id)
	asked := func() int { return len(kit.Calls(m.Calls(), "cx_device_login")) }
	had := asked()
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-expire"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 60*time.Second, "a fresh code for the thread that waits", func() bool { return asked() > had })
	time.Sleep(2 * time.Second)
	if l := loginItem(app); !l.Closed || l.Code != "" {
		t.Fatalf("a fresh code brought the closed card back: %v", l)
	}

	stack.Eventually(t, 60*time.Second, "Sign In brings the card back", func() bool {
		_, err := app.Try(&pb.Request_SignInStart{SignInStart: &pb.SignInStart{Machine: card.Machine, Harness: "codex"}})
		return err == nil && loginItem(app).Code != ""
	})
	shuts(app)
	two := kit.StartThread(t, app, pr.Id, "start: openai two")
	kit.WaitState(t, app, pr.Id, two.Id, "needs_you")
	stack.Eventually(t, 20*time.Second, "another thread brings the card back", func() bool { return loginItem(app).Code != "" })
}
