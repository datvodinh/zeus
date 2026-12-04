package logins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerShared = `{"rules":[
 {"match":["start: openai long"],"steps":[{"text":"Started."},{"sleep_ms":9000},{"refresh":true},{"text":"Still going."}]},
 {"match":["start: openai hang"],"steps":[{"text":"Hanging on."},{"sleep_ms":60000},{"text":"Never said."}]},
 {"match":["start: openai"],"steps":[{"text":"First."},{"refresh":true},{"text":"Refreshed."}]}
]}`

func loginChanged(app *stack.App, what string, f func(*pb.Login) bool) *pb.Login {
	return app.Wait("fleet", 60*time.Second, what, func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginChanged().GetLogin()
		return l != nil && l.Harness == "codex" && f(l)
	}).GetLoginChanged().GetLogin()
}

// signInCodex runs the app's Sign In for Codex and approves the device code on the computer the broker picked.
func signInCodex(t *testing.T, app *stack.App, m *stack.Machine, name string) {
	t.Helper()
	l := app.Do(&pb.Request_LoginStart{LoginStart: &pb.LoginStart{Harness: "codex", Method: "device"}}).GetLogin()
	if l.Id != "login:codex" || l.State != "signing_in" {
		t.Fatalf("sign-in started %v", l)
	}
	app.Wait("fleet", 30*time.Second, "the code to confirm", func(ev *pb.StreamEvent) bool {
		st := ev.GetLoginStep()
		return st != nil && st.Kind == "confirm_code" && strings.HasPrefix(st.Code, "FAKE-") && st.MachineName == name && st.Url != "" &&
			st.Command != ""
	})
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	app.Wait("fleet", 30*time.Second, "sign-in done", func(ev *pb.StreamEvent) bool {
		st := ev.GetLoginStep()
		return st != nil && st.Kind == "done"
	})
}

func machineItems(app *stack.App, name string) int {
	n := 0
	for _, ev := range app.Events("inbox") {
		if l := ev.GetLoginRequired(); l != nil && l.MachineName == name && l.ExpiresMs != 1 {
			n++
		}
	}
	return n
}

func sharedItems(app *stack.App) (raised, cleared int) {
	for _, ev := range app.Events("inbox") {
		if l := ev.GetLoginRequired(); l != nil && ev.Id == "login:codex" {
			if l.ExpiresMs == 1 {
				cleared++
			} else {
				raised++
			}
		}
	}
	return
}

