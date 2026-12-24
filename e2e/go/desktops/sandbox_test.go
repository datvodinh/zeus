package desktops

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Scheduled scripts run in a sandbox where the computer has one: the file system read-only, the daemon's state and
// the home folder hidden, no network but the egress proxy. Running on the host is your choice per computer, and a
// script that needs one or the other waits with a reason until a computer fits.
func TestScriptSandbox(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "hello from %s", strings.Split(r.Host, ":")[0])
	}))
	defer site.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(site.URL, "http://"))

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(kit.CoordStart)
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code"})
	var mc *pb.Machine
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "box" {
			mc = m
		}
	}
	if mc == nil || mc.HostScripts {
		t.Fatalf("machine %+v", mc)
	}
	// The proxy stays in the way of every run: a host on the block list gets its 403.
	kit.SaveSettings(app, func(s *pb.Settings) { s.Network = &pb.NetworkSettings{Blocked: []string{"stranger.localhost"}} })
	probe := fmt.Sprintf(`echo state=$(ls -A %s | tr '\n' ' '); (touch /usr/x 2>/dev/null && echo wrote-usr) || echo usr-read-only; `+
		`echo out > out.txt && echo cwd=$(cat out.txt); `+
		`curl -s -m 5 --noproxy '*' http://127.0.0.1:%s/ >/dev/null && echo direct-open || echo direct-blocked; `+
		`curl -s -m 30 -w ' %%{http_code}' http://granted.localhost:%s/; echo; `+
		`curl -s -m 30 -w ' %%{http_code}' http://stranger.localhost:%s/`, box.State, port, port, port)
	pausedFor := func(sc *pb.Schedule) *pb.Thread {
		t.Helper()
		_, _ = kit.ActSchedule(app, sc.Id, "run_now")
		runs := kit.WaitRuns(t, app, sc.Id, sc.Name+" started", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].Thread != "" })
		var th *pb.Thread
		stack.Eventually(t, 30*time.Second, sc.Name+" paused", func() bool {
			th = app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: runs[0].Thread}}).GetThreadDetail().GetThread()
			return th.GetState() == "paused"
		})
		return th
	}

	if !mc.Sandbox {
		// No sandbox here and host scripts not allowed: the script waits, and says how to fix it.
		sc := kit.SetSchedule(t, app, &pb.Schedule{
			Project: pr.Id, Name: "Probe", Every: "6h", Kind: "script", Run: probe, Notify: "never",
			Egress: []string{"granted.localhost"},
		})
		th := pausedFor(sc)
		if th.PauseReason != "no_computer" || th.Reason != "No computer can run this script in a sandbox" || !strings.Contains(th.Fix, "host scripts") {
			t.Fatalf("paused %q / %q / %q", th.PauseReason, th.Reason, th.Fix)
		}
		// Allowing host scripts on the computer lets it run there, with the proxy still in the way.
		on := true
		app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mc.Id, Decision: "update", HostScripts: &on}})
		runs := kit.WaitRuns(t, app, sc.Id, "probe ran on the host", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
		if !strings.Contains(runs[0].Log, "wrote-usr") && !strings.Contains(runs[0].Log, "usr-read-only") ||
			!strings.Contains(runs[0].Log, "direct-open") || !strings.Contains(runs[0].Log, "hello from granted.localhost 200") ||
			!strings.Contains(runs[0].Log, "Blocked by the egress proxy: stranger.localhost") {
			t.Fatalf("host run log %q", runs[0].Log)
		}
		for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if m.Name == "box" && !m.HostScripts {
				t.Fatal("host scripts not shown as allowed")
			}
		}
		// A script that must be sandboxed still waits.
		strict := kit.SetSchedule(t, app, &pb.Schedule{Project: pr.Id, Name: "Strict", Every: "6h", Kind: "script", Run: "echo hi", Runtime: "sandbox", Notify: "never"})
		if th := pausedFor(strict); th.Reason != "No computer can run this script in a sandbox" {
			t.Fatalf("strict paused %q", th.Reason)
		}
		t.Skip("bubblewrap cannot make a sandbox on this computer (unprivileged user namespaces are blocked); the sandboxed half runs in tools/verify/sandbox.sh")
	}

	// In the sandbox: state hidden, the system read-only, the run's folder writable, no network but the proxy.
	sc := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Probe", Every: "6h", Kind: "script", Run: probe, Notify: "never",
		Egress: []string{"granted.localhost"},
	})
	_, _ = kit.ActSchedule(app, sc.Id, "run_now")
	runs := kit.WaitRuns(t, app, sc.Id, "probe ran in the sandbox", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	log := runs[0].Log
	if !strings.Contains("\n"+log, "\nstate=work\n") {
		t.Fatalf("the sandbox shows the daemon's state:\n%s", log)
	}
	for _, want := range []string{
		"usr-read-only", "cwd=out", "direct-blocked", "hello from granted.localhost 200",
		"Blocked by the egress proxy: stranger.localhost", " 403",
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("sandbox log has no %q:\n%s", want, log)
		}
	}
	// "host" needs your permission on the computer; once given, it runs outside the sandbox.
	host := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Host", Every: "6h", Kind: "script", Run: probe, Runtime: "host", Notify: "never",
		Egress: []string{"granted.localhost"},
	})
	if th := pausedFor(host); th.Reason != "No computer allows scripts outside a sandbox" {
		t.Fatalf("host paused %q", th.Reason)
	}
	on := true
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mc.Id, Decision: "update", HostScripts: &on}})
	runs = kit.WaitRuns(t, app, host.Id, "host run", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if strings.Contains("\n"+runs[0].Log, "\nstate=work\n") || !strings.Contains(runs[0].Log, "direct-open") {
		t.Fatalf("host run log %q", runs[0].Log)
	}
	// With both available, an unmarked script still prefers the sandbox.
	_, _ = kit.ActSchedule(app, sc.Id, "run_now")
	runs = kit.WaitRuns(t, app, sc.Id, "probe ran again", func(r []*pb.ScheduleRun) bool { return len(r) == 2 && r[0].State == "succeeded" })
	if !strings.Contains(runs[0].Log, "direct-blocked") {
		t.Fatalf("second probe left the sandbox: %q", runs[0].Log)
	}
}
