package chat

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"example.com/app/project/inbox"
	"example.com/app/project/threads"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// caller is the turn that a tool is called in.
type caller interface {
	// byPerson: a person's message started it.
	byPerson() bool
	// budget counts what it looks at, and refuses a call that it may not make any more.
	budget(ctx context.Context, call *pb.CoordToolCall) error
	// replied notes that its reply went out through post_message.
	replied(ctx context.Context)
}

// coordTool executes one coordinator MCP tool for the wake's project, as part of turn t, if there is one.
func (s *Coordinator) coordTool(ctx context.Context, t caller, call *pb.CoordToolCall) (string, error) {
	project := call.Project
	if w, err := s.q.GetWake(ctx, call.Wake); err == nil {
		project = w.ProjectID
	}
	var args map[string]any
	if call.ArgsJson != "" {
		if err := json.Unmarshal([]byte(call.ArgsJson), &args); err != nil {
			return "", bad("args are not JSON")
		}
	}
	str := func(k string) string { v, _ := args[k].(string); return v }
	out := func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err }
	// A coordinator works in its own project only: any other thread is unknown to it.
	if id := str("thread"); id != "" {
		if th, err := s.q.GetThread(ctx, id); err != nil || th.ProjectID != project {
			return "", wire.Errf("not_found", "no such thread")
		}
	}
	if t != nil {
		if err := t.budget(ctx, call); err != nil {
			return "", err
		}
	}
	if call.Tool == "files_write" && len(str("text")) > noteMax {
		return "", bad("files_write is for short notes, up to 4 KB; start a thread to write a document")
	}
	switch call.Tool {
	case "post_message":
		msg := strings.TrimSpace(str("text"))
		if msg == "" {
			return "", bad("text is empty")
		}
		cm := &pb.ChatMessage{Author: "coordinator", AuthorName: "Coordinator", Text: msg}
		cm.ThreadRefs = append(cm.ThreadRefs, anyStrings(args["thread_refs"])...)
		pointsAtThreads := len(cm.ThreadRefs) > 0
		var inline []string
		cm.Text, inline = s.Messages.ThreadTags(ctx, project, cm.Text)
		cm.Text = s.Messages.forge.Links(ctx, project, cm.Text)
		for _, id := range inline {
			if !slices.Contains(cm.ThreadRefs, id) {
				cm.ThreadRefs = append(cm.ThreadRefs, id)
			}
		}
		for _, p := range anyStrings(args["files"]) {
			ref, err := s.Files.Ref(ctx, project, p)
			if err != nil {
				return "", err
			}
			cm.Files = append(cm.Files, ref)
		}
		for _, name := range anyStrings(args["artifacts"]) {
			ref, err := s.Artifacts.Ref(ctx, project, name)
			if err != nil {
				return "", err
			}
			cm.Artifacts = append(cm.Artifacts, ref)
		}
		if t != nil && postIsReply(pointsAtThreads, len(cm.Files)+len(cm.Artifacts)) {
			t.replied(ctx)
		}
		ev := s.host.Emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: cm}})
		return out(map[string]string{"message": ev.Id})
	case "start_thread":
		needs := &pb.Needs{}
		if n, ok := args["needs"]; ok {
			b, _ := json.Marshal(n)
			_ = jsonIn.Unmarshal(b, needs)
		}
		t, err := s.Hub.Start(ctx, threads.StartArgs{
			Project: project, Title: str("title"), Goal: str("goal"), Needs: needs, Harness: str("harness"), Model: str("model"),
			By: "coordinator", From: s.startedFrom(ctx, project, call.Wake, anyStrings(args["messages"])),
		})
		if err != nil {
			return "", err
		}
		return out(map[string]string{"thread": t.Id, "state": t.State, "reason": t.Reason, "fix": t.Fix})
	case "forward_message":
		id, err := s.Messages.Forward(ctx, "", &pb.MessageForward{Stream: eventlog.ChatStream(project), Message: str("message"), Thread: str("thread")})
		if err != nil {
			return "", err
		}
		return out(map[string]string{"thread": id})
	case "react":
		stream := eventlog.ChatStream(project)
		msg := str("message")
		if msg == "" {
			msg = s.Messages.LatestFrom(ctx, stream, "human")
		}
		if msg == "" {
			return "", bad("no message to react to")
		}
		if err := s.Messages.React(ctx, stream, msg, str("emoji"), true, "coordinator", "", ""); err != nil {
			return "", err
		}
		return out(map[string]bool{"ok": true})
	case "message_thread":
		return s.messageThread(ctx, project, str("thread"), str("text"), args["steer"] == true)
	case "list_projects":
		return s.listProjects(ctx, project)
	case "message_project":
		return s.messageProject(ctx, t != nil && t.byPerson(), project, str("project"), str("text"))
	case "list_threads":
		st, err := s.now(ctx, project)
		if err != nil {
			return "", err
		}
		in := str("state")
		return out(map[string]any{"threads": slices.DeleteFunc(st.threads, func(t threadNow) bool { return in != "" && t.State != in })})
	case "read_thread":
		return s.readThread(ctx, str("thread"), uint64(num(args["since"])))
	case "request_decision":
		// A decision is a question from the coordinator: in the chat and the Inbox, answered on either.
		raw := args["questions"]
		if raw == nil {
			one := map[string]any{"question": str("question"), "options": args["options"]}
			if r, ok := args["recommended"]; ok {
				one["recommended"] = r
			}
			raw = []any{one}
		}
		items, err := inbox.QuestionItems(raw)
		if err != nil {
			return "", err
		}
		q, err := s.Inbox.AskQuestion(ctx, &pb.Question{Project: project, From: "coordinator", Items: items, AllowText: true, Thread: str("thread")}, "", "")
		if err != nil {
			return "", err
		}
		return out(map[string]string{"decision": q.Id, "question": q.Id})
	case "set_thread_model":
		if err := s.Hub.SetModel(ctx, str("thread"), "", str("model"), "coordinator"); err != nil {
			return "", err
		}
		return out(map[string]bool{"ok": true})
	case "resolve_thread":
		t, err := s.Hub.Resolve(ctx, str("thread"))
		if err != nil {
			return "", err
		}
		return out(map[string]string{"state": t.State})
	case "merge_pull_request":
		return s.Messages.forge.CoordinatorMerge(ctx, project, call.ArgsJson), nil
	case "pull_request_files":
		return s.Messages.forge.CoordinatorFiles(ctx, project, call.ArgsJson)
	case "reopen_thread":
		t, err := s.Hub.Reopen(ctx, str("thread"))
		if err != nil {
			return "", err
		}
		return out(map[string]string{"state": t.State})
	case "resume_thread":
		t, err := s.q.GetThread(ctx, str("thread"))
		if err != nil {
			return "", wire.Errf("not_found", "no such thread")
		}
		s.Hub.Place(ctx, t, nil, "")
		return out(map[string]bool{"ok": true})
	case "memory_read":
		return outErr(s.Memory.Read(ctx, project, str("path")))
	case "memory_write":
		return outErr(s.Memory.Write(ctx, project, args))
	case "memory_search":
		return outErr(s.Memory.Search(ctx, project, nil, args))
	case "memory_get":
		return outErr(s.Memory.Get(ctx, project, nil, args))
	case "memory_review":
		return outErr(s.Memory.Review(ctx, project, args))
	case "memory_supersede":
		return outErr(s.Memory.Supersede(ctx, project, args))
	case "files_list", "files_read", "files_write", "files_delete", "files_search", "files_review":
		return outErr(s.Files.Tool(ctx, project, call.Tool, args))
	case "artifact_review":
		return outErr(s.Artifacts.Review(ctx, project, args))
	case "artifact_retract":
		return outErr(s.Artifacts.Retract(ctx, project, str("artifact"), str("reason")))
	case "usage":
		us, err := s.host.Usages(ctx)
		if err != nil {
			return "", err
		}
		b, _ := jsonOut.Marshal(&pb.Usages{Usages: us})
		return string(b), nil
	case "fleet":
		st, err := s.now(ctx, project)
		if err != nil {
			return "", err
		}
		return out(map[string]any{
			"machines": st.machines,
			"how":      "access always: threads run there. once: one thread may. ask: closed to this project; request_machine asks the person, and a thread that fits nowhere else asks by itself.",
		})
	case "request_machine":
		return outErr(s.Inbox.RequestMachines(ctx, project, anyStrings(args["machines"])))
	case "connections":
		var list []map[string]any
		for _, c := range s.host.Connections(ctx) {
			vars := make([]string, 0, len(c.Keys))
			for _, k := range c.Keys {
				vars = append(vars, k.Key)
			}
			row := map[string]any{"name": c.Name, "description": c.Description, "variables": vars}
			if len(c.Machines) > 0 {
				row["only_on"] = c.Machines
			}
			if len(c.Hosts) > 0 {
				row["used_at"] = c.Hosts
			}
			list = append(list, row)
		}
		return out(map[string]any{
			"connections": list,
			"how":         "Name a connection in start_thread's needs.secrets: its values reach the thread's run as these variables, once a person allows the connection for that thread. The run's brief names the used_at hosts; the thread's run can read the values, and its transcript shows them redacted.",
		})
	case "schedule_create", "schedule_update", "schedule_list", "schedule_runs", "schedule_run_now", "schedule_pause":
		return s.Schedules.Tool(ctx, project, call.Tool, args)
	}
	return "", wire.Errf("not_found", "unknown tool %s", call.Tool)
}

