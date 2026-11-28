package broker

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgtype"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// The coordinator answers or delegates (contract section 14): a wake from your message gets readBudget read calls and
// chatTurn to answer; other wakes get otherTurn. Delegating calls (start, message, decide, resolve, memory curation,
// schedules) never count.
const (
	readBudget = 5
	chatTurn   = 3 * time.Minute
	otherTurn  = 5 * time.Minute
	noteMax    = 4 << 10
)

var readTools = map[string]bool{
	"list_threads": true, "read_thread": true, "memory_read": true, "memory_search": true, "memory_get": true,
	"files_list": true, "files_read": true, "files_search": true, "usage": true, "fleet": true,
	"schedule_list": true, "schedule_runs": true,
}

// wakeTurn is one running wake as the broker sees it.
type wakeTurn struct {
	kind  string
	start time.Time
	reads atomic.Int32
}

func turnLimit(kind string) time.Duration {
	if kind == "chat.message" {
		return chatTurn
	}
	return otherTurn
}

// budget refuses a read past the wake's budget, and any call once its time is up.
func (s *Server) budget(wake, tool string) error {
	v, ok := s.wakes.Load(wake)
	if !ok {
		return nil
	}
	t := v.(*wakeTurn)
	if time.Since(t.start) > turnLimit(t.kind)+30*time.Second {
		return wire.Errf("budget", "this turn is over")
	}
	if !readTools[tool] {
		return nil
	}
	if n := t.reads.Add(1); t.kind == "chat.message" && n > readBudget {
		t.reads.Add(-1)
		return wire.Errf("budget", "reply with what you have, or start a thread")
	}
	return nil
}

// coordSess is the coordinator service's socket. It holds no secrets and can't approve anything.
type coordSess struct {
	conn *wire.Conn
	busy int
}

func (s *Server) serveCoordinator(w http.ResponseWriter, r *http.Request) {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(tok), []byte(s.coordToken)) != 1 {
		http.Error(w, "bad coordinator token", http.StatusUnauthorized)
		return
	}
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	c := &coordSess{conn: wire.New(ws)}
	c.conn.OnRequest = func(ctx context.Context, req *pb.Request) (*pb.Response, error) { return s.handleCoord(ctx, c, req) }
	s.mu.Lock()
	s.coords[c] = struct{}{}
	s.mu.Unlock()
	s.kickWakes()
	ctx := context.WithoutCancel(r.Context())
	_ = c.conn.Serve(ctx)
	s.mu.Lock()
	delete(s.coords, c)
	var lost []string
	for id, cs := range s.inflight {
		if cs == c {
			lost = append(lost, id)
			delete(s.inflight, id)
			s.replied.Delete(id)
			s.wakes.Delete(id)
		}
	}
	s.mu.Unlock()
	for _, id := range lost {
		_ = s.q.RequeueWake(context.Background(), id)
		if w, err := s.q.GetWake(context.Background(), id); err == nil {
			s.coordWorking(context.Background(), w.ProjectID, w.ID, false)
		}
	}
	s.kickWakes()
}

func (s *Server) kickWakes() {
	select {
	case s.wakeKick <- struct{}{}:
	default:
	}
}

// wake queues one coordinator turn for a project.
func (s *Server) wake(ctx context.Context, project, kind, env string) {
	if _, err := s.q.EnqueueWake(ctx, store.EnqueueWakeParams{ID: ids.New("wk"), ProjectID: project, Kind: kind, Envelope: env}); err != nil {
		s.logger.Error("enqueue wake", "err", err)
		return
	}
	s.kickWakes()
}

// wakeLoop hands queued wakes to a connected coordinator, one running wake per project.
func (s *Server) wakeLoop(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wakeKick:
		case <-t.C:
		}
		for {
			c := s.pickCoordinator()
			if c == nil {
				break
			}
			w, err := s.q.ClaimWake(ctx)
			if err != nil {
				break
			}
			wk, err := s.buildWake(ctx, w)
			if err != nil {
				_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
				continue
			}
			s.mu.Lock()
			s.inflight[w.ID] = c
			c.busy++
			s.mu.Unlock()
			s.wakes.Store(w.ID, &wakeTurn{kind: w.Kind, start: time.Now()})
			if err := c.conn.Push(ctx, &pb.Event{Kind: &pb.Event_Wake{Wake: wk}}); err != nil {
				s.mu.Lock()
				delete(s.inflight, w.ID)
				c.busy--
				s.mu.Unlock()
				_ = s.q.RequeueWake(ctx, w.ID)
				break
			}
			s.coordWorking(ctx, w.ProjectID, w.ID, true)
		}
	}
}

