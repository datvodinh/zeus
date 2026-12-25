//go:build integration

package threads_test

import (
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: an agent whose thread had waited until you allowed a computer was told to go on, and not what to do.
// Property: whatever came of a thread before its agent could begin, that hears what the thread is for, and then each
// thing that was said to it, once and in order.
func TestAnAgentBeginsWithWhatItsThreadIsFor(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	rapid.Check(t, func(rt *rapid.T) {
		c.away()
		th := w.start("Make a page")
		defer w.act(th, "resolve")
		want := []string{"goal: Make a page"}
		shows := func(ev *pb.StreamEvent) {
			if _, err := w.log.Append(w.ctx, eventlog.ThreadStream(th), ev); err != nil {
				rt.Fatal(err)
			}
		}
		says := func(who, text string) {
			w.side.Hub.Deliver(w.ctx, th, text, who, false)
			want = append(want, who+": "+text)
		}
		for k := range rapid.IntRange(0, 5).Draw(rt, "things") {
			id, text := fmt.Sprint("ev_", k), rapid.SampledFrom([]string{"In blue", "In red"}).Draw(rt, "text")
			said := func(m *pb.UserMessage) {
				shows(&pb.StreamEvent{Id: id, Body: &pb.StreamEvent_UserMessage{UserMessage: m}})
			}
			deleted := rapid.Bool().Draw(rt, "deleted")
			switch what := rapid.SampledFrom([]string{"asked", "written", "forwarded", "edited", "another thread"}).Draw(rt, "what"); what {
			case "asked":
				shows(&pb.StreamEvent{Id: "q:" + id, Kind: "question.asked", Body: &pb.StreamEvent_Question{Question: &pb.Question{Id: id, From: "policy", Text: "Allow m1?"}}})
				continue
			case "another thread":
				shows(&pb.StreamEvent{Id: "pm:" + id, Body: &pb.StreamEvent_PeerMessage{PeerMessage: &pb.PeerMessage{Text: text}}})
				says("peer", "From thread \"Songs\".\n"+text+"\n{}")
				continue
			case "written":
				id = w.message(th, text)
				want = append(want, "human: "+text)
			case "forwarded":
				said(&pb.UserMessage{Text: text, Marks: &pb.MessageMarks{ForwardedFrom: id}})
				says("human", text)
			case "edited":
				said(&pb.UserMessage{Text: text, Marks: &pb.MessageMarks{ForwardedFrom: id, EditedMs: 1}})
				says("human", "Correction. It now reads:\n"+text)
			}
			if deleted {
				said(&pb.UserMessage{Marks: &pb.MessageMarks{Deleted: true}})
				says("human", "Disregard it.")
			}
		}
		c.back()
		if got := c.l.told(t); !slices.Equal(got, want) {
			rt.Fatalf("it is told %q\nwant %q", got, want)
		}
	})
}
