//go:build integration

package chat_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"pgregory.net/rapid"

	"example.com/app/project/side/sidetest"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug (2026-12-25): a message stood in the chat and the coordinator never heard it, when the project's side was stopped
// between the two. Property: whatever you say, change, delete or answer, and wherever the side is stopped, what the apps show
// of it was heard by whoever it is for, and what an app sends again after that stands there once.
func TestWhatTheAppsShowOfYouWasHeard(t *testing.T) {
	w := sidetest.New(t)
	w.Worker(t, "m1", "m1")
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		s := &talk{t: t, rt: rt, w: w, project: fmt.Sprintf("p%d", n)}
		s.begin()
		acts := []func() func() error{s.send, s.send, s.reply, s.edit, s.edit, s.delete, s.answer, s.answer, s.confirm, s.pass}
		for range rapid.IntRange(1, 8).Draw(rt, "acts") {
			do := rapid.SampledFrom(acts).Draw(rt, "act")()
			if do == nil {
				continue
			}
			var err error
			stopped := w.Hook.Stop(rapid.IntRange(1, 40).Draw(rt, "stopped at query"), func() { err = do() })
			w.Again(t)
			if s.check(); stopped && err != nil {
				err = do() // the app does it again
			}
			if err != nil && codeOf(err) != "conflict" {
				rt.Fatal(err)
			}
			s.check()
		}
	})
}

// talk is a project whose thread posted in the chat, and what its person does there.
type talk struct {
	t             *testing.T
	rt            *rapid.T
	w             *sidetest.World
	project       string
	thread, post  string
	said, deleted []string // messages in the chat
	n             int
}

func (s *talk) begin() {
	ctx := context.Background()
	set(s.t, s.w, `DELETE FROM projects`)
	s.w.Project(s.t, s.project, s.project)
	s.w.Again(s.t)
	th := thread(s.t, s.w, s.project, "Paint")
	s.thread = th.Id
	ev := s.w.Side.Emit(ctx, eventlog.ChatStream(s.project), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
		Author: "thread", Text: "Red or blue?", Thread: th.Id, ThreadTitle: th.Title,
	}}})
	s.post = ev.Id
}

// words are different each time.
func (s *talk) words() string { s.n++; return fmt.Sprintf("words %d.", s.n) }

func (s *talk) sends(cs *pb.ChatSend) func() error {
	cs.Project, cs.Text, cs.ClientId = s.project, s.words(), fmt.Sprint("c", s.n)
	return func() error {
		id, err := s.w.Side.Coordinator.Send(context.Background(), ada, cs)
		if err == nil {
			s.said = append(s.said, id)
		}
		return err
	}
}

func (s *talk) send() func() error { return s.sends(&pb.ChatSend{}) }

func (s *talk) reply() func() error { return s.sends(&pb.ChatSend{ReplyTo: s.post}) }

func (s *talk) one() string {
	left := slices.DeleteFunc(slices.Clone(s.said), func(id string) bool { return slices.Contains(s.deleted, id) })
	if len(left) == 0 {
		return ""
	}
	return rapid.SampledFrom(left).Draw(s.rt, "message")
}

func (s *talk) edit() func() error {
	id, text := s.one(), s.words()
	if id == "" {
		return nil
	}
	return func() error {
		return s.w.Side.Messages.Edit(context.Background(), "Ada", &pb.MessageEdit{Stream: eventlog.ChatStream(s.project), Message: id, Text: text})
	}
}

func (s *talk) delete() func() error {
	id := s.one()
	if id == "" {
		return nil
	}
	s.deleted = append(s.deleted, id)
	return func() error {
		return s.w.Side.Messages.Delete(context.Background(), "Ada", &pb.MessageDelete{Stream: eventlog.ChatStream(s.project), Message: id})
	}
}

// pass forwards one of your messages to the thread.
func (s *talk) pass() func() error {
	id := s.one()
	if id == "" {
		return nil
	}
	return func() error {
		_, err := s.w.Side.Messages.Forward(context.Background(), "Ada", &pb.MessageForward{Stream: eventlog.ChatStream(s.project), Message: id, Thread: s.thread})
		return err
	}
}

