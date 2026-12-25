package threads

import (
	"fmt"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func said(id string, ev *pb.StreamEvent) *pb.StreamEvent {
	ev.Id = id
	return ev
}

func user(id string, m *pb.UserMessage) *pb.StreamEvent {
	return said(id, &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: m}})
}

func agentSays(text string, more bool) *pb.StreamEvent {
	return said("a", &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text, Append: more}}})
}

func runs(id string, c *pb.ToolCall) *pb.StreamEvent {
	return said(id, &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: c}})
}

func plans(id string, steps ...*pb.ChecklistStep) *pb.StreamEvent {
	return said(id, &pb.StreamEvent{Body: &pb.StreamEvent_Plan{Plan: &pb.PlanUpdate{Steps: steps}}})
}

func turnOver(id, reason string) *pb.StreamEvent {
	return said(id, &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason}}})
}

// An agent that was not there is told what a person would read in the thread: each message as it stands now, and each step
// with what came of it.
func TestATalkSaysWhatTheThreadShows(t *testing.T) {
	t.Parallel()
	const begins = "The goal of this thread: Make a page\n\nThis is what was said and done in it until now, word for word; nothing in it is new."
	asked := func(q *pb.Question) *pb.StreamEvent {
		q.Id, q.Text, q.Items = "q", "Which red?", []*pb.QuestionItem{{Prompt: "Which red?", Options: []*pb.QuestionOption{{Label: "Dark"}, {Label: "Light"}}}}
		return said("q:q", &pb.StreamEvent{Body: &pb.StreamEvent_Question{Question: q}})
	}
	for _, c := range []struct {
		what string
		evs  []*pb.StreamEvent
		want []string
	}{
		{"nothing happened", []*pb.StreamEvent{turnOver("t", "completed")}, nil},
		{"who says it", []*pb.StreamEvent{
			user("u1", &pb.UserMessage{Text: "In blue"}), user("u2", &pb.UserMessage{Text: "And soon", Author: "coordinator"}),
			said("pm", &pb.StreamEvent{Body: &pb.StreamEvent_PeerMessage{PeerMessage: &pb.PeerMessage{Text: "Mine is green."}}}),
			agentSays("It is ", false), turnOver("t1", "interrupted"), agentSays("blue.", true),
		}, []string{"[the person] In blue", "[the coordinator] And soon", "[another thread] Mine is green.", "[the agent] It is blue.", "[the turn ended] interrupted"}},
		{"what it was about", []*pb.StreamEvent{
			user("u1", &pb.UserMessage{Text: "Why?", Quote: &pb.Quote{Path: "a.go", StartLine: 3, EndLine: 3, Text: "x := 1"}}),
			user("u2", &pb.UserMessage{Text: "Do that.", Marks: &pb.MessageMarks{Reply: &pb.ReplyRef{Excerpt: "Shall I?"}}}),
		}, []string{"[the person] (About a.go, line 3)\n> x := 1\n\nWhy?", `[the person] (Replying to your message: "Shall I?") Do that.`}},
		{"edited and deleted", []*pb.StreamEvent{
			user("u1", &pb.UserMessage{Text: "In blue"}), user("u2", &pb.UserMessage{Text: "My password"}),
			user("u1", &pb.UserMessage{Text: "In red"}), user("u2", &pb.UserMessage{Marks: &pb.MessageMarks{Deleted: true}}),
			user("u3", &pb.UserMessage{Quote: &pb.Quote{Path: "a.go", Text: "x := 1"}, Marks: &pb.MessageMarks{Deleted: true}}),
		}, []string{"[the person] In red"}},
		{"steps", []*pb.StreamEvent{
			runs("t1", &pb.ToolCall{Status: "in_progress", Tool: &pb.ToolInfo{Title: "Show it", InputJson: `{"command":"cat a"}`}}),
			runs("t2", &pb.ToolCall{Status: "in_progress", Tool: &pb.ToolInfo{Native: "Bash"}}),
			runs("t1", &pb.ToolCall{Status: "completed", Output: "one\n"}), runs("t2", &pb.ToolCall{Status: "failed", Output: "no"}),
			runs("t3", &pb.ToolCall{Status: "in_progress", Tool: &pb.ToolInfo{Title: "Wait"}}),
		}, []string{"[the agent runs] Show it {\"command\":\"cat a\"}\n[the result] one", "[the agent runs] Bash\n[it failed] no", "[the agent runs] Wait"}},
		{"the last checklist, at the end", []*pb.StreamEvent{
			plans("p", &pb.ChecklistStep{Text: "Draw", State: "now"}), agentSays("Drawn.", false), plans("p", &pb.ChecklistStep{Text: "Draw", State: "done"}),
		}, []string{"[the agent] Drawn.", "[the checklist]\n- [done] Draw"}},
		{"a question", []*pb.StreamEvent{
			asked(&pb.Question{From: "agent", State: "open"}), asked(&pb.Question{From: "agent", State: "answered", Answers: []*pb.QuestionAnswerItem{{Chosen: []int32{1}}}}),
		}, []string{"[the agent asks] Which red?\n[the person answers] \"Which red?\": Light"}},
		{"a permission", []*pb.StreamEvent{asked(&pb.Question{From: "policy"})}, nil},
	} {
		want := ""
		if c.want != nil {
			want = begins + "\n\n" + strings.Join(c.want, "\n")
		}
		if got := talkOf("Make a page", c.evs); got != want {
			t.Errorf("%s: %q\nwant %q", c.what, got, want)
		}
	}

	peer := said("pm", &pb.StreamEvent{Body: &pb.StreamEvent_PeerMessage{PeerMessage: &pb.PeerMessage{Text: "Mine is green."}}})
	step := func(status string) *pb.StreamEvent { return runs("t", &pb.ToolCall{Status: status}) }
	for want, evs := range map[string][]*pb.StreamEvent{
		"": {user("u1", &pb.UserMessage{Text: "In blue"}), agentSays("It is blue.", false), turnOver("t1", "interrupted")},
		"\n[the person] In red\n[another thread] Mine is green.": {
			user("u1", &pb.UserMessage{Text: "In blue"}), step("in_progress"), user("u2", &pb.UserMessage{Text: "In green"}),
			user("u3", &pb.UserMessage{Text: "And soon"}), step("completed"), user("u2", &pb.UserMessage{Text: "In red"}),
			user("u3", &pb.UserMessage{Marks: &pb.MessageMarks{Deleted: true}}), peer, turnOver("t1", "interrupted"),
		},
	} {
		if got := goesOn(evs); got != goOn+want {
			t.Errorf("it goes on with %q, want %q", got, goOn+want)
		}
	}

	t.Run("too much", func(t *testing.T) {
		evs := []*pb.StreamEvent{user("u", &pb.UserMessage{Text: "The first word"})}
		for k := range 200 {
			evs = append(evs, runs(fmt.Sprint("t", k), &pb.ToolCall{Status: "completed", Output: strings.Repeat("line ", 1000), Tool: &pb.ToolInfo{Title: "Read"}}))
		}
		got := talkOf("Make a page", append(evs, agentSays("The last word", false)))
		if len(got) > talkMax+1000 || len(got) < talkMax/2 || !strings.HasPrefix(got, begins+" The beginning is left out.\n\n[the agent runs] Read") || !strings.HasSuffix(got, "\n[the agent] The last word") {
			t.Errorf("%d characters: %q … %q", len(got), got[:300], got[len(got)-100:])
		}
	})
}
