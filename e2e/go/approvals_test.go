package e2e

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const coordStart = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["thread."],"steps":[{"text":"noted"}]},
 {"match":["approval."],"steps":[{"text":"noted"}]}
]}`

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

func startThread(t *testing.T, app *stack.App, project, text string) *pb.Thread {
	t.Helper()
	seen := map[string]bool{}
	for _, ev := range app.Events("chat:" + project) {
		if s := ev.GetThreadStarted(); s != nil {
			seen[s.Thread.Id] = true
		}
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: project, Text: text}})
	ev := app.Wait("chat:"+project, 30*time.Second, "thread for "+text, func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Title == text && !seen[s.Thread.Id]
	})
	th := ev.GetThreadStarted().Thread
	app.Subscribe("thread:" + th.Id)
	return th
}

func toolBy(app *stack.App, thread, native string) *pb.ToolCall {
	var last *pb.ToolCall
	for _, ev := range app.Events("thread:" + thread) {
		if tc := ev.GetToolCall(); tc != nil && tc.Tool.GetNative() == native {
			last = tc
		}
	}
	return last
}

// Risky steps wait in the Inbox; the thread shows it needs you; allow, deny and "always allow" all reach the worker.
func TestApprovalsInTheInbox(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Ops"}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat, "fleet", "inbox")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: workerApprovals})

	// 1. Push asks; you allow once.
	th := startThread(t, app, pr.Id, "start: push")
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
	if tc := toolBy(app, th.Id, "Bash"); tc.Status != "completed" || !strings.Contains(tc.Output, "pushed") {
		t.Fatalf("push ran: %+v", tc)
	}
	if _, err := app.Try(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "deny"}}); err == nil {
		t.Fatal("decided twice")
	}

	// 2. Push again; you deny; the worker gets the reason as a failed tool.
	th2 := startThread(t, app, pr.Id, "start: push")
	req2 := app.Wait("inbox", 30*time.Second, "second push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th2.Id
	}).GetApprovalRequested().Approval
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req2.Id, Decision: "deny", Scope: "once"}})
	app.Wait("thread:"+req2.Thread, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if tc := toolBy(app, req2.Thread, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "Denied in the Inbox") {
		t.Fatalf("denied push: %+v", tc)
	}

	// 3. Always allow saves a rule: the next identical push runs without asking.
	th3 := startThread(t, app, pr.Id, "start: push")
	req3 := app.Wait("inbox", 30*time.Second, "third push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th3.Id
	}).GetApprovalRequested().Approval
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req3.Id, Decision: "allow", Scope: "always"}})
	app.Wait("thread:"+th3.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	th4 := startThread(t, app, pr.Id, "start: push")
	app.Wait("thread:"+th4.Id, 30*time.Second, "thread done without asking", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th4.Id {
			t.Fatal("asked again after always allow")
		}
	}
	if tc := toolBy(app, th4.Id, "Bash"); tc.Status != "completed" {
		t.Fatalf("always-allowed push: %+v", tc)
	}

	// 4. Destructive commands never reach the Inbox.
	th5 := startThread(t, app, pr.Id, "start: wipe")
	app.Wait("thread:"+th5.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if tc := toolBy(app, th5.Id, "Bash"); tc.Status != "failed" || !strings.Contains(tc.Output, "never allowed") {
		t.Fatalf("wipe: %+v", tc)
	}
	// 5. Writing outside the thread's folder asks.
	th6 := startThread(t, app, pr.Id, "start: outside")
	out := app.Wait("inbox", 30*time.Second, "outside write approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th6.Id
	}).GetApprovalRequested().Approval
	if out.Action != "file_write" || out.Detail != "/tmp/outside-e2e.txt" {
		t.Fatalf("outside write card %+v", out)
	}
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: out.Id, Decision: "deny"}})
	app.Wait("thread:"+th6.Id, 30*time.Second, "thread done", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if !strings.Contains(m.Calls(), `"decision":"deny","kind":"hook"`) {
		t.Fatal("hook decisions not recorded by the harness")
	}
	if n := len(app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals()); n != 0 {
		t.Fatalf("%d approvals still pending", n)
	}
}
