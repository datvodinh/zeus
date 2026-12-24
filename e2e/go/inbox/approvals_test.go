package inbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerApprovals = `{"rules":[
 {"match":["start: push"],"steps":[
   {"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Push the branch"}},
   {"text":"push step done"}]},
 {"match":["start: wipe"],"steps":[
   {"tool":"Bash","input":{"command":"rm -rf /","description":"Wipe"}},
   {"text":"wipe step done"}]},
 {"match":["start: outside"],"steps":[
   {"tool":"Write","input":{"file_path":"/tmp/outside-e2e.txt","content":"x"}},
   {"text":"outside step done"}]}
]}`

// A step on the short list (here a push to main) waits in the Inbox; the thread shows it needs you; allow and deny
// reach the worker, and "always" is not saved for it. Destructive steps are refused and other steps just run.
func TestApprovalsInTheInbox(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	chat := "chat:" + pr.Id
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerApprovals})

	// 1. Push asks; you allow once.
	th := kit.StartThread(t, app, pr.Id, "start: push")
	req := app.Wait("inbox", 30*time.Second, "push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}).GetApprovalRequested().Approval
	if req.Action != "push" || !strings.Contains(req.Detail, "git push") || req.Risk != "high" || req.ThreadTitle != "start: push" || req.ProjectName != "Ops" || req.Machine == "" {
		t.Fatalf("approval card %+v", req)
	}
	app.Wait(chat, 10*time.Second, "card needs you", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		return s != nil && s.Thread.Id == th.Id && s.Thread.State == "needs_you"
	})
	// The coordinator can see it but has no way to approve: only an app request resolves it.
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "allow", Scope: "once"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.Status != "completed" || !strings.Contains(tc.Output, "pushed") {
		t.Fatalf("push ran: %+v", tc)
	}
	if _, err := app.Try(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "deny"}}); err == nil {
		t.Fatal("decided twice")
	}

	// 2. Push again; you deny; the worker gets the reason as a failed tool.
	th2 := kit.StartThread(t, app, pr.Id, "start: push")
	req2 := app.Wait("inbox", 30*time.Second, "second push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th2.Id
	}).GetApprovalRequested().Approval
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req2.Id, Decision: "deny", Scope: "once"}})
	app.Wait("thread:"+req2.Thread, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if tc := kit.ToolBy(app, req2.Thread, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "Denied in the Inbox") {
		t.Fatalf("denied push: %+v", tc)
	}

	// 3. "Always" is not saved for the short list: the next push to main asks again.
	th3 := kit.StartThread(t, app, pr.Id, "start: push")
	req3 := app.Wait("inbox", 30*time.Second, "third push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th3.Id
	}).GetApprovalRequested().Approval
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req3.Id, Decision: "allow", Scope: "always"}})
	app.Wait("thread:"+th3.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	th4 := kit.StartThread(t, app, pr.Id, "start: push")
	req4 := app.Wait("inbox", 30*time.Second, "push asks again", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th4.Id
	}).GetApprovalRequested().Approval
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req4.Id, Decision: "deny"}})
	app.Wait("thread:"+th4.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })

	// 4. Destructive commands never reach the Inbox.
	th5 := kit.StartThread(t, app, pr.Id, "start: wipe")
	app.Wait("thread:"+th5.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if tc := kit.ToolBy(app, th5.Id, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "never allowed") {
		t.Fatalf("wipe: %+v", tc)
	}
	// 5. Writing outside the thread's folder just runs.
	th6 := kit.StartThread(t, app, pr.Id, "start: outside")
	app.Wait("thread:"+th6.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th6.Id {
			t.Fatalf("outside write asked: %+v", a.Approval)
		}
	}
	if tc := kit.ToolBy(app, th6.Id, "Write"); tc.Status != "completed" {
		t.Fatalf("outside write %+v", tc)
	}
	if !strings.Contains(m.Calls(), `"decision":"deny","kind":"hook"`) {
		t.Fatal("hook decisions not recorded by the harness")
	}
	if n := len(app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals()); n != 0 {
		t.Fatalf("%d approvals still pending", n)
	}
}

// The program that a harness asks before each step can be gone, as when somebody removed the daemon. A step that nobody
// could be asked about is refused: it does not run unseen.
func TestAStepThatNobodyCouldBeAskedAbout(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(kit.CoordStart)
	daemon := stack.OwnDaemon(t)
	m := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Daemon: daemon, Scenario: `{"rules":[
	 {"match":["write it"],"steps":[{"tool":"Bash","input":{"command":"echo ran > ran.txt","description":"Write it"}},{"text":"step done"}]},
	 {"match":["start: step"],"steps":[{"text":"ready"}]}
	]}`})
	th := kit.StartThread(t, app, pr.Id, "start: step")
	kit.WaitFinished(t, app, th.Id, 1)
	if err := os.Remove(daemon); err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "write it"}})
	kit.WaitFinished(t, app, th.Id, 2)
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc.GetStatus() != "failed" {
		t.Errorf("the step: %+v", tc)
	}
	if _, err := os.Stat(filepath.Join(m.State, "work", th.Id, "ran.txt")); err == nil {
		t.Error("the step ran")
	}
}
