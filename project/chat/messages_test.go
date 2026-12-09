package chat

import (
	"context"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func chatEv(m *pb.ChatMessage) *pb.StreamEvent {
	return &pb.StreamEvent{Id: "m1", Body: &pb.StreamEvent_ChatMessage{ChatMessage: m}}
}

func userEv(m *pb.UserMessage) *pb.StreamEvent {
	return &pb.StreamEvent{Id: "m1", Body: &pb.StreamEvent_UserMessage{UserMessage: m}}
}

func agentEv(m *pb.AgentMessage) *pb.StreamEvent {
	return &pb.StreamEvent{Id: "m1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: m}}
}

func TestMarksOfGivesEveryMessageKindItsMarks(t *testing.T) {
	t.Parallel()
	for name, ev := range map[string]*pb.StreamEvent{
		"chat": chatEv(&pb.ChatMessage{}), "user": userEv(&pb.UserMessage{}), "agent": agentEv(&pb.AgentMessage{}),
	} {
		mk := marksOf(ev)
		if mk == nil {
			t.Fatalf("%s: no marks", name)
		}
		mk.Deleted = true
		if !marksOf(ev).Deleted {
			t.Errorf("%s: a change to the marks did not stay on the message", name)
		}
	}
}

func TestMarksOfKeepsExistingMarks(t *testing.T) {
	t.Parallel()
	ev := chatEv(&pb.ChatMessage{Marks: &pb.MessageMarks{EditedMs: 7}})
	if got := marksOf(ev).EditedMs; got != 7 {
		t.Fatalf("EditedMs = %d, want 7", got)
	}
}

func TestMarksOfIsNilForWhatIsNotAMessage(t *testing.T) {
	t.Parallel()
	for _, ev := range []*pb.StreamEvent{
		{},
		{Body: &pb.StreamEvent_Relay{Relay: &pb.Relay{Text: "x"}}},
		{Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: "x"}}},
	} {
		if mk := marksOf(ev); mk != nil {
			t.Errorf("%T has marks", ev.Body)
		}
		if got := MarksLine(ev); got != "" {
			t.Errorf("%T: MarksLine = %q", ev.Body, got)
		}
		if got := saidOf(ev); got != (said{}) {
			t.Errorf("%T: saidOf = %+v", ev.Body, got)
		}
	}
}

