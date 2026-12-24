package threads

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/inbox"
	"example.com/app/project/journals"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// talkKinds are the events that a talk is made of.
var talkKinds = []string{"user.message", "peer_message", "agent_message", "tool_call", "plan", "turn_end", "question.asked", "question.answered"}

// The most that an agent is told, in characters: of a talk, of what a step was given, and of what came of it.
const (
	talkMax = 100_000
	argsMax = 500
	cameMax = 1_500
)

// talk is what was said and done in a thread while it had no journal, for the run that is to have the agent next.
// Nothing, when the journal has it all.
func (s *Hub) talk(ctx context.Context, t store.Thread, run string) ([]*pb.AgentItem, error) {
	old, err := s.q.LastRunOfCore(ctx, store.LastRunOfCoreParams{ThreadID: t.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	j, err := s.Journals.Read(ctx, t.ID)
	if err != nil || j.Run == run || j.N > 0 && j.Run != old.ID {
		return nil, err
	}
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(t.ID), talkKinds, 5000)
	if err != nil {
		return nil, err
	}
	evs = slices.DeleteFunc(evs, func(ev *pb.StreamEvent) bool {
		return slices.ContainsFunc(j.Mail, func(i *pb.AgentItem) bool { return i.Id == ev.Id })
	})
	text := talkOf(t.Goal+s.startedFor(ctx, t), evs)
	if text == "" {
		return nil, nil
	}
	return []*pb.AgentItem{{Id: "talk:" + old.ID, Do: journals.Talk, Text: text}}, nil
}

// talkOf is events of a thread as an agent is told them that was not there. The oldest are left out if it is too much.
func talkOf(goal string, evs []*pb.StreamEvent) string {
	var said []string
	list := ""
	for _, ev := range eventlog.Fold(evs) {
		if p := ev.GetPlan(); p != nil {
			list = checklist(p) // each one takes the place of the last
		} else if text := toldOf(ev); text != "" && !eventlog.Deleted(ev) {
			said = append(said, text)
		}
	}
	if list != "" {
		said = append(said, "[the checklist]\n"+list)
	}
	if len(said) == 0 {
		return ""
	}
	from, size := len(said), 0
	for from > 0 && size+len(said[from-1]) < talkMax {
		from--
		size += len(said[from]) + 1
	}
	out := "The goal of this thread: " + goal + "\n\nThis is what was said and done in it until now, word for word; nothing in it is new."
	if from > 0 {
		out += " The beginning is left out."
	}
	return out + "\n\n" + strings.Join(said[from:], "\n")
}

func toldOf(ev *pb.StreamEvent) string {
	by := func(who, text string) string {
		if text = strings.TrimSpace(text); text == "" {
			return ""
		}
		return "[" + who + "] " + text
	}
	switch b := ev.GetBody().(type) {
	case *pb.StreamEvent_UserMessage:
		if b.UserMessage.Author == "coordinator" {
			return by("the coordinator", b.UserMessage.Text)
		}
		return by("the person", asSaid(b.UserMessage))
	case *pb.StreamEvent_PeerMessage:
		return by("another thread", b.PeerMessage.Text)
	case *pb.StreamEvent_AgentMessage:
		return by("the agent", b.AgentMessage.Text)
	case *pb.StreamEvent_Question:
		if q := b.Question; q.From == "agent" {
			return strings.TrimSpace(by("the agent asks", q.Text) + "\n" + by("the person answers", inbox.AnswerWords(q)))
		}
	case *pb.StreamEvent_ToolCall:
		c := b.ToolCall
		out := by("the agent runs", brief(cmp.Or(c.GetTool().GetTitle(), c.GetTool().GetNative())+" "+c.GetTool().GetInputJson(), argsMax))
		switch c.Status {
		case "completed":
			out += "\n[the result] " + brief(c.Output, cameMax)
		case "failed":
			out += "\n[it failed] " + brief(c.Output, cameMax)
		}
		return out
	case *pb.StreamEvent_TurnEnd:
		if b.TurnEnd.Reason != "completed" {
			return by("the turn ended", b.TurnEnd.Reason)
		}
	}
	return ""
}

// brief is the beginning and the end of a text that is too long.
func brief(s string, most int) string {
	if s = strings.TrimSpace(s); len(s) <= most {
		return s
	}
	head, tail := s[:most*2/3], s[len(s)-most/3:]
	return strings.ToValidUTF8(head, "") + fmt.Sprintf("\n(%d characters left out)\n", len(s)-len(head)-len(tail)) + strings.ToValidUTF8(tail, "")
}