func (s *Server) pickCoordinator() *coordSess {
	s.mu.Lock()
	defer s.mu.Unlock()
	var best *coordSess
	for c := range s.coords {
		if best == nil || c.busy < best.busy {
			best = c
		}
	}
	return best
}

// buildWake adds the host to use and, for a new host, the context pack.
func (s *Server) buildWake(ctx context.Context, w store.Wake) (*pb.Wake, error) {
	st := s.settings(ctx)
	cs, _ := s.q.GetCoordinatorState(ctx, w.ProjectID)
	idx := int(cs.HostIndex)
	// Switch back to the primary once its limit has reset.
	if idx > 0 && cs.SwitchedUntil.Valid && time.Now().After(cs.SwitchedUntil.Time) {
		idx = 0
		cs.HostSession = ""
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: 0, HostSession: "", SwitchedUntil: pgtype.Timestamptz{}})
		h := st.CoordinatorHosts[0]
		s.emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{Harness: h.Harness, Model: h.Model, Reason: "limit reset"}}})
	}
	if idx >= len(st.CoordinatorHosts) {
		idx = 0
	}
	wk := &pb.Wake{Id: w.ID, Project: w.ProjectID, Kind: w.Kind, Envelope: w.Envelope, Host: st.CoordinatorHosts[idx], ResumeSession: cs.HostSession,
		TimeoutMs: turnLimit(w.Kind).Milliseconds()}
	if cs.HostSession == "" {
		pack, err := s.contextPack(ctx, w.ProjectID)
		if err != nil {
			return nil, err
		}
		wk.ContextPack = pack
	}
	return wk, nil
}

// contextPack: project instructions, memory, open threads, items waiting on you, the last 50 chat messages.
func (s *Server) contextPack(ctx context.Context, project string) (string, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Project: %s\n", pr.Name)
	if pr.Instructions != "" {
		fmt.Fprintf(&sb, "Instructions:\n%s\n", pr.Instructions)
	}
	sb.WriteString(s.memoryBrief(ctx, project, nil, false))
	ts, _ := s.q.ListThreads(ctx, store.ListThreadsParams{ProjectID: project})
	if len(ts) > 0 {
		sb.WriteString("Threads:\n")
		for _, t := range ts {
			fmt.Fprintf(&sb, "- %s %q [%s] %s\n", t.ID, t.Title, t.State, t.Latest)
		}
	}
	if aps, err := s.pendingApprovals(ctx); err == nil {
		for _, a := range aps {
			if a.Project == project {
				fmt.Fprintf(&sb, "Waiting on you in the Inbox: %s %s (%s)\n", a.Action, a.Detail, a.ThreadTitle)
			}
		}
	}
	// Streamed replies come as appends to one id, and a changed message is re-sent under its id: fold them before
	// taking the last 50 messages. Deleted ones are left out.
	evs, _ := s.log.Last(ctx, eventlog.ChatStream(project), []string{"chat.message"}, 2000)
	var msgs []*pb.StreamEvent
	for _, ev := range eventlog.Fold(evs) {
		if ev.GetChatMessage() != nil && !eventlog.Deleted(ev) {
			msgs = append(msgs, ev)
		}
	}
	msgs = msgs[max(0, len(msgs)-50):]
	if len(msgs) > 0 {
		sb.WriteString("Recent chat:\n")
		for _, ev := range msgs {
			fmt.Fprintf(&sb, "[%s %s] %s%s\n", ev.GetChatMessage().Author, ev.Id, ev.GetChatMessage().Text, marksLine(ev))
		}
	}
	return sb.String(), nil
}