// One Codex sign-in, made in the app on the coordinator's computer, runs Codex everywhere: that computer keeps the
// file, runs elsewhere get only the access token (sealed for their computer, in memory, nothing on disk), Codex asking
// for a fresh token mid-turn gets the keeper's, and the keeper renews its copy while two runs go on. A refused renewal
// raises the one sign-in item and a new run waits on it until you sign in again; signing out pauses a live run.
func TestCodexSignInOnceRunsEverywhere(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-login-renew", "3s"}})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shared sign-in")

	if _, err := app.Try(&pb.Request_LoginStart{LoginStart: &pb.LoginStart{Harness: "codex", Method: "device"}}); err == nil ||
		!strings.Contains(err.Error(), "no computer") {
		t.Fatalf("no computer to sign in on: %v", err)
	}
	co := b.StartCoordinator(kit.CoordStart)
	a := b.Pair(app, stack.MachineOpts{Name: "a", Role: "code", ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})
	var cx *pb.Login
	for _, l := range app.Do(&pb.Request_LoginList{LoginList: &pb.LoginList{}}).GetLogins().GetLogins() {
		if l.Harness == "codex" {
			cx = l
		}
	}
	if cx == nil || cx.State == "ok" || len(cx.Methods) == 0 {
		t.Fatalf("codex before signing in %v", cx)
	}
	signInCodex(t, app, co, stack.CoordinatorName)
	ok := loginChanged(app, "signed in", func(l *pb.Login) bool { return l.State == "ok" })
	if ok.Account != "dev@example.com" || ok.Plan != "plus" || ok.ExpiresMs == 0 || ok.Kind != "subscription" || ok.Delivery != "token" {
		t.Fatalf("shared sign-in %v", ok)
	}
	if n := len(kit.Calls(co.Calls(), "cx_device_login")); n == 0 {
		t.Fatal("the sign-in ran Codex's own device login on the coordinator's computer")
	}

	// Computer b never signs in: it asks for nothing when it joins, and its runs get the token.
	a.Proc.Kill()
	m := b.Pair(app, stack.MachineOpts{Name: "b", Role: "code", Scenario: workerShared, Idle: 2 * time.Second, ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})
	th := kit.StartThread(t, app, pr.Id, "start: openai on b")
	kit.WaitFinished(t, app, th.Id, 1)
	if txt := app.Text("thread:" + th.Id); len(txt) == 0 || txt[len(txt)-1] != "Refreshed." {
		t.Fatalf("texts %q", txt)
	}
	logins := kit.Calls(m.Calls(), "cx_tokens_login")
	if len(logins) != 1 || logins[0]["account"] != "acct-fake" || logins[0]["plan"] != "plus" || logins[0]["home_has_auth"] != false {
		t.Fatalf("b ran on the shared token, nothing on disk: %v", logins)
	}
	if r := kit.Calls(m.Calls(), "cx_tokens_refreshed"); len(r) != 1 || r[0]["account"] != "acct-fake" || r[0]["hash"] == "" {
		t.Fatalf("Codex asked for a fresh token and got the keeper's: %v", r)
	}
	if n := machineItems(app, "b"); n != 0 {
		t.Fatalf("b asked for a sign-in of its own: %d items", n)
	}

	// Two runs go on while the keeper renews its copy.
	renews := len(kit.Calls(co.Calls(), "cx_renew"))
	t1 := kit.StartThread(t, app, pr.Id, "start: openai long one")
	t2 := kit.StartThread(t, app, pr.Id, "start: openai long two")
	kit.WaitFinished(t, app, t1.Id, 1)
	kit.WaitFinished(t, app, t2.Id, 1)
	for _, x := range []*pb.Thread{t1, t2} {
		if txt := app.Text("thread:" + x.Id); len(txt) == 0 || txt[len(txt)-1] != "Still going." {
			t.Fatalf("a run during a renewal: %q", txt)
		}
	}
	var good int
	for _, c := range kit.Calls(co.Calls(), "cx_renew")[renews:] {
		if c["ok"] == true {
			good++
		}
	}
	if good == 0 {
		t.Fatal("the keeper renewed while the runs went on")
	}
	loginChanged(app, "renewed", func(l *pb.Login) bool { return l.State == "ok" && l.RenewedMs > ok.RenewedMs })

	// The vendor refuses the next renewal: one sign-in item, and a new run waits on it.
	if err := os.WriteFile(filepath.Join(co.FakeDir, "codex-renew-refused"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ex := loginChanged(app, "expired", func(l *pb.Login) bool { return l.State == "expired" })
	if ex.Hint == "" {
		t.Fatalf("expired sign-in says why: %v", ex)
	}
	stack.Eventually(t, 10*time.Second, "the one sign-in item", func() bool { r, _ := sharedItems(app); return r == 1 })
	waiting := kit.StartThread(t, app, pr.Id, "start: openai after expiry")
	app.Wait("chat:"+pr.Id, 30*time.Second, "the thread waits on the shared item", func(ev *pb.StreamEvent) bool {
		th := ev.GetThreadState().GetThread()
		return th.GetId() == waiting.Id && th.State == "needs_you" && th.SignIn == "login:codex"
	})
	// Threads waiting on the sign-in hold no subscription slot: a fourth one waits too, rather than pausing for room.
	more := []*pb.Thread{waiting}
	for _, n := range []string{"two", "three", "four"} {
		x := kit.StartThread(t, app, pr.Id, "start: openai after expiry "+n)
		app.Wait("chat:"+pr.Id, 30*time.Second, "thread "+n+" waits on the shared item", func(ev *pb.StreamEvent) bool {
			th := ev.GetThreadState().GetThread()
			return th.GetId() == x.Id && th.State == "needs_you" && th.SignIn == "login:codex"
		})
		more = append(more, x)
	}
	time.Sleep(4 * time.Second)
	if r, _ := sharedItems(app); r != 1 || machineItems(app, "b") != 0 {
		t.Fatalf("still one item: %d shared, %d on b", r, machineItems(app, "b"))
	}
	_ = os.Remove(filepath.Join(co.FakeDir, "codex-renew-refused"))
	signInCodex(t, app, co, stack.CoordinatorName)
	for _, x := range more {
		kit.WaitFinished(t, app, x.Id, 1)
	}
	if txt := app.Text("thread:" + waiting.Id); len(txt) == 0 || txt[len(txt)-1] != "Refreshed." {
		t.Fatalf("the waiting thread ran after the new sign-in: %q", txt)
	}
	if _, c := sharedItems(app); c == 0 {
		t.Fatal("the sign-in item cleared")
	}

	// Signing out stops the live run and pauses its thread.
	before := len(kit.Calls(m.Calls(), "cx_tokens_login"))
	live := kit.StartThread(t, app, pr.Id, "start: openai hang")
	stack.Eventually(t, 30*time.Second, "the run is live", func() bool { return len(kit.Calls(m.Calls(), "cx_tokens_login")) > before })
	out := app.Do(&pb.Request_LoginEnd{LoginEnd: &pb.LoginEnd{Id: "login:codex"}}).GetLogin()
	if out.State == "ok" {
		t.Fatalf("signed out %v", out)
	}
	p := kit.WaitState(t, app, pr.Id, live.Id, "paused")
	if p.Reason != "Signed out" {
		t.Fatalf("paused thread %v", p)
	}
	time.Sleep(3 * time.Second)
	if th := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: live.Id}}).GetThreadDetail().GetThread(); th.GetState() != "paused" {
		t.Fatalf("the thread stays paused until you sign in again: %v", th)
	}
}
