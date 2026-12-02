package chat

import (
	"context"
	"encoding/json"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/files"
)

// AgentTool: the agent MCP tools a session may call through its daemon.
func (s *Coordinator) AgentTool(ctx context.Context, r store.Run, t store.Thread, tool, argsJSON string) (string, error) {
	var args map[string]any
	_ = json.Unmarshal([]byte(argsJSON), &args)
	str := func(k string) string { v, _ := args[k].(string); return v }
	if strings.HasPrefix(tool, "sessions_") {
		return s.Sessions.Tool(ctx, r, t, tool, args)
	}
	switch tool {
	case "message_coordinator":
		msg := strings.TrimSpace(str("text"))
		if msg == "" {
			return "", bad("text is empty")
		}
		kind := "thread.message"
		if v, _ := args["question"].(bool); !v && len([]rune(msg)) > PostLimit {
			return "", bad("a post in the chat is one or two sentences, at most %d characters (this one has %d). Put the details in a file with report_output and post one line saying what is in it", PostLimit, len([]rune(msg)))
		}
		if v, _ := args["question"].(bool); !v {
			// A thread's result or blocker reads in the chat under the thread's name.
			s.host.Emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
				Author: "thread", AuthorName: t.Title, Text: msg, Thread: t.ID, ThreadTitle: t.Title}}})
		}
		if v, _ := args["question"].(bool); v {
			// Kept for one release: a free-text question, answered in your own words.
			kind = "question"
			if _, err := s.Inbox.AskQuestion(ctx, &pb.Question{Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, From: "agent", Text: msg, AllowText: true}, r.ID, ""); err != nil {
				return "", err
			}
		}
		// The thread keeps its own side of the exchange: "Sent to coordinator" in its conversation.
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Body: &pb.StreamEvent_Relay{Relay: &pb.Relay{Text: msg}}})
		s.Wake(ctx, t.ProjectID, kind, s.host.Envelope(kind, t.ID, "thread", "relay", t.Title, msg))
		return `{"ok":true}`, nil
	case "ask_user":
		return s.Inbox.AskUser(ctx, r, t, args)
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
		if p, ok := strings.CutPrefix(o.Url, "project:"); ok {
			// The daemon put it in the project's files; it arrives there with the turn's other changes.
			o.File = &pb.FileRef{Path: p, Mime: files.Mime(p)}
		}
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
		return `{"ok":true}`, nil
	}
	return "", wire.Errf("not_found", "unknown agent tool %s", tool)
}
