//go:build integration

package inbox

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/app/project/policy"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func colour() []*pb.QuestionItem {
	return []*pb.QuestionItem{{Prompt: "Which colour?", Options: []*pb.QuestionOption{{Label: "Red"}, {Label: "Blue"}}}}
}

func TestAskQuestionTwiceWithOneIdIsRefused(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	if _, err := k.s.AskQuestion(ctx, &pb.Question{Id: "q_1", Project: "p1", From: "coordinator", Text: "Why?"}, "", ""); err != nil {
		t.Fatal(err)
	}
	if q, err := k.s.AskQuestion(ctx, &pb.Question{Id: "q_1", Project: "p1", From: "coordinator", Text: "Again?"}, "", ""); err == nil {
		t.Errorf("a second question with the same id was stored: %v", q)
	}
	if _, q := k.question(t, "q_1"); q.Text != "Why?" {
		t.Errorf("the first question was overwritten: %v", q)
	}
}

func TestAnswerQuestionRefusals(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	q, err := k.s.AskQuestion(ctx, &pb.Question{Project: "p1", Thread: "thr_1", From: "agent", Items: colour()}, "run_1", "")
	if err != nil {
		t.Fatal(err)
	}
	wantCode(t, k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: "q_none", Answers: []*pb.QuestionAnswerItem{answer("", 0)}}), "not_found")
	for _, bad := range [][]*pb.QuestionAnswerItem{nil, {answer("", 5)}, {answer("words", 0)}, {answer("", 0), answer("", 1)}} {
		wantCode(t, k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, Answers: bad}), "bad_request")
	}
	if row, _ := k.question(t, q.Id); row.State != "open" || row.AnsweredAt.Valid {
		t.Errorf("a refused answer changed the question: %+v", row)
	}
	if len(k.h.called("deliver")) != 0 {
		t.Errorf("a refused answer reached the thread")
	}
}

func TestAnswerQuestionTheFirstAnswerWinsAndReachesTheThread(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	q, err := k.s.AskQuestion(ctx, &pb.Question{Project: "p1", Thread: "thr_1", From: "agent", Items: colour()}, "run_1", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, From: "telepathy", Answers: []*pb.QuestionAnswerItem{answer("", 1)}}); err != nil {
		t.Fatal(err)
	}
	row, got := k.question(t, q.Id)
	if row.State != "answered" || !row.AnsweredAt.Valid || got.AnsweredBy != "Ada" || got.AnsweredFrom != "inbox" || got.Answers[0].Chosen[0] != 1 {
		t.Errorf("answered question = %+v %v", row, got)
	}
	d := k.h.called("deliver")
	if len(d) != 1 || d[0].a != "thr_1" || d[0].c != "human" || d[0].b != "The person answered your question:\n\"Which colour?\": Blue" {
		t.Errorf("delivered = %+v", d)
	}
	if evs := k.h.on(eventlog.ThreadStream("thr_1")); len(evs) != 2 || evs[1].Kind != "question.answered" {
		t.Errorf("thread events = %v", evs)
	}
	err = k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, Answers: []*pb.QuestionAnswerItem{answer("", 0)}})
	wantCode(t, err, "conflict")
	if _, got := k.question(t, q.Id); got.Answers[0].Chosen[0] != 1 {
		t.Errorf("a second answer replaced the first")
	}
	if open, _ := k.s.OpenQuestions(ctx); len(open) != 0 {
		t.Errorf("an answered question is still open")
	}
}

func TestAnsweringAConfirmationDecidesItsApproval(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		chosen int32
		text   string
		status string
		dec    string
	}{
		{"Allow", 0, "", "allowed", "allow"},
		{"Don't allow", 1, "use the staging tag", "denied", "deny"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			k := newStack(t, Config{})
			ctx := context.Background()
			ch := k.askAsync(&pb.Approval{Action: "shell", Detail: "npm publish"})
			ap := k.pending(t)[0]
			eventually(t, "the confirmation question", func() bool { _, err := k.q.GetQuestion(ctx, ap.Question); return err == nil })
			if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: ap.Question, From: "chat", Answers: []*pb.QuestionAnswerItem{answer(c.text, c.chosen)}}); err != nil {
				t.Fatal(err)
			}
			if d := decision(t, ch); d.Decision != c.dec {
				t.Errorf("the run was told %v, want %s", d, c.dec)
			}
			if got := k.approval(t, ap.Id).Status; got != c.status {
				t.Errorf("approval is %s, want %s", got, c.status)
			}
			d := k.h.called("deliver")
			if c.text == "" && len(d) != 0 {
				t.Errorf("an answer with no words was delivered: %+v", d)
			}
			if c.text != "" && (len(d) != 1 || d[0].b != "About npm publish: "+c.text) {
				t.Errorf("your words did not reach the thread: %+v", d)
			}
		})
	}
}

