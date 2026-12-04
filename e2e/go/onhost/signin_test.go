package onhost

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerSignIn = `{"rules":[
 {"match":["start: openai"],"steps":[{"text":"Working on Codex."},{"sleep_ms":4000},{"text":"Done on Codex."}]}
]}`

// machine is one of your computers as Machines lists it.
func machine(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == name {
			return mc
		}
	}
	t.Fatalf("no computer named %s", name)
	return nil
}

// Sign-ins and your computers are the broker's side, threads and runs the project's (ADR 0007). When a project's
// records are on its computer the broker asks that computer instead of reading its own tables: a thread whose run
// waits for a sign-in needs you and points at the Sign In item, it runs once you sign in, and Machines shows the
// project under its coordinator's computer and the run under the computer it is on.
func TestAThreadOfAProjectOnItsComputerWaitsForASignIn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "cx", Role: "code", Scenario: workerSignIn, Idle: 2 * time.Second, ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})
	offer := app.Wait("inbox", 30*time.Second, "sign-in offered when the computer joins", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.Harness == "codex" && l.MachineName == "cx" && l.Code != ""
	}).GetLoginRequired()
	pr := onHost(t, app, "Signed out")
	host := machine(t, app, stack.CoordinatorName)
	if !slices.Contains(host.HostedProjects, pr.Id) {
		t.Fatalf("the coordinator's computer lists the project it holds: %v", host.HostedProjects)
	}
	// The relay finds the project's computer though the broker has no row for the project.
	call := &pb.Request_RelayCall{RelayCall: &pb.RelayCall{Project: pr.Id, Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}}}
	if info := app.Do(call).GetRelayResult().GetHostInfo(); info.GetMachine() != host.Id || info.GetRecords().GetState() != "ready" {
		t.Fatalf("the project's computer answers the relay: %v", info)
	}

	th := kit.StartThread(t, app, pr.Id, "start: openai build")
	waiting := kit.WaitState(t, app, pr.Id, th.Id, "needs_you")
	if waiting.Reason != "Waiting for you to sign in to ChatGPT" {
		t.Fatalf("waiting %q", waiting.Reason)
	}
	stack.Eventually(t, 10*time.Second, "the thread points at the Sign In item", func() bool {
		d := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread()
		return d.State == "needs_you" && d.SignIn == "login:codex:"+offer.Machine
	})

	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	app.Wait("thread:"+th.Id, 60*time.Second, "the run starts once you signed in", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	stack.Eventually(t, 10*time.Second, "cx is at work on the run", func() bool { return machine(t, app, "cx").Activity == "work" })
	kit.WaitFinished(t, app, th.Id, 1)
	if txt := app.Text("thread:" + th.Id); len(txt) == 0 || txt[len(txt)-1] != "Done on Codex." {
		t.Fatalf("texts %q", txt)
	}
	stack.Eventually(t, 10*time.Second, "cx is idle and remembers its last run", func() bool {
		mc := machine(t, app, "cx")
		return mc.Activity == "idle" && mc.LastActiveMs > 0
	})
	if ours := b.Strings(`SELECT ((SELECT count(*) FROM public.threads) + (SELECT count(*) FROM public.runs))::text`); ours[0] != "0" {
		t.Fatalf("threads and runs in the broker: %s", ours[0])
	}
}
