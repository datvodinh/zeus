package runner

import (
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func needsShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the script harness runs sh, which Windows does not have")
	}
}

// leaseOf answers the lease request with env, and everything else with Ok.
func leaseOf(env map[string]string) func(*pb.Request) (*pb.Response, error) {
	return func(req *pb.Request) (*pb.Response, error) {
		if req.GetLeaseGet() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_Lease{Lease: &pb.Lease{Env: env}}}, nil
		}
		return nil, nil
	}
}

func finished(t *testing.T, b *broker, id string) *pb.RunFinish {
	t.Helper()
	return b.await(t, "the end of run "+id, func(r *pb.Request) bool { return r.GetRunFinish().GetRun() == id }).GetRunFinish()
}

// streamed is the run's events as the broker received them, in order and once each.
func streamed(t *testing.T, b *broker, id string) []*pb.StreamEvent {
	t.Helper()
	var out []*pb.StreamEvent
	next := uint64(1)
	for _, req := range b.all() {
		ev := req.GetRunEvents()
		if ev == nil || ev.GetRun() != id {
			continue
		}
		if ev.GetFirstDseq() != next {
			t.Fatalf("a batch starts at %d, want %d: events were lost or sent twice", ev.GetFirstDseq(), next)
		}
		out = append(out, ev.GetEvents()...)
		next += uint64(len(ev.GetEvents()))
	}
	return out
}

func gone(t *testing.T, d *Runner) {
	t.Helper()
	for end := time.Now().Add(30 * time.Second); d.Count() != 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the finished run is still here: %v", d.IDs())
		}
	}
}

func TestAScriptRunStreamsItsOutputAndFinishes(t *testing.T) {
	needsShell(t)
	t.Parallel()
	b := &broker{answer: leaseOf(map[string]string{"DEPLOY_TOKEN": "leased-token-123", "OPENAI_API_KEY": "named-by-the-schedule"})}
	d := newRunner(t, b, Config{})
	a := assigned("rs-ok", "script")
	a.Prompt = `echo "token=$DEPLOY_TOKEN key=$OPENAI_API_KEY proxy=${HTTPS_PROXY:+set} in=$(basename "$PWD")"`
	d.Start(t.Context(), a)
	d.Start(t.Context(), a)
	fin := finished(t, b, "rs-ok")
	if fin.GetState() != "finished" || fin.GetError() != "" || !strings.HasPrefix(fin.GetNativeSession(), "script-") {
		t.Fatalf("the run ended %v", fin)
	}
	evs := streamed(t, b, "rs-ok")
	var out, reason string
	for _, ev := range evs {
		if tc := ev.GetToolCall(); tc != nil && tc.GetStatus() == "completed" {
			out = tc.GetOutput()
		}
		if te := ev.GetTurnEnd(); te != nil {
			reason = te.GetReason()
		}
	}
	if out != "token=leased-token-123 key=named-by-the-schedule proxy=set in=th_rs-ok\n" || reason != "completed" {
		t.Fatalf("output %q, turn end %q", out, reason)
	}
	steps := 0
	for _, ev := range evs {
		if s := ev.GetStep(); s != nil {
			steps++
			if s.GetKind() != "tool" || s.GetStatus() != "done" {
				t.Errorf("step = %v", s)
			}
		}
	}
	if steps != 1 {
		t.Errorf("%d steps for one finished command", steps)
	}
	leases, accepts := 0, 0
	for _, req := range b.all() {
		if req.GetLeaseGet() != nil {
			leases++
		}
		if acc := req.GetRunAccept(); acc != nil {
			accepts++
			if acc.GetRun() != "rs-ok" || acc.GetNativeSession() != fin.GetNativeSession() {
				t.Errorf("accept = %v", acc)
			}
		}
		if at := req.GetAgentTool(); at != nil {
			t.Errorf("a script asked for %s", at.GetTool())
		}
	}
	if leases != 1 || accepts != 1 {
		t.Errorf("%d leases and %d accepts for one run assigned twice", leases, accepts)
	}
	gone(t, d)
}

func TestAScriptThatFailsEndsItsTurnWithAnError(t *testing.T) {
	needsShell(t)
	t.Parallel()
	b := &broker{answer: leaseOf(nil)}
	d := newRunner(t, b, Config{})
	a := assigned("rs-fail", "script")
	a.Prompt = "echo before; echo broken >&2; exit 3"
	d.Start(t.Context(), a)
	if fin := finished(t, b, "rs-fail"); fin.GetState() != "finished" {
		t.Fatalf("the run ended %v", fin)
	}
	var exit int32
	var reason, summary string
	for _, ev := range streamed(t, b, "rs-fail") {
		if tc := ev.GetToolCall(); tc != nil && tc.GetStatus() == "failed" {
			exit = tc.GetExitCode()
		}
		if te := ev.GetTurnEnd(); te != nil {
			reason = te.GetReason()
		}
		if m := ev.GetAgentMessage(); m != nil {
			summary = m.GetText()
		}
	}
	if exit != 3 || reason != "error" || summary != "Failed · exit 3 · broken" {
		t.Fatalf("exit %d, turn end %q, summary %q", exit, reason, summary)
	}
}

