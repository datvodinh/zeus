package chat

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// AgentTool: the agent MCP tools a session may call through its daemon.
func (s *Coordinator) AgentTool(ctx context.Context, r store.Run, t store.Thread, c *pb.AgentToolCall) (string, error) {
	var args map[string]any
	_ = json.Unmarshal([]byte(c.ArgsJson), &args)
	str := func(k string) string { v, _ := args[k].(string); return v }
	if strings.HasPrefix(c.Tool, "sessions_") {
		return s.Sessions.Tool(ctx, r, t, c.Tool, args)
	}
	switch c.Tool {
	case "message_coordinator":
		msg := strings.TrimSpace(str("text"))
		if msg == "" {
			return "", bad("text is empty")
		}
		if asks, _ := args["question"].(bool); asks {
			// Kept for one release: a free-text question, answered in your own words.
			if _, err := s.Inbox.AskQuestion(ctx, &pb.Question{Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, From: "agent", Text: msg, AllowText: true}, r.ID, ""); err != nil {
				return "", err
			}
			s.Wake(ctx, t.ProjectID, "question", s.host.Envelope("question", t.ID, "thread", "relay", t.Title, msg))
		} else {
			if n := len([]rune(msg)); n > PostLimit {
				return "", bad("a post in the chat is one or two sentences, at most %d characters (this one has %d). Put the details in a document in a pull request (see your brief) and post one line saying what is in it", PostLimit, n)
			}
			// A thread's result or blocker reads in the chat under the thread's name.
			ev := &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: "thread", AuthorName: t.Title, Text: msg, Thread: t.ID, ThreadTitle: t.Title}}}
			if err := s.ShowAndWake(ctx, t.ProjectID, ev, "thread.message", s.host.Envelope("thread.message", t.ID, "thread", "relay", t.Title, msg)); err != nil {
				return "", err
			}
		}
		// The thread keeps its own side of the exchange: "Sent to coordinator" in its conversation.
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Body: &pb.StreamEvent_Relay{Relay: &pb.Relay{Text: msg}}})
		return `{"ok":true}`, nil
	case "ask_user":
		return s.Inbox.AskUser(ctx, r, t, c.Call, args)
	case "react":
		stream := eventlog.ThreadStream(t.ID)
		msg := str("message")
		if msg == "" {
			msg = s.Messages.LatestFrom(ctx, stream, "human", "coordinator")
		}
		if msg == "" {
			return "", bad("no message to react to")
		}
		if err := s.Messages.React(ctx, stream, msg, str("emoji"), true, "thread", t.ID, t.Title); err != nil {
			if err2 := s.Messages.React(ctx, eventlog.ChatStream(t.ProjectID), msg, str("emoji"), true, "thread", t.ID, t.Title); err2 != nil {
				return "", err
			}
		}
		return `{"ok":true}`, nil
	case "memory_brief":
		return s.Memory.Brief(ctx, t.ProjectID, &t, true), nil
	case "memory_search":
		return outErr(s.Memory.Search(ctx, t.ProjectID, &t, args))
	case "memory_get":
		return outErr(s.Memory.Get(ctx, t.ProjectID, &t, args))
	case "memory_propose":
		return outErr(s.Memory.Propose(ctx, r, t, args))
	case "state_get":
		return s.Memory.StateBoard(ctx, t.ProjectID, &t), nil
	case "post_progress":
		var steps []*pb.ChecklistStep
		if raw, ok := args["checklist"].([]any); ok {
			for _, it := range raw {
				m, _ := it.(map[string]any)
				txt, _ := m["text"].(string)
				st, _ := m["state"].(string)
				if st == "" {
					st = "todo"
				}
				steps = append(steps, &pb.ChecklistStep{Text: txt, State: st})
			}
		}
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: r.ID + ":plan", Body: &pb.StreamEvent_Plan{Plan: &pb.PlanUpdate{Steps: steps}}})
		s.Hub.KeepPlan(ctx, t, steps)
		return `{"ok":true}`, nil
	case "report_output":
		o := &pb.Output{Id: ids.New("out"), Kind: str("kind"), Name: str("name"), Url: str("url")}
		if o.Kind == "" {
			o.Kind = "link"
		}
		if (o.Kind != "link" && o.Kind != "pr") || strings.HasPrefix(o.Url, "project:") {
			return "", bad("a thread's result is a pull request or a link, not a file: commit the file in your worktree, push, open_pull_request, then report_output with kind pr")
		}
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
		return `{"ok":true}`, nil
	}
	return "", wire.Errf("not_found", "unknown agent tool %s", c.Tool)
}