func TestAskUserReturnsAQuickAnswer(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	type result struct {
		out string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := k.s.AskUser(ctx, k.run, k.th, "c1", map[string]any{"questions": []any{map[string]any{"question": "Which colour?", "options": []any{"Red", "Blue"}}}, "allow_text": false})
		ch <- result{out, err}
	}()
	var open []*pb.Question
	eventually(t, "the question", func() bool { open, _ = k.s.OpenQuestions(ctx); return len(open) == 1 })
	if open[0].AllowText || open[0].From != "agent" || open[0].Thread != "thr_1" {
		t.Errorf("question = %v", open[0])
	}
	eventually(t, "the coordinator's wake", func() bool { return len(k.h.called("wake")) == 1 })
	if w := k.h.called("wake")[0]; w.b != "question" || !strings.Contains(w.c, "Which colour? (Red / Blue)") {
		t.Errorf("wake = %+v", w)
	}
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: open[0].Id, Answers: []*pb.QuestionAnswerItem{answer("", 1)}}); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-ch:
		if r.err != nil || r.out != `{"answers":[{"chosen":["Blue"],"question":"Which colour?","text":""}]}` {
			t.Errorf("ask_user = %s, %v", r.out, r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ask_user did not return")
	}
	if len(k.h.called("deliver")) != 0 {
		t.Errorf("an answer the call returned was also delivered as a message")
	}
}

func TestRuleListShowsSavedRulesThatHaveNotExpired(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	if got := k.s.RuleList(ctx); len(got) != 0 {
		t.Errorf("rules with nothing saved = %v", got)
	}
	now := time.Now().UnixMilli()
	saved, _ := json.Marshal([]policy.Rule{
		{ID: "rule_live", Effect: policy.Allow, Cmd: "make *", Project: "p1", Action: []string{"shell"}, Harness: []string{"claude"}, CreatedBy: "Ada", CreatedMs: 5},
		{ID: "rule_old", Effect: policy.Allow, Cmd: "go *", ExpiresMs: now - 1000},
		{ID: "rule_later", Effect: policy.Allow, Cmd: "ls", ExpiresMs: now + 3600_000},
	})
	if err := k.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: saved}); err != nil {
		t.Fatal(err)
	}
	got := k.s.RuleList(ctx)
	if len(got) != 2 || got[0].Id != "rule_live" || got[1].Id != "rule_later" {
		t.Fatalf("rules = %v, want the live two", got)
	}
	if r := got[0]; r.Pattern != "make *" || r.Project != "p1" || r.Action != "shell" || r.Harness != "claude" || r.CreatedBy != "Ada" || r.CreatedMs != 5 {
		t.Errorf("rule = %v", r)
	}
}

func TestDeleteRuleRemovesOnlyThatRule(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	wantCode(t, k.s.DeleteRule(ctx, ada, "rule_a"), "not_found")
	saved, _ := json.Marshal([]policy.Rule{{ID: "rule_a", Effect: policy.Allow, Cmd: "a"}, {ID: "rule_b", Effect: policy.Allow, Cmd: "b"}})
	if err := k.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: saved}); err != nil {
		t.Fatal(err)
	}
	wantCode(t, k.s.DeleteRule(ctx, ada, "rule_c"), "not_found")
	if err := k.s.DeleteRule(ctx, ada, "rule_a"); err != nil {
		t.Fatal(err)
	}
	if got := k.s.RuleList(ctx); len(got) != 1 || got[0].Id != "rule_b" {
		t.Errorf("rules after the delete = %v", got)
	}
	if a := k.h.called("audit"); len(a) != 1 || a[0].a != "u1" || a[0].b != "rule.delete" {
		t.Errorf("audit = %+v", a)
	}
}

func TestAgainPutsEveryItemOfAProjectOnTheInboxAsItStands(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	far := time.Now().Add(time.Hour)
	k.card(t, &pb.Approval{Id: "ap_open", Project: "p1", Action: "shell", Detail: "a"}, "x|1", far)
	k.card(t, &pb.Approval{Id: "ap_done", Project: "p1", Action: "shell", Detail: "b"}, "x|2", far)
	k.card(t, &pb.Approval{Id: "ap_else", Project: "p2", Action: "shell", Detail: "c"}, "x|3", far)
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_done", Decision: "deny"}); err != nil {
		t.Fatal(err)
	}
	open, _ := k.s.AskQuestion(ctx, &pb.Question{Project: "p1", From: "coordinator", Text: "Why?"}, "", "")
	done, _ := k.s.AskQuestion(ctx, &pb.Question{Project: "p1", From: "coordinator", Text: "When?"}, "", "")
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: done.Id, Answers: []*pb.QuestionAnswerItem{answer("now")}}); err != nil {
		t.Fatal(err)
	}
	before := len(k.h.on(eventlog.InboxStream))
	k.s.Again(ctx, "p1")
	got := map[string]string{}
	for _, ev := range k.h.on(eventlog.InboxStream)[before:] {
		got[ev.Id] = ev.Kind
	}
	want := map[string]string{
		"ap:ap_open": "approval.requested", "ap:ap_done": "approval.resolved", "q:" + open.Id: "question.asked", "q:" + done.Id: "question.answered",
	}
	if len(got) != len(want) {
		t.Errorf("told again = %v, want %v", got, want)
	}
	for id, kind := range want {
		if got[id] != kind {
			t.Errorf("%s told as %q, want %q", id, got[id], kind)
		}
	}
}