func TestARunThatCannotStartIsReportedAsFailed(t *testing.T) {
	t.Parallel()
	refuse := func(*pb.Request) (*pb.Response, error) { return nil, wire.Errf("forbidden", "no lease for you") }
	cases := []struct {
		name    string
		harness string
		sandbox bool
		answer  func(*pb.Request) (*pb.Response, error)
		want    string
	}{
		{"a harness this daemon does not know", "nope", false, leaseOf(nil), "could not start nope: "},
		{"a lease the broker refuses", "script", false, refuse, "could not start script: forbidden: no lease for you"},
		{"a sandbox this computer cannot make", "script", true, leaseOf(nil), "could not start script: this computer cannot run scripts in a sandbox (bubblewrap is missing or blocked)"},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			b := &broker{answer: c.answer}
			d := newRunner(t, b, Config{})
			id := "rs-bad" + string(rune('a'+i))
			a := assigned(id, c.harness)
			a.Sandbox, a.Prompt = c.sandbox, "echo never"
			d.Start(t.Context(), a)
			fin := finished(t, b, id)
			if fin.GetState() != "failed" || !strings.HasPrefix(fin.GetError(), c.want) {
				t.Fatalf("the run ended %v, want failed: %s", fin, c.want)
			}
			if len(streamed(t, b, id)) != 0 {
				t.Fatal("a run that never started sent events")
			}
			gone(t, d)
		})
	}
}

func TestCancellingARunStopsItsProcessAndFinishesIt(t *testing.T) {
	needsShell(t)
	t.Parallel()
	b := &broker{answer: leaseOf(nil)}
	d := newRunner(t, b, Config{})
	a := assigned("rs-stop", "script")
	a.Prompt = "echo started; sleep 300"
	d.Start(t.Context(), a)
	b.await(t, "the run's accept", func(r *pb.Request) bool { return r.GetRunAccept() != nil })
	d.Cancel("rs-stop", "cancelled")
	if fin := finished(t, b, "rs-stop"); fin.GetState() != "finished" {
		t.Fatalf("a cancelled run ended %v", fin)
	}
	gone(t, d)
}

func TestAScriptOverItsTimeLimitIsStopped(t *testing.T) {
	needsShell(t)
	if testing.Short() {
		t.Skip("waits a second for the limit")
	}
	t.Parallel()
	b := &broker{answer: leaseOf(nil)}
	d := newRunner(t, b, Config{})
	a := assigned("rs-slow", "script")
	a.Prompt, a.TimeoutS = "sleep 300", 1
	d.Start(t.Context(), a)
	finished(t, b, "rs-slow")
	var exit int32
	var out string
	for _, ev := range streamed(t, b, "rs-slow") {
		if tc := ev.GetToolCall(); tc != nil && tc.GetStatus() == "failed" {
			exit, out = tc.GetExitCode(), tc.GetOutput()
		}
	}
	if exit != 124 || !strings.HasSuffix(out, "timed out\n") {
		t.Fatalf("exit %d, output %q", exit, out)
	}
}

func TestEventsTheBrokerDidNotTakeAreSentAgainFromTheFirstOneMissing(t *testing.T) {
	needsShell(t)
	t.Parallel()
	var batches atomic.Int32
	b := &broker{answer: leaseOf(nil), ack: func(ev *pb.RunEvents) uint64 {
		switch batches.Add(1) {
		case 1:
			return 0
		case 2:
			return ev.GetFirstDseq()
		}
		return ev.GetFirstDseq() + uint64(len(ev.GetEvents())) - 1
	}}
	d := newRunner(t, b, Config{})
	a := assigned("rs-resend", "script")
	a.Prompt = "echo one"
	r := d.take(a)
	if err := r.start(t.Context()); err != nil {
		t.Fatal(err)
	}
	finished(t, b, "rs-resend")
	var firsts []uint64
	seen := map[uint64]string{}
	for _, req := range b.all() {
		ev := req.GetRunEvents()
		if ev == nil {
			continue
		}
		firsts = append(firsts, ev.GetFirstDseq())
		for i, e := range ev.GetEvents() {
			n := ev.GetFirstDseq() + uint64(i)
			if was, ok := seen[n]; ok && was != e.String() {
				t.Fatalf("event %d was sent as %s and then as %s", n, was, e)
			}
			seen[n] = e.String()
		}
	}
	if len(firsts) < 3 || firsts[0] != 1 || firsts[1] != 1 || firsts[2] != 2 {
		t.Fatalf("batches started at %v: want 1 again after nothing was taken, then 2 after one was", firsts)
	}
	for n := uint64(1); n <= uint64(len(seen)); n++ {
		if _, ok := seen[n]; !ok {
			t.Fatalf("event %d never reached the broker", n)
		}
	}
	if !r.spool.Empty() {
		t.Fatal("the run ended with events the broker never acknowledged")
	}
}

func TestTheBriefNamesOnlyStepsThatStillConfirm(t *testing.T) {
	t.Parallel()
	if strings.Contains(workerBrief, "production") {
		t.Error("the brief says changing production confirms; production deploys left the short list in v1.56")
	}
	for _, step := range []string{"publishing a package", "pushing to a default branch", "capability"} {
		if !strings.Contains(workerBrief, step) {
			t.Errorf("the brief does not name %q among the steps that confirm", step)
		}
	}
	if !strings.Contains(workerBrief, "push that branch (git push origin HEAD), as a push to any other branch is refused") {
		t.Error("the brief does not say the broker's gate takes only the thread's branch")
	}
}