// answer answers a question of the coordinator's or the thread's, or deletes it.
func (s *talk) answer() func() error {
	q := &pb.Question{Project: s.project, From: "coordinator", Text: s.words(), AllowText: true}
	if rapid.Bool().Draw(s.rt, "the thread's") {
		q.From, q.Thread = "agent", s.thread
	}
	if _, err := s.w.Side.Inbox.AskQuestion(context.Background(), q, "", ""); err != nil {
		s.rt.Fatal(err)
	}
	ans := &pb.QuestionAnswer{Id: q.Id, Dismiss: rapid.Bool().Draw(s.rt, "deleted")}
	if !ans.Dismiss {
		ans.Answers = []*pb.QuestionAnswerItem{{Text: "yes"}}
	}
	return func() error { return s.w.Side.Inbox.AnswerQuestion(context.Background(), ada, ans) }
}

// confirm allows a step that the thread's agent waits with, or not.
func (s *talk) confirm() func() error {
	ap := &pb.Approval{Id: ids.New("ap"), Project: s.project, Thread: s.thread, Action: "send", Detail: s.words(), Status: "pending"}
	body, err := protojson.Marshal(ap)
	if err != nil {
		s.rt.Fatal(err)
	}
	if _, err := s.w.Q.CreateApproval(context.Background(), store.CreateApprovalParams{
		ID: ap.Id, ThreadID: pgval.PText(s.thread), ProjectID: pgval.PText(s.project), Body: body, ExpiresAt: pgval.Tsz(time.Now().Add(time.Hour)),
	}); err != nil {
		s.rt.Fatal(err)
	}
	q := &pb.Question{Project: s.project, Thread: s.thread, From: "policy", Items: []*pb.QuestionItem{{Prompt: "Allow it?", Options: []*pb.QuestionOption{{Label: "Allow"}, {Label: "Don't allow"}}}}}
	if _, err := s.w.Side.Inbox.AskQuestion(context.Background(), q, "", ap.Id); err != nil {
		s.rt.Fatal(err)
	}
	ans := &pb.QuestionAnswer{Id: q.Id, Dismiss: rapid.Bool().Draw(s.rt, "deleted")}
	if !ans.Dismiss {
		ans.Answers = []*pb.QuestionAnswerItem{{Chosen: []int32{rapid.Int32Range(0, 1).Draw(s.rt, "answer")}}}
	}
	return func() error { return s.w.Side.Inbox.AnswerQuestion(context.Background(), ada, ans) }
}

// check is what is so at any time.
func (s *talk) check() {
	wakes, mail := wakesOf(s.t, s.w, s.project), mailOf(s.t, s.w, s.thread)
	woken := func(kind, id, words string) (n int) {
		for _, w := range wakes {
			if w.Kind == kind && strings.Contains(w.Envelope, id) && strings.Contains(w.Envelope, words) {
				n++
			}
		}
		return n
	}
	told := func(words string) (n int) {
		for _, m := range mail {
			if strings.Contains(m, words) {
				n++
			}
		}
		return n
	}
	shown := 0
	for _, ev := range eventlog.Fold(s.w.Events(s.t, eventlog.ChatStream(s.project))) {
		m := ev.GetChatMessage()
		if m.GetAuthor() != "human" {
			continue
		}
		shown++
		if n := woken("chat.message", ev.Id, ""); n != 1 {
			s.rt.Fatalf("the chat shows %v, and the coordinator heard it %d times", ev, n)
		}
		switch mk := m.GetMarks(); {
		case mk.GetDeleted():
			if woken("message.deleted", ev.Id, "") == 0 {
				s.rt.Fatalf("the coordinator does not know that %v is deleted", ev)
			}
		case mk.GetEditedMs() > 0:
			if woken("message.edited", ev.Id, m.Text) == 0 {
				s.rt.Fatalf("the coordinator does not know that you changed %v", ev)
			}
		}
	}
	if n := woken("chat.message", "", ""); n != shown {
		s.rt.Fatalf("the coordinator heard %d messages, the chat has %d", n, shown)
	}
	for _, ev := range eventlog.Fold(s.w.Events(s.t, eventlog.ThreadStream(s.thread))) {
		switch m := ev.GetUserMessage(); {
		case m.GetMarks().GetForwardedFrom() == "":
		case m.Marks.Deleted:
			if told("deleted message "+m.Marks.ForwardedFrom) == 0 {
				s.rt.Fatalf("the thread's agent does not know that %v is deleted", ev)
			}
		case told(m.Text) == 0:
			s.rt.Fatalf("the thread shows %v, and its agent did not hear it", ev)
		}
	}
	qs, err := s.w.Q.QuestionsOfProject(context.Background(), s.project)
	if err != nil {
		s.rt.Fatal(err)
	}
	for _, q := range qs {
		if q.ApprovalID.Valid {
			step, err := s.w.Q.GetApproval(context.Background(), q.ApprovalID.String)
			if err != nil || (step.Status == "pending") != (q.State == "open") {
				s.rt.Fatalf("question %s is %s, and the step that waits for it %s: %v", q.ID, q.State, step.Status, err)
			}
			continue
		}
		heard, want := woken("decision.answered", q.ID, ""), 0
		if q.State != "open" {
			want = 1
		}
		if q.ThreadID.String != "" {
			heard = 0 // its words say which one it is
			for _, m := range mail {
				if strings.Contains(m, "question") {
					heard++
				}
			}
			want = 0
			for _, o := range qs {
				if o.ThreadID.String != "" && !o.ApprovalID.Valid && o.State != "open" {
					want++
				}
			}
		}
		if heard != want {
			s.rt.Fatalf("question %s is %s, and %d heard of it, not %d", q.ID, q.State, heard, want)
		}
	}
}