func (s *Server) handleCoord(ctx context.Context, c *coordSess, req *pb.Request) (*pb.Response, error) {
	switch p := req.Params.(type) {
	case *pb.Request_CoordHello:
		return nil, nil
	case *pb.Request_WakeDone:
		s.wakeDone(ctx, c, p.WakeDone)
		return nil, nil
	case *pb.Request_LoginReport:
		s.coordLoginReport(ctx, p.LoginReport)
		return nil, nil
	case *pb.Request_CoordTool:
		res, err := s.coordTool(ctx, p.CoordTool)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_CoordToolResult{CoordToolResult: &pb.CoordToolResult{ResultJson: res}}}, nil
	case *pb.Request_CoordEvents:
		s.coordEvents(ctx, c, p.CoordEvents)
		return nil, nil
	case *pb.Request_LeaseGet:
		// The host's model login, for the host process only; "api_key" in kinds asks for the provider key.
		g, _ := s.lease.ModelLogin(ctx, firstOr(p.LeaseGet.Kinds, "claude-code"), p.LeaseGet.Model, slices.Contains(p.LeaseGet.Kinds, "api_key"))
		return &pb.Response{Result: &pb.Response_Lease{Lease: &pb.Lease{Env: g.Env, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}}}, nil
	}
	return nil, wire.Errf("forbidden", "%s is not a coordinator method", req.Method)
}

// coordEvents puts the host's live output into the project chat while the wake runs: thinking, tool calls, and its
// text as the coordinator's message, streamed by append. post_message calls show as the message they post. Once
// post_message has posted the reply (no thread_refs), later text in the wake is the host narrating what it did, not a
// message for the person, and is left out.
func (s *Server) coordEvents(ctx context.Context, c *coordSess, b *pb.CoordEvents) {
	s.mu.Lock()
	mine := s.inflight[b.Wake] == c
	s.mu.Unlock()
	if !mine {
		return
	}
	w, err := s.q.GetWake(ctx, b.Wake)
	if err != nil {
		return
	}
	var out []*pb.StreamEvent
	for _, ev := range b.Events {
		id := "co:" + w.ID + ":" + ev.Id
		switch body := ev.Body.(type) {
		case *pb.StreamEvent_Thought:
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: w.ID, Body: body})
		case *pb.StreamEvent_ToolCall:
			if strings.HasSuffix(body.ToolCall.GetTool().GetNative(), "post_message") {
				if r, ok := s.replied.Load(w.ID); ok {
					r.(*wakeReply).cut = true
				}
				continue
			}
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: w.ID, Body: body})
		case *pb.StreamEvent_AgentMessage:
			m := body.AgentMessage
			if !m.Append && strings.TrimSpace(m.Text) == "" {
				continue
			}
			if r, ok := s.replied.Load(w.ID); ok && r.(*wakeReply).cut {
				continue
			}
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: w.ID, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
				Author: "coordinator", AuthorName: "Coordinator", Text: m.Text, Append: m.Append}}})
		}
	}
	if len(out) == 0 {
		return
	}
	if _, err := s.log.AppendMany(ctx, eventlog.ChatStream(w.ProjectID), out); err != nil {
		s.logger.Error("coordinator live events", "err", err)
	}
}

// wakeReply marks a wake whose reply went out through post_message. cut is set at that call's next tool event in
// the live stream (it arrives after the call ran), so text written before the call still shows and text after it
// does not. Only coordEvents touches cut, one batch at a time per wake.
type wakeReply struct{ cut bool }

// coordWorking marks the project chat while a wake runs (the app's Thinking line before any output), one id per wake.
func (s *Server) coordWorking(ctx context.Context, project, wake string, on bool) {
	state := "idle"
	if on {
		state = "running"
	}
	s.emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Id: "coordinator:" + wake, Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: state}}})
}

func firstOr(xs []string, d string) string {
	if len(xs) > 0 {
		return xs[0]
	}
	return d
}

