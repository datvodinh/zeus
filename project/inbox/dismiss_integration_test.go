//go:build integration

package inbox

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestDeletingAQuestionClosesItEverywhereAndTellsTheThread(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	q, err := k.s.AskQuestion(ctx, &pb.Question{Project: "p1", Thread: "thr_1", From: "agent", Items: colour()}, "run_1", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, From: "inbox", Dismiss: true}); err != nil {
		t.Fatal(err)
	}
	row, got := k.question(t, q.Id)
	if row.State != "closed" || got.State != "closed" || got.AnsweredBy != "Ada" || got.AnsweredFrom != "inbox" || len(got.Answers) != 0 {
		t.Errorf("deleted question = %+v %v", row, got)
	}
	for _, s := range []string{eventlog.InboxStream, eventlog.ChatStream("p1"), eventlog.ThreadStream("thr_1")} {
		if evs := k.h.on(s); len(evs) != 2 || evs[1].Kind != "question.answered" || evs[1].GetQuestion().State != "closed" {
			t.Errorf("%s events = %v", s, evs)
		}
	}
	if d := k.h.called("deliver"); len(d) != 1 || d[0].a != "thr_1" || d[0].c != "human" || d[0].b != dismissedNote {
		t.Errorf("delivered = %+v", d)
	}
	if open, _ := k.s.OpenQuestions(ctx); len(open) != 0 {
		t.Errorf("a deleted question is still open")
	}
	err = k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, Answers: []*pb.QuestionAnswerItem{answer("", 0)}})
	wantCode(t, err, "conflict")
	err = k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, Dismiss: true})
	wantCode(t, err, "conflict")
}

func TestDeletingAQuestionNobodyHasIsNotFound(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	err := k.s.AnswerQuestion(context.Background(), ada, &pb.QuestionAnswer{Id: "q_nobody", Dismiss: true})
	wantCode(t, err, "not_found")
}

func TestDeletingTheCoordinatorsQuestionWakesIt(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	q, err := k.s.AskQuestion(ctx, &pb.Question{Project: "p1", From: "coordinator", Text: "Ship today?"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: q.Id, Dismiss: true}); err != nil {
		t.Fatal(err)
	}
	w := k.h.called("wake")
	if len(w) != 1 || w[0].a != "p1" || w[0].b != "decision.answered" {
		t.Fatalf("wakes = %+v", w)
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(w[0].c), &env); err != nil {
		t.Fatal(err)
	}
	if env["id"] != q.Id || env["trust"] != "principal" || !strings.HasPrefix(env["text"], "Deleted without an answer") {
		t.Errorf("envelope = %v", env)
	}
	if len(k.h.called("deliver")) != 0 {
		t.Errorf("the coordinator's deleted question was also sent to a thread")
	}
}

func TestDeletingAConfirmationDeniesItsStep(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{})
	ctx := context.Background()
	ch := k.askAsync(&pb.Approval{Action: "shell", Detail: "npm publish"})
	ap := k.pending(t)[0]
	eventually(t, "the confirmation question", func() bool { _, err := k.q.GetQuestion(ctx, ap.Question); return err == nil })
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: ap.Question, From: "inbox", Dismiss: true}); err != nil {
		t.Fatal(err)
	}
	if d := decision(t, ch); d.Decision != "deny" {
		t.Errorf("the run was told %v, want deny", d)
	}
	if got := k.approval(t, ap.Id).Status; got != "denied" {
		t.Errorf("approval is %s, want denied", got)
	}
	if row, _ := k.question(t, ap.Question); row.State != "closed" {
		t.Errorf("the confirmation is %s, want closed", row.State)
	}
}

func TestAskUserHearsADeletedQuestionAtOnce(t *testing.T) {
	t.Parallel()
	k := newStack(t, "dev", false, Config{QuestionWait: time.Minute})
	ctx := context.Background()
	type result struct {
		out string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := k.s.AskUser(ctx, k.run, k.th, map[string]any{"questions": []any{map[string]any{"question": "Which colour?", "options": []any{"Red", "Blue"}}}})
		ch <- result{out, err}
	}()
	var open []*pb.Question
	eventually(t, "the question", func() bool { open, _ = k.s.OpenQuestions(ctx); return len(open) == 1 })
	if err := k.s.AnswerQuestion(ctx, ada, &pb.QuestionAnswer{Id: open[0].Id, Dismiss: true}); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-ch:
		var got struct {
			Dismissed bool   `json:"dismissed"`
			Note      string `json:"note"`
		}
		if r.err != nil || json.Unmarshal([]byte(r.out), &got) != nil || !got.Dismissed || got.Note != dismissedNote {
			t.Errorf("ask_user = %s, %v", r.out, r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ask_user did not return")
	}
	if len(k.h.called("deliver")) != 0 {
		t.Errorf("a deletion the call returned was also delivered as a message")
	}
}