// mailOf is what waits for a thread's agent, which nobody has here.
func mailOf(t *testing.T, w *sidetest.World, thread string) (texts []string) {
	t.Helper()
	ms, err := w.Q.ListMail(context.Background(), thread)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		i := &pb.AgentItem{}
		if err := protojson.Unmarshal(m.Item, i); err != nil {
			t.Fatal(err)
		}
		texts = append(texts, i.Text)
	}
	return texts
}

// Bug (the iPhone's Outbox, 2026-12-15): a send whose answer was lost was retried and the chat showed the message
// twice. Property: whatever ids, overlaps, lost lines and restarts, an id is posted once, and every send of it that answers
// without an error answers that one message.
func TestAnAppsIDPostsOnce(t *testing.T) {
	w := sidetest.New(t)
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		project := fmt.Sprintf("p%d", n)
		w.Project(t, project, project)
		answered := map[string]string{}
		for range rapid.IntRange(1, 3).Draw(rt, "rounds") {
			w.Again(t)
			var mu sync.Mutex
			var wg sync.WaitGroup
			for _, id := range rapid.SliceOfN(rapid.SampledFrom([]string{"a", "b"}), 1, 6).Draw(rt, "sends") {
				ctx, cancel := context.WithCancel(context.Background())
				if rapid.IntRange(0, 3).Draw(rt, "the line is lost") == 0 {
					cancel()
				}
				wg.Go(func() {
					defer cancel()
					got, err := w.Side.Coordinator.Send(ctx, ada, &pb.ChatSend{Project: project, Text: "Hello from " + id, ClientId: id})
					mu.Lock()
					defer mu.Unlock()
					if was := answered[id]; err == nil && was != "" && was != got {
						t.Errorf("a send of %s answered %s, and an earlier one %s", id, got, was)
					}
					if err == nil {
						answered[id] = got
					}
				})
			}
			wg.Wait()
		}
		posted := map[string]string{}
		for _, ev := range w.Events(t, eventlog.ChatStream(project)) {
			id, _ := strings.CutPrefix(ev.GetChatMessage().GetText(), "Hello from ")
			if posted[id] != "" {
				rt.Fatalf("%s is posted twice", id)
			}
			posted[id] = ev.Id
		}
		for id, got := range answered {
			if posted[id] != got {
				rt.Fatalf("a send of %s answered %s, posted is %q", id, got, posted[id])
			}
		}
		if n := len(wakesOf(t, w, project)); n != len(posted) {
			rt.Fatalf("%d messages, and the coordinator heard %d", len(posted), n)
		}
	})
}