// wakeDone records the host session, or fails over to the next host on a limit or repeated error.
func (s *Server) wakeDone(ctx context.Context, c *coordSess, d *pb.WakeDone) {
	s.mu.Lock()
	if _, ok := s.inflight[d.Wake]; ok {
		delete(s.inflight, d.Wake)
		c.busy--
	}
	s.mu.Unlock()
	s.replied.Delete(d.Wake)
	turn, _ := s.wakes.LoadAndDelete(d.Wake)
	w, err := s.q.GetWake(ctx, d.Wake)
	if err != nil {
		return
	}
	s.settleTags(ctx, w.ProjectID, w.ID)
	s.coordWorking(ctx, w.ProjectID, w.ID, false)
	cs, _ := s.q.GetCoordinatorState(ctx, w.ProjectID)
	switch d.Outcome {
	case "ok":
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "done"})
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: cs.HostIndex, HostSession: d.HostSession, SwitchedUntil: cs.SwitchedUntil})
		if t, ok := turn.(*wakeTurn); ok {
			s.emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Id: "turn:" + w.ID, Turn: w.ID, Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{
				Reason: "completed", DurationMs: time.Since(t.start).Milliseconds(), Reads: t.reads.Load()}}})
		}
	case "timed_out":
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
		if w.Kind == "chat.message" {
			s.emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
				Text: "The coordinator ran out of time on this one. Ask again, or ask it to start a thread"}}})
		}
	case "limit", "error", "no_login":
		if d.Outcome == "error" && w.Attempts < 2 {
			_ = s.q.RequeueWake(ctx, w.ID)
			break
		}
		st := s.settings(ctx)
		next := int(cs.HostIndex) + 1
		if next >= len(st.CoordinatorHosts) {
			_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
			text := "The coordinator can't answer right now: every host is at its limit"
			if d.Outcome == "no_login" {
				text = "The coordinator can't answer right now: no host has a login for its model"
			}
			s.emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: text}}})
			break
		}
		until := time.Now().Add(time.Hour)
		if d.Usage != nil && d.Usage.ResetsMs > 0 {
			until = time.UnixMilli(d.Usage.ResetsMs)
		}
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: int32(next), HostSession: "", SwitchedUntil: tsz(until)})
		h := st.CoordinatorHosts[next]
		hc := &pb.HostChanged{Harness: h.Harness, Model: h.Model, UntilMs: until.UnixMilli(), Reason: d.Outcome}
		if d.Outcome == "no_login" && int(cs.HostIndex) < len(st.CoordinatorHosts) {
			hc.SkippedModel = st.CoordinatorHosts[cs.HostIndex].Model
		}
		s.emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: hc}})
		_ = s.q.RequeueWake(ctx, w.ID)
	default:
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
	}
	s.kickWakes()
}