func TestSaidOfNamesTheAuthor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		ev   *pb.StreamEvent
		want said
	}{
		{"person in chat", chatEv(&pb.ChatMessage{Author: "human", AuthorName: "Ada", Text: "hi"}), said{"hi", "human", "Ada", ""}},
		{"coordinator", chatEv(&pb.ChatMessage{Author: "coordinator", AuthorName: "x", Text: "hi"}), said{"hi", "coordinator", "Coordinator", ""}},
		{"thread post", chatEv(&pb.ChatMessage{Author: "thread", AuthorName: "x", ThreadTitle: "Fix login", Thread: "t1", Text: "done"}), said{"done", "thread", "Fix login", "t1"}},
		{"peer", chatEv(&pb.ChatMessage{Author: "peer", AuthorName: "Other", Text: "hi"}), said{"hi", "peer", "Other", ""}},
		{"person in thread", userEv(&pb.UserMessage{Text: "go", AuthorName: "Ada"}), said{"go", "human", "Ada", ""}},
		{"coordinator in thread", userEv(&pb.UserMessage{Text: "go", Author: "coordinator", AuthorName: "Coordinator"}), said{"go", "coordinator", "Coordinator", ""}},
		{"agent", agentEv(&pb.AgentMessage{Text: "ok"}), said{"ok", "agent", "", ""}},
	}
	for _, c := range cases {
		if got := saidOf(c.ev); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestSetTextReplacesTheWholeText(t *testing.T) {
	t.Parallel()
	c := chatEv(&pb.ChatMessage{Text: "old", Append: true})
	setText(c, "new")
	if m := c.GetChatMessage(); m.Text != "new" || m.Append {
		t.Errorf("chat: %+v", m)
	}
	u := userEv(&pb.UserMessage{Text: "old"})
	setText(u, "new")
	if u.GetUserMessage().Text != "new" {
		t.Errorf("user: %+v", u.GetUserMessage())
	}
	a := agentEv(&pb.AgentMessage{Text: "old", Append: true})
	setText(a, "")
	if m := a.GetAgentMessage(); m.Text != "" || m.Append {
		t.Errorf("agent: %+v", m)
	}
	other := &pb.StreamEvent{Body: &pb.StreamEvent_Relay{Relay: &pb.Relay{Text: "keep"}}}
	setText(other, "new")
	if other.GetRelay().Text != "keep" {
		t.Error("setText changed an event that is not a message")
	}
}

func TestMarksLineReadsEachMark(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		marks *pb.MessageMarks
		want  string
	}{
		{"none", &pb.MessageMarks{}, ""},
		{"nil marks", nil, ""},
		{"by the coordinator", &pb.MessageMarks{Reactions: []*pb.Reaction{{Emoji: "👍", By: "coordinator"}}}, " (reactions: 👍 by the coordinator)"},
		{"by the person", &pb.MessageMarks{Reactions: []*pb.Reaction{{Emoji: "👀", By: "human"}}}, " (reactions: 👀 by the person)"},
		{"by a thread", &pb.MessageMarks{Reactions: []*pb.Reaction{{Emoji: "🎉", By: "thread", ThreadTitle: "Fix login"}}}, " (reactions: 🎉 by Fix login)"},
		{"by anyone else", &pb.MessageMarks{Reactions: []*pb.Reaction{{Emoji: "🎉", By: ""}}}, " (reactions: 🎉 by you)"},
		{"two reactions", &pb.MessageMarks{Reactions: []*pb.Reaction{{Emoji: "👍", By: "human"}, {Emoji: "🎉", By: "coordinator"}}}, " (reactions: 👍 by the person, 🎉 by the coordinator)"},
		{"edited", &pb.MessageMarks{EditedMs: 1}, " (edited)"},
		{"forwarded", &pb.MessageMarks{ForwardedTo: &pb.ForwardRef{ThreadTitle: "Fix login"}}, " (forwarded to Fix login)"},
		{"reply", &pb.MessageMarks{Reply: &pb.ReplyRef{AuthorName: "Ada", Excerpt: "ship it"}}, ` (replying to Ada: "ship it")`},
		{
			"all", &pb.MessageMarks{
				Reactions: []*pb.Reaction{{Emoji: "👍", By: "human"}}, EditedMs: 1,
				ForwardedTo: &pb.ForwardRef{ThreadTitle: "T"}, Reply: &pb.ReplyRef{AuthorName: "Ada", Excerpt: "x"},
			},
			` (reactions: 👍 by the person; edited; forwarded to T; replying to Ada: "x")`,
		},
	}
	for _, c := range cases {
		if got := MarksLine(chatEv(&pb.ChatMessage{Marks: c.marks})); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestReactRefusesAnEmojiOutsideTheFive(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h).Messages
	for _, emoji := range []string{"", "😀", "👍👍", "thumbsup", ":+1:", " 👍", strings.Repeat("👍", 5000)} {
		err := s.React(context.Background(), "chat:p1", "m1", emoji, true, "human", "", "")
		if codeOf(err) != "bad_request" {
			t.Errorf("emoji %.20q: got %v, want bad_request", emoji, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("a refused reaction changed a message: %+v", h.emits)
	}
}

func TestStreamOwnerRefusals(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{}).Messages
	cases := []struct{ stream, code string }{
		{"", "bad_request"},
		{"schedules:p1", "bad_request"},
		{"chat", "bad_request"},
		{"thread", "bad_request"},
		{"Chat:p1", "bad_request"},
		{"chat:nowhere", "not_found"},
		{"chat:", "not_found"},
		{"thread:nowhere", "not_found"},
		{"thread:", "not_found"},
	}
	for _, c := range cases {
		project, thread, err := s.streamOwner(context.Background(), c.stream)
		if codeOf(err) != c.code || project != "" || thread != nil {
			t.Errorf("%q: got %q, %v, %v; want %s", c.stream, project, thread, err, c.code)
		}
	}
}

func TestReactOnAStreamThatDoesNotExistIsRefused(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{}).Messages
	for stream, code := range map[string]string{"chat:nowhere": "not_found", "thread:nowhere": "not_found", "files:p1": "bad_request"} {
		if err := s.React(context.Background(), stream, "m1", "👍", true, "human", "", ""); codeOf(err) != code {
			t.Errorf("%s: got %v, want %s", stream, err, code)
		}
	}
}