// readThread summarizes a thread's events for the coordinator (summary detail: messages, plan, tool titles, state).
func (s *Coordinator) readThread(ctx context.Context, thread string, since uint64) (string, error) {
	t, err := s.q.GetThread(ctx, thread)
	if err != nil {
		return "", wire.Errf("not_found", "no such thread")
	}
	evs, err := s.log.Since(ctx, eventlog.ThreadStream(thread), since, 2000)
	if err != nil {
		return "", err
	}
	texts := map[string]string{}
	userAt := map[string]int{}
	var order []string
	var lines []string
	var last uint64
	for _, ev := range evs {
		last = ev.Seq
		switch b := ev.Body.(type) {
		case *pb.StreamEvent_AgentMessage:
			if _, ok := texts[ev.Id]; !ok {
				order = append(order, ev.Id)
				lines = append(lines, "\x00"+ev.Id)
			}
			if b.AgentMessage.Append {
				texts[ev.Id] += b.AgentMessage.Text
			} else {
				texts[ev.Id] = b.AgentMessage.Text
			}
		case *pb.StreamEvent_UserMessage:
			// A message re-sent with an edit or a delete replaces its line.
			line := "you: " + b.UserMessage.Text + MarksLine(ev)
			if b.UserMessage.Author == "coordinator" {
				line = "coordinator: " + b.UserMessage.Text
			}
			if eventlog.Deleted(ev) {
				line = ""
			}
			if i, ok := userAt[ev.Id]; ok {
				lines[i] = line
				continue
			}
			userAt[ev.Id] = len(lines)
			lines = append(lines, line)
		case *pb.StreamEvent_Relay:
			lines = append(lines, "to coordinator: "+b.Relay.Text)
		case *pb.StreamEvent_ToolCall:
			if b.ToolCall.Status == "in_progress" && b.ToolCall.Tool != nil {
				lines = append(lines, "tool: "+b.ToolCall.Tool.Title)
			}
		case *pb.StreamEvent_ArtifactChanged:
			a := b.ArtifactChanged.Artifact
			lines = append(lines, "published: "+a.GetTitle()+" v"+strconv.Itoa(int(a.GetVersion()))+" (artifact "+a.GetName()+")")
		case *pb.StreamEvent_Plan:
			var steps []string
			for _, st := range b.Plan.Steps {
				steps = append(steps, "["+st.State+"] "+st.Text)
			}
			lines = append(lines, "plan: "+strings.Join(steps, "; "))
		}
	}
	for i, l := range lines {
		if strings.HasPrefix(l, "\x00") {
			lines[i] = "agent: " + texts[l[1:]]
		}
	}
	_ = order
	b, _ := json.Marshal(map[string]any{"thread": t.ID, "title": t.Title, "state": t.State, "next_seq": last, "messages": lines})
	return string(b), nil
}

// outErr turns a tool's result into its JSON text.
func outErr(v map[string]any, err error) (string, error) {
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(v)
	return string(b), err
}