// coordTool executes one coordinator MCP tool for the wake's project.
func (s *Server) coordTool(ctx context.Context, call *pb.CoordToolCall) (string, error) {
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
	if err := s.budget(call.Wake, call.Tool); err != nil {
		return "", err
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
		cm.Text, inline = s.threadTags(ctx, project, cm.Text)
		for _, id := range inline {
			if !slices.Contains(cm.ThreadRefs, id) {
				cm.ThreadRefs = append(cm.ThreadRefs, id)
			}
		}
		for _, p := range anyStrings(args["files"]) {
			ref, err := s.fileRef(ctx, project, p)
			if err != nil {
				return "", err
			}
			cm.Files = append(cm.Files, ref)
		}
		if !pointsAtThreads && call.Wake != "" {
			s.replied.LoadOrStore(call.Wake, &wakeReply{})
		}
		ev := s.emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: cm}})
		return out(map[string]string{"message": ev.Id})
	case "start_thread":
		needs := &pb.Needs{}
		if n, ok := args["needs"]; ok {
			b, _ := json.Marshal(n)
			_ = jsonIn.Unmarshal(b, needs)
		}
		t, err := s.startThread(ctx, startThreadArgs{Project: project, Title: str("title"), Goal: str("goal"), Needs: needs, Harness: str("harness"), Model: str("model")})
		if err != nil {
			return "", err
		}
		return out(map[string]string{"thread": t.Id, "state": t.State, "reason": t.Reason, "fix": t.Fix})
	case "forward_message":
		id, err := s.forwardMessage(ctx, "", &pb.MessageForward{Stream: eventlog.ChatStream(project), Message: str("message"), Thread: str("thread")})
		if err != nil {
			return "", err
		}
		return out(map[string]string{"thread": id})
	case "react":
		stream := eventlog.ChatStream(project)
		msg := str("message")
		if msg == "" {
			msg = s.latestFrom(ctx, stream, "human")
		}
		if msg == "" {
			return "", bad("no message to react to")
		}
		if err := s.react(ctx, stream, msg, str("emoji"), true, "coordinator", "", ""); err != nil {
			return "", err
		}
		return out(map[string]bool{"ok": true})
	case "message_thread":
		id, err := s.messageThread(ctx, str("thread"), str("text"), "coordinator", "Coordinator", args["steer"] == true, "")
		if err != nil {
			return "", err
		}
		return out(map[string]string{"message": id})
	case "list_threads":
		ts, err := s.q.ListThreads(ctx, store.ListThreadsParams{ProjectID: project, Column2: str("state")})
		if err != nil {
			return "", err
		}
		var list []map[string]string
		for _, t := range ts {
			list = append(list, map[string]string{"thread": t.ID, "title": t.Title, "state": t.State, "latest": t.Latest})
		}
		return out(map[string]any{"threads": list})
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
		items, err := questionItems(raw)
		if err != nil {
			return "", err
		}
		q, err := s.askQuestion(ctx, &pb.Question{Project: project, From: "coordinator", Items: items, AllowText: true, Thread: str("thread")}, "", "")
		if err != nil {
			return "", err
		}
		return out(map[string]string{"decision": q.Id, "question": q.Id})
	case "set_thread_model":
		if err := s.setThreadModel(ctx, str("thread"), str("model"), "coordinator"); err != nil {
			return "", err
		}
		return out(map[string]bool{"ok": true})
	case "resolve_thread":
		t, err := s.resolveThread(ctx, str("thread"))
		if err != nil {
			return "", err
		}
		return out(map[string]string{"state": t.State})
	case "reopen_thread":
		t, err := s.reopenThread(ctx, str("thread"))
		if err != nil {
			return "", err
		}
		return out(map[string]string{"state": t.State})
	case "resume_thread":
		t, err := s.q.GetThread(ctx, str("thread"))
		if err != nil {
			return "", wire.Errf("not_found", "no such thread")
		}
		s.place(ctx, t, nil, "")
		return out(map[string]bool{"ok": true})
	case "memory_read":
		return outErr(s.memoryRead(ctx, project, str("path")))
	case "memory_write":
		return outErr(s.memoryWrite(ctx, project, args))
	case "memory_search":
		return outErr(s.memorySearch(ctx, project, nil, args))
	case "memory_get":
		return outErr(s.memoryGet(ctx, project, nil, args))
	case "memory_review":
		return outErr(s.memoryReview(ctx, project, args))
	case "memory_supersede":
		return outErr(s.memorySupersede(ctx, project, args))
	case "files_list", "files_read", "files_write", "files_delete", "files_search":
		return outErr(s.filesTool(ctx, project, call.Tool, args))
	case "usage":
		us, err := s.usages(ctx)
		if err != nil {
			return "", err
		}
		b, _ := jsonOut.Marshal(&pb.Usages{Usages: us})
		return string(b), nil
	case "fleet":
		ms, err := s.machines(ctx)
		if err != nil {
			return "", err
		}
		var list []map[string]any
		for _, m := range ms {
			list = append(list, map[string]any{"name": m.Name, "role": m.Role, "env": m.Env, "os": m.Os, "online": m.Online, "activity": m.Activity, "apps": m.Apps})
		}
		return out(map[string]any{"machines": list})
	case "schedule_create", "schedule_update":
		sc := scheduleArg(project, args)
		if call.Tool == "schedule_create" {
			sc.Id = ""
		} else if sc.Id == "" {
			return "", bad("id is required")
		}
		if sc.Id != "" {
			row, err := s.q.GetSchedule(ctx, sc.Id)
			if err != nil || row.ProjectID != project {
				return "", wire.Errf("not_found", "no such schedule in this project")
			}
		}
		saved, err := s.setSchedule(ctx, "coordinator", sc)
		if err != nil {
			return "", err
		}
		return out(map[string]any{"id": saved.Id, "state": saved.State, "label": saved.Label})
	case "schedule_list":
		scs, err := s.listSchedules(ctx, project)
		if err != nil {
			return "", err
		}
		b, _ := jsonOut.Marshal(&pb.Schedules{Schedules: scs})
		return string(b), nil
	case "schedule_runs":
		runs, err := s.scheduleRuns(ctx, str("id"))
		if err != nil {
			return "", err
		}
		b, _ := jsonOut.Marshal(&pb.ScheduleHistory{Runs: runs})
		return string(b), nil
	case "schedule_run_now", "schedule_pause":
		row, err := s.q.GetSchedule(ctx, str("id"))
		if err != nil || row.ProjectID != project {
			return "", wire.Errf("not_found", "no such schedule in this project")
		}
		act := map[string]string{"schedule_run_now": "run_now", "schedule_pause": "pause"}[call.Tool]
		if _, err := s.actSchedule(ctx, "coordinator", row.ID, act, false); err != nil {
			return "", err
		}
		return out(map[string]string{"ok": act})
	}
	return "", wire.Errf("not_found", "unknown tool %s", call.Tool)
}

