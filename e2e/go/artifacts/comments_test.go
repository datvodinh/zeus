package artifacts

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// deckWorker publishes a deck; woken by a comment sent to it, it reads the comments, publishes the deck's next
// version and answers the comment it was woken by.
const deckWorker = `{"rules":[
 {"match":["commented on your artifact"],"capture":{"comment":"\\(comment ([^)]+)\\)"},"steps":[
   {"mcp":"artifact_comments","args":{"artifact":"q4"}},
   {"tool":"Bash","input":{"command":"printf '%s\\n' '{\"slides\":[{\"id\":\"cover\",\"title\":\"Q4 plan\"},{\"id\":\"revenue\",\"title\":\"+18% against Q3\"}]}' > artifacts/q4/deck.json","description":"Edit"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4","kind":"deck","artifact":"q4","base":1,"note":"Measured against Q3"}},
   {"mcp":"artifact_reply","args":{"comment":"{{var.comment}}","text":"Revenue is measured against Q3 now."}},
   {"text":"Answered the comment."}]},
 {"match":["start: deck"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/q4 && printf '%s\\n' '{\"slides\":[{\"id\":\"cover\",\"title\":\"Q4 plan\"},{\"id\":\"revenue\",\"title\":\"+18%\"}]}' > artifacts/q4/deck.json","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/q4","kind":"deck","title":"Q4 plan"}},
   {"text":"Published the deck."}]}
]}`

func comment(ev *pb.StreamEvent) *pb.ArtifactComment { return ev.GetArtifactComment().GetComment() }

// T2.5: a comment sent to the agent reaches the thread that made the deck, on its page and as a turn naming the
// comment; the thread reads it, publishes the next version and answers, and every app sees it answered in that
// version. A comment kept as a note wakes nothing.
func TestACommentWakesTheThreadThatAnswersIt(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.StartCoordinator(plainCoord)
	pr := kit.NewProject(t, app, "Billing web")
	m := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: deckWorker})
	th := kit.StartThread(t, app, pr.Id, "start: deck")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	chat := "chat:" + pr.Id
	if a := app.Latest(chat, func(ev *pb.StreamEvent) bool { return ev.GetArtifactChanged() != nil })["art:q4"].GetArtifactChanged().GetArtifact(); a.GetKind() != "deck" || a.GetVersion() != 1 {
		t.Fatalf("the deck's record is %v", a)
	}

	post := func(text string, toAgent bool) *pb.ArtifactComment {
		return app.Do(&pb.Request_ArtifactCommentPost{ArtifactCommentPost: &pb.ArtifactCommentPost{
			Project: pr.Id, Name: "q4", Version: 1, Anchor: "slide:revenue", Label: "Revenue", Text: text, ToAgent: toAgent,
		}}).GetArtifactComment().GetComment()
	}
	note := post("Nice chart.", false)
	asked := post("Measure it against Q3.", true)
	if asked.GetId() == "" || !asked.GetToAgent() || asked.GetVersion() != 1 || asked.GetAnchor() != "slide:revenue" || asked.GetAuthor() != "human" {
		t.Fatalf("the comment came back as %v", asked)
	}

	answered := app.Wait(chat, 90*time.Second, "the comment answered", func(ev *pb.StreamEvent) bool {
		c := comment(ev)
		return c.GetId() == asked.GetId() && c.GetAnswered()
	})
	if comment(answered).GetAnsweredIn() != 2 {
		t.Fatalf("answered in v%d, want v2", comment(answered).GetAnsweredIn())
	}
	isAnswer := func(ev *pb.StreamEvent) bool { return comment(ev).GetReplyTo() == asked.GetId() }
	app.Wait(chat, 10*time.Second, "the answer itself", isAnswer)
	answers := app.Latest(chat, isAnswer)
	if len(answers) != 1 {
		t.Fatalf("%d answers on the chat stream, want 1", len(answers))
	}
	for _, ev := range answers {
		if r := comment(ev); r.GetAuthor() != "agent" || r.GetThread() != th.Id || r.GetVersion() != 2 || r.GetText() != "Revenue is measured against Q3 now." {
			t.Fatalf("the answer is %v", r)
		}
	}
	if a := app.Latest(chat, func(ev *pb.StreamEvent) bool { return ev.GetArtifactChanged() != nil })["art:q4"].GetArtifactChanged().GetArtifact(); a.GetVersion() != 2 || a.GetNote() != "Measured against Q3" {
		t.Fatalf("the deck's record after the answer is %v", a)
	}
	if kept := app.Latest(chat, func(ev *pb.StreamEvent) bool { return comment(ev).GetId() == note.GetId() }); len(kept) != 1 || comment(kept["cm:"+note.GetId()]).GetToAgent() {
		t.Fatalf("the note on the chat stream: %v", kept)
	}

	shown := map[string]string{}
	for _, ev := range app.Events("thread:" + th.Id) {
		if u := ev.GetUserMessage(); u != nil && strings.HasPrefix(ev.Id, "cm:") {
			shown[ev.Id] = u.GetText()
		}
	}
	if len(shown) != 1 || shown["cm:"+asked.GetId()] != "On Q4 plan · Revenue: Measure it against Q3." {
		t.Fatalf("the thread's page shows %v, want only the comment sent to the agent", shown)
	}

	read := mcpCalls(m, "artifact_comments")
	if len(read) != 1 || read[0]["is_error"] == true {
		t.Fatalf("artifact_comments: %v", read)
	}
	if res, _ := read[0]["result"].(string); !strings.Contains(res, asked.GetId()) || !strings.Contains(res, `"sent_to_agent":true`) || !strings.Contains(res, "Nice chart.") {
		t.Fatalf("artifact_comments answered %q", res)
	}
	// The answer reaches the app before the agent's own call returns and is logged.
	stack.Eventually(t, 10*time.Second, "the agent's artifact_reply", func() bool { return len(mcpCalls(m, "artifact_reply")) > 0 })
	if r := mcpCalls(m, "artifact_reply"); len(r) != 1 || r[0]["is_error"] == true {
		t.Fatalf("artifact_reply: %v", r)
	}
}
