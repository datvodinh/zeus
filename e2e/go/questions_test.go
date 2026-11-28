package e2e

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const askQuestion = `{"question":"Which currency for the corrected invoices?","header":"Currency","recommended":0,
 "options":[{"label":"EUR","detail":"What the contracts say."},{"label":"USD","detail":"Keep what was billed."},{"label":"Ask each customer","detail":"Hold the refunds."}]}`

var workerQuestions = `{"rules":[
 {"match":["start: quick"],"steps":[
   {"mcp":"ask_user","args":{"questions":[` + askQuestion + `]}},
   {"text":"Going on with the answer."}]},
 {"match":["answered your question"],"steps":[{"text":"Thanks, carrying on with the answer."}]},
 {"match":["start: slow"],"steps":[
   {"mcp":"ask_user","args":{"questions":[` + askQuestion + `,{"question":"Notify customers?","options":["Yes","No"]}]}},
   {"text":"Asked; the rest waits on the answer."}]},
 {"match":["start: report"],"steps":[
   {"mcp":"message_coordinator","args":{"text":"Three invoices were billed in USD."}},
   {"text":"Reported."}]},
 {"match":["start: push"],"steps":[
   {"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Publish the fix"}},
   {"text":"push step done"}]}
]}`

const coordQuestions = `{"rules":[
 {"match":["chat.message","pick a plan"],"steps":[
   {"mcp":"request_decision","args":{"question":"Which plan?","options":["Small","Large"],"recommended":1}}]},
 {"match":["decision.answered"],"steps":[{"mcp":"post_message","args":{"text":"Noted: {{env.text}}"}}]},
 {"match":["chat.message","tag it"],"steps":[
   {"mcp":"start_thread","args":{"title":"start: report","goal":"start: report","needs":{"kind":"code"}}},
   {"mcp":"post_message","args":{"text":"Started [the report](thread:{{last.thread}}) and [a ghost](thread:th_nope)."}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

func questionIn(app *stack.App, stream string, f func(*pb.Question) bool) *pb.Question {
	var got *pb.Question
	for _, ev := range app.Events(stream) {
		if q := ev.GetQuestion(); q != nil && f(q) {
			got = q
		}
	}
	return got
}

func waitQuestion(t *testing.T, app *stack.App, stream, what string, f func(*pb.Question) bool) *pb.Question {
	t.Helper()
	var q *pb.Question
	stack.Eventually(t, 30*time.Second, what, func() bool {
		q = questionIn(app, stream, f)
		return q != nil
	})
	return q
}

func answer(app *stack.App, id, from string, answers ...*pb.QuestionAnswerItem) error {
	_, err := app.Try(&pb.Request_QuestionAnswer{QuestionAnswer: &pb.QuestionAnswer{Id: id, Answers: answers, From: from}})
	return err
}

// An agent's question is one item in the chat, its thread and the Inbox; a quick answer from the chat goes straight
// back to the waiting ask_user call, and every copy folds. A question nobody answers in time lets the agent go on, the
// thread needs you once its turn ends, and the later answer (from the Inbox, two questions at once) reaches the thread
// as your message. The coordinator's request_decision is the same panel, and a step on the short list is a
// confirmation with Allow and Don't allow.
func TestQuestionsInChatThreadAndInbox(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_QUESTION_WAIT=4s"}})
	_, app := b.Owner()
	pr := newProject(t, app, "Billing")
	chat := "chat:" + pr.Id
	b.StartCoordinator(coordQuestions)
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerQuestions})

	// 1. A quick answer from the chat.
	th := startThread(t, app, pr.Id, "start: quick")
	app.Subscribe("thread:" + th.Id)
	q := waitQuestion(t, app, "inbox", "question in the Inbox", func(q *pb.Question) bool { return q.Thread == th.Id && q.State == "open" })
	if q.From != "agent" || q.ProjectName != "Billing" || q.ThreadTitle != "start: quick" || len(q.Items) != 1 || !q.AllowText ||
		q.Items[0].Header != "Currency" || q.Items[0].Recommended != 0 || len(q.Items[0].Options) != 3 || q.Items[0].Options[0].Detail != "What the contracts say." {
		t.Fatalf("question %+v", q)
	}
	// The Inbox copy is emitted first; the chat and thread copies follow on their own streams.
	for _, stream := range []string{chat, "thread:" + th.Id} {
		stack.Eventually(t, 30*time.Second, "copy in "+stream, func() bool {
			return questionIn(app, stream, func(x *pb.Question) bool { return x.Id == q.Id }) != nil
		})
	}
	// A thread that waits on you is not working: the project's row shows no working dot.
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == pr.Id && p.ActiveThreads != 0 {
			t.Fatalf("a thread that asks counts as working: %d", p.ActiveThreads)
		}
	}
	if err := answer(app, q.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{5}}); err == nil {
		t.Fatal("answered with an option that does not exist")
	}
	if err := answer(app, q.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	if err := answer(app, q.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{1}}); err == nil {
		t.Fatal("answered twice")
	}
	for _, stream := range []string{"inbox", chat, "thread:" + th.Id} {
		waitQuestion(t, app, stream, "folded in "+stream, func(x *pb.Question) bool {
			return x.Id == q.Id && x.State == "answered" && x.AnsweredFrom == "chat" && x.AnsweredBy != ""
		})
	}
	waitFinished(t, app, th.Id, 1)
	if !strings.Contains(box.Calls(), `"disallowed":"AskUserQuestion"`) {
		t.Fatal("Claude Code's own ask tool is still on; workers ask through ask_user")
	}
	res := mcpResults(t, box.Calls(), "ask_user")
	if len(res) != 1 || !strings.Contains(res[0]["raw"].(string), `"chosen":["EUR"]`) {
		t.Fatalf("ask_user result %v", res)
	}

	// 2. No answer in time: the agent goes on, the thread needs you, the Inbox answer arrives as your message.
	slow := startThread(t, app, pr.Id, "start: slow")
	sq := waitQuestion(t, app, "inbox", "slow question", func(q *pb.Question) bool { return q.Thread == slow.Id })
	waitState(t, app, pr.Id, slow.Id, "needs_you")
	if res := mcpResults(t, box.Calls(), "ask_user"); len(res) != 2 || res[1]["pending"] != true {
		t.Fatalf("pending ask_user %v", res)
	}
	if open := app.Do(&pb.Request_QuestionList{QuestionList: &pb.QuestionList{}}).GetQuestions().GetQuestions(); len(open) != 1 || open[0].Id != sq.Id {
		t.Fatalf("open questions %+v", open)
	}
	if err := answer(app, sq.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{2}, Text: "Start with the biggest one"}, &pb.QuestionAnswerItem{Chosen: []int32{1}}); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 30*time.Second, "the answer reached the thread", func() bool {
		txt := app.Text("thread:" + slow.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Thanks, carrying on with the answer."
	})
	if !strings.Contains(box.Calls(), `Ask each customer (Start with the biggest one)`) || !strings.Contains(box.Calls(), `\"Notify customers?\": No`) {
		t.Fatal("the answer the agent got does not say what was chosen")
	}

	// 3. The coordinator's decision is the same panel, in the chat and the Inbox; the answer wakes it.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "pick a plan"}})
	dq := waitQuestion(t, app, "inbox", "decision", func(q *pb.Question) bool { return q.From == "coordinator" })
	if dq.Items[0].Prompt != "Which plan?" || dq.Items[0].Recommended != 1 {
		t.Fatalf("decision %+v", dq)
	}
	stack.Eventually(t, 10*time.Second, "the decision in the chat too", func() bool {
		return questionIn(app, chat, func(x *pb.Question) bool { return x.Id == dq.Id }) != nil
	})
	if err := answer(app, dq.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{1}}); err != nil {
		t.Fatal(err)
	}
	chatSays(t, app, pr.Id, `Noted: Answered: "Which plan?": Large`)

	// 4. A push to main is a confirmation: Allow and Don't allow, with the exact command; allowing runs it.
	push := startThread(t, app, pr.Id, "start: push")
	cq := waitQuestion(t, app, "inbox", "confirmation", func(q *pb.Question) bool { return q.Thread == push.Id && q.From == "policy" })
	if cq.Action != "push" || !strings.Contains(cq.Detail, "git push origin main") || len(cq.Items[0].Options) != 2 || cq.Items[0].Options[0].Label != "Allow" || cq.Items[0].Recommended != -1 {
		t.Fatalf("confirmation %+v", cq)
	}
	if err := answer(app, cq.Id, "thread", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, push.Id, 1)
	if tc := toolBy(app, push.Id, "Bash"); tc.Status != "completed" || !strings.Contains(tc.Output, "pushed") {
		t.Fatalf("confirmed push %+v", tc)
	}
	if aps := app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals(); len(aps) != 0 {
		t.Fatalf("the approval behind the confirmation is still pending: %+v", aps)
	}

	// 5. Resolving a thread closes its open questions.
	again := startThread(t, app, pr.Id, "start: slow")
	oq := waitQuestion(t, app, "inbox", "another question", func(q *pb.Question) bool { return q.Thread == again.Id })
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: again.Id, Action: "resolve"}})
	waitQuestion(t, app, "inbox", "closed on resolve", func(q *pb.Question) bool { return q.Id == oq.Id && q.State == "closed" })
}

// The coordinator names threads inline as links: the broker keeps the project's own threads (with their current
// titles) and lists them in thread_refs, and turns an unknown link into plain text. A thread's report reads in the
// chat under its own name.
func TestInlineThreadTags(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Billing")
	b.StartCoordinator(coordQuestions)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerQuestions})

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "tag it"}})
	m := chatSays(t, app, pr.Id, "Started [")
	var id string
	for _, ev := range app.Events("chat:" + pr.Id) {
		if s := ev.GetThreadStarted(); s != nil {
			id = s.Thread.Id
		}
	}
	if want := "Started [start: report](thread:" + id + ") and a ghost."; m.Text != want || len(m.ThreadRefs) != 1 || m.ThreadRefs[0] != id {
		t.Fatalf("tagged message %q %v, want %q", m.Text, m.ThreadRefs, want)
	}
	post := app.Wait("chat:"+pr.Id, 30*time.Second, "thread post", func(ev *pb.StreamEvent) bool {
		c := ev.GetChatMessage()
		return c != nil && c.Thread == id
	}).GetChatMessage()
	if post.Author != "thread" || post.ThreadTitle != "start: report" || post.Text != "Three invoices were billed in USD." {
		t.Fatalf("thread post %+v", post)
	}
}