// readThread summarizes a thread's events for the coordinator (summary detail: messages, plan, tool titles, state).
func (s *Server) readThread(ctx context.Context, thread string, since uint64) (string, error) {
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
			line := "you: " + b.UserMessage.Text + marksLine(ev)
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
		case *pb.StreamEvent_ToolCall:
			if b.ToolCall.Status == "in_progress" && b.ToolCall.Tool != nil {
				lines = append(lines, "tool: "+b.ToolCall.Tool.Title)
			}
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

// runAgentTool: the agent MCP tools a session may call through its daemon.
func (s *Server) runAgentTool(ctx context.Context, r store.Run, t store.Thread, tool, argsJSON string) (string, error) {
	var args map[string]any
	_ = json.Unmarshal([]byte(argsJSON), &args)
	str := func(k string) string { v, _ := args[k].(string); return v }
	if strings.HasPrefix(tool, "sessions_") {
		return s.sessionTool(ctx, r, t, tool, args)
	}
	switch tool {
	case "message_coordinator":
		msg := strings.TrimSpace(str("text"))
		if msg == "" {
			return "", bad("text is empty")
		}
		kind := "thread.message"
		if v, _ := args["question"].(bool); !v && len([]rune(msg)) > postLimit {
			return "", bad("a post in the chat is one or two sentences, at most %d characters (this one has %d). Put the details in a file with report_output and post one line saying what is in it", postLimit, len([]rune(msg)))
		}
		if v, _ := args["question"].(bool); !v {
			// A thread's result or blocker reads in the chat under the thread's name.
			s.emit(ctx, eventlog.ChatStream(t.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
				Author: "thread", AuthorName: t.Title, Text: msg, Thread: t.ID, ThreadTitle: t.Title}}})
		}
		if v, _ := args["question"].(bool); v {
			// Kept for one release: a free-text question, answered in your own words.
			kind = "question"
			if _, err := s.askQuestion(ctx, &pb.Question{Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, From: "agent", Text: msg, AllowText: true}, r.ID, ""); err != nil {
				return "", err
			}
		}
		s.wake(ctx, t.ProjectID, kind, envelope(kind, t.ID, "thread", "relay", t.Title, msg))
		return `{"ok":true}`, nil
	case "ask_user":
		return s.askUser(ctx, r, t, args)
	case "react":
		stream := eventlog.ThreadStream(t.ID)
		msg := str("message")
		if msg == "" {
			msg = s.latestFrom(ctx, stream, "human", "coordinator")
		}
		if msg == "" {
			return "", bad("no message to react to")
		}
		if err := s.react(ctx, stream, msg, str("emoji"), true, "thread", t.ID, t.Title); err != nil {
			if err2 := s.react(ctx, eventlog.ChatStream(t.ProjectID), msg, str("emoji"), true, "thread", t.ID, t.Title); err2 != nil {
				return "", err
			}
		}
		return `{"ok":true}`, nil
	case "memory_brief":
		return s.memoryBrief(ctx, t.ProjectID, &t, true), nil
	case "memory_search":
		return outErr(s.memorySearch(ctx, t.ProjectID, &t, args))
	case "memory_get":
		return outErr(s.memoryGet(ctx, t.ProjectID, &t, args))
	case "memory_propose":
		return outErr(s.memoryPropose(ctx, r, t, args))
	case "state_get":
		return s.stateBoard(ctx, t.ProjectID, &t), nil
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
		s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: r.ID + ":plan", Body: &pb.StreamEvent_Plan{Plan: &pb.PlanUpdate{Steps: steps}}})
		s.keepPlan(ctx, t, steps)
		return `{"ok":true}`, nil
	case "report_output":
		o := &pb.Output{Id: ids.New("out"), Kind: str("kind"), Name: str("name"), Url: str("url")}
		if o.Kind == "" {
			o.Kind = "link"
		}
		if p, ok := strings.CutPrefix(o.Url, "project:"); ok {
			// The daemon put it in the project's files; it arrives there with the turn's other changes.
			o.File = &pb.FileRef{Path: p, Mime: fileMime(p)}
		}
		s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
		return `{"ok":true}`, nil
	}
	return "", wire.Errf("not_found", "unknown agent tool %s", tool)
}

func anyStrings(v any) []string {
	arr, _ := v.([]any)
	var out []string
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func num(v any) float64 {
	f, _ := v.(float64)
	return f
}

// outErr turns a tool's result into its JSON text.
func outErr(v map[string]any, err error) (string, error) {
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(v)
	return string(b), err
}
