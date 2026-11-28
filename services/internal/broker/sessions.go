package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// Session protocol: every thread is a session other threads in the project can find, message, spawn and wait on.
// The broker filters what each one sees, stamps the trust label, applies the environment rules and the loop limits,
// and keeps every message once.
const (
	maxRounds      = 5
	maxHops        = 4
	inboxCap       = 50
	sendsPerMinute = 10
	maxSpawnDepth  = 3
	maxStarted     = 8
	maxWait        = 300 * time.Second
	historyCut     = 4000
)

type sessionWaits struct {
	mu      sync.Mutex
	replies map[string]chan store.PeerMessage
	// waits: a thread waiting on sessions_wait, by the thread waiting.
	waits map[string]*spawnWait
}

type spawnWait struct {
	ids   []string
	timer *time.Timer
}

func (w *sessionWaits) init() {
	if w.replies == nil {
		w.replies = map[string]chan store.PeerMessage{}
		w.waits = map[string]*spawnWait{}
	}
}

func envOf(t store.Thread) string {
	if e := needsFromJSON(t.Needs).Env; e != "" {
		return e
	}
	return "dev"
}

func (s *Server) sessionStatus(ctx context.Context, t store.Thread) string {
	switch {
	case t.State == "needs_you":
		return "blocked"
	case t.State == "done":
		return "done"
	case t.State == "failed":
		return "failed"
	case t.State == "working" && t.InTurn:
		return "working"
	default:
		return "idle"
	}
}

// inboundOf is the thread's "Messages from threads": its own setting, else its environment's (accept by default).
func (s *Server) inboundOf(ctx context.Context, t store.Thread) string {
	if t.Inbound != "" {
		return t.Inbound
	}
	env := envOf(t)
	if v := s.settings(ctx).EnvInbound[env]; v != "" {
		return v
	}
	return "accept"
}

func inboundRank(v string) int {
	return map[string]int{"accept": 0, "ask": 1, "refuse": 2}[v]
}

// setThreadInbound: you may set anything; the coordinator may only tighten.
func (s *Server) setThreadInbound(ctx context.Context, thread, inbound, by string) error {
	if inbound != "" && inbound != "accept" && inbound != "ask" && inbound != "refuse" {
		return bad("inbound is accept, ask or refuse")
	}
	t, err := s.q.GetThread(ctx, thread)
	if err != nil {
		return wire.Errf("not_found", "no such thread")
	}
	if by == "coordinator" {
		next := inbound
		if next == "" {
			next = s.inboundOf(ctx, store.Thread{Needs: t.Needs})
		}
		if inboundRank(next) < inboundRank(s.inboundOf(ctx, t)) {
			return wire.Errf("forbidden", "only the person can loosen who may message a thread")
		}
	}
	t, err = s.q.SetThreadInbound(ctx, store.SetThreadInboundParams{ID: t.ID, Inbound: inbound})
	if err != nil {
		return err
	}
	s.audit(ctx, by, "thread.inbound", map[string]string{"thread": t.ID, "inbound": inbound})
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: threadPB(t)}}})
	return nil
}

func (s *Server) ancestors(ctx context.Context, t store.Thread) []string {
	var out []string
	for t.ParentID.Valid && len(out) < 16 {
		out = append(out, t.ParentID.String)
		p, err := s.q.GetThread(ctx, t.ParentID.String)
		if err != nil {
			break
		}
		t = p
	}
	return out
}

// visibleTo: may thread from see thread to? Per project: tree (its own spawns and its parents), env (same
// environment, the default) or project.
func (s *Server) visibleTo(ctx context.Context, from, to store.Thread) bool {
	if from.ProjectID != to.ProjectID || from.ID == to.ID {
		return false
	}
	mode := "env"
	if pr, err := s.q.GetProject(ctx, from.ProjectID); err == nil && pr.SessionVisibility != "" {
		mode = pr.SessionVisibility
	}
	switch mode {
	case "project":
		return true
	case "tree":
		return slices.Contains(s.ancestors(ctx, to), from.ID) || slices.Contains(s.ancestors(ctx, from), to.ID)
	default:
		return envOf(from) == envOf(to)
	}
}

// finished: resolved or failed, whatever its process is doing. A message to it is kept and shown, not woken on.
// An idle thread (between turns, process open or closed) is woken.
func (s *Server) finished(_ context.Context, t store.Thread) bool {
	return t.State == "done" || t.State == "failed"
}

func (s *Server) sessionCard(ctx context.Context, t store.Thread) map[string]any {
	n := needsFromJSON(t.Needs)
	card := map[string]any{
		"id": t.ID, "name": t.Title, "kind": n.Kind, "env": envOf(t), "thread": t.ID, "goal": t.Goal,
		"status": s.sessionStatus(ctx, t), "updated_at": t.UpdatedAt.Time.UTC().Format(time.RFC3339),
	}
	if t.State == "paused" {
		card["paused_reason"] = threadPB(t).PauseReason
	}
	skills := []string{}
	var r store.Run
	var err error
	if r, err = s.q.ActiveRunForThread(ctx, t.ID); err != nil {
		r, err = s.q.LastRunForThread(ctx, t.ID)
	}
	if err == nil && r.MachineID.Valid {
		if m, err := s.q.GetMachine(ctx, r.MachineID.String); err == nil {
			card["machine"] = map[string]string{"id": m.ID, "os": m.Os}
			skills = append(skills, factsOf(m).Apps...)
		}
	}
	if n.Repo != "" {
		skills = append(skills, "git:"+n.Repo)
	}
	card["skills"] = skills
	inbound := map[string]string{"accept": "accept", "ask": "hold", "refuse": "refuse"}[s.inboundOf(ctx, t)]
	modes := []string{"notify", "ask"}
	if inbound == "refuse" {
		modes = []string{}
	}
	card["accepts"] = map[string]any{"inbound": inbound, "modes": modes}
	return card
}

// sessionTool runs one of the session protocol's agent tools for the calling thread.
func (s *Server) sessionTool(ctx context.Context, r store.Run, t store.Thread, tool string, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	out := func(v any) (string, error) { b, _ := json.Marshal(v); return string(b), nil }
	switch tool {
	case "sessions_list":
		ts, err := s.q.ListProjectThreads(ctx, t.ProjectID)
		if err != nil {
			return "", err
		}
		limit := int(num(args["limit"]))
		if limit <= 0 || limit > 200 {
			limit = 50
		}
		start, _ := strconv.Atoi(str("cursor"))
		q := strings.ToLower(str("text"))
		cards := []map[string]any{}
		seen := 0
		next := ""
		for _, o := range ts {
			if !s.visibleTo(ctx, t, o) {
				continue
			}
			c := s.sessionCard(ctx, o)
			if e := str("env"); e != "" && c["env"] != e {
				continue
			}
			if k := str("kind"); k != "" && c["kind"] != k {
				continue
			}
			if st := str("status"); st != "" && c["status"] != st {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(o.Title+" "+o.Goal), q) {
				continue
			}
			seen++
			if seen <= start {
				continue
			}
			if len(cards) == limit {
				next = strconv.Itoa(start + limit)
				break
			}
			cards = append(cards, c)
		}
		if start == 0 && (str("kind") == "" || str("kind") == "capability") {
			for _, m := range s.nodes.For(ctx, t) {
				if e := str("env"); e != "" && m.Env != e {
					continue
				}
				if q != "" && !strings.Contains(strings.ToLower(m.Name), q) {
					continue
				}
				cards = append(cards, s.nodes.Card(m))
			}
		}
		if start == 0 && str("kind") == "" || str("kind") == "coordinator" {
			cards = append([]map[string]any{{"id": "coordinator", "name": "Coordinator", "kind": "coordinator", "status": "working",
				"accepts": map[string]any{"inbound": "accept", "modes": []string{"notify", "ask"}}}}, cards...)
		}
		return out(map[string]any{"sessions": cards, "next_cursor": next})
	case "sessions_describe":
		o, err := s.peer(ctx, t, str("id"))
		if err != nil {
			return "", err
		}
		c := s.sessionCard(ctx, o)
		summary := ""
		if lr, err := s.q.LastRunForThread(ctx, o.ID); err == nil {
			summary = lr.Summary
			if summary == "" {
				summary = s.hub.LastAgentText(ctx, o.ID, lr.ID)
			}
		}
		c["summary"] = cut(summary)
		return out(c)
	case "sessions_history":
		o, err := s.peer(ctx, t, str("id"))
		if err != nil {
			return "", err
		}
		return s.sessionHistory(ctx, o, uint64(num(args["after_seq"])), int(num(args["limit"])), args["include_tools"] == true)
	case "sessions_send":
		return s.sessionSend(ctx, t, args)
	case "sessions_spawn":
		return s.sessionSpawn(ctx, t, args)
	case "sessions_wait":
		return s.sessionWait(ctx, t, args)
	}
	return "", wire.Errf("not_found", "unknown agent tool %s", tool)
}

func cut(s string) string {
	if len(s) > historyCut {
		return s[:historyCut] + "…"
	}
	return s
}

// peer is a session the caller may see.
func (s *Server) peer(ctx context.Context, from store.Thread, id string) (store.Thread, error) {
	o, err := s.q.GetThread(ctx, id)
	if err != nil || !s.visibleTo(ctx, from, o) {
		return store.Thread{}, wire.Errf("not_found", "no session %s that this thread can see", id)
	}
	return o, nil
}

func (s *Server) sessionHistory(ctx context.Context, o store.Thread, after uint64, limit int, tools bool) (string, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	evs, err := s.log.Since(ctx, eventlog.ThreadStream(o.ID), after, 5000)
	if err != nil {
		return "", err
	}
	type msg struct {
		Seq    uint64 `json:"seq"`
		From   string `json:"from"`
		Trust  string `json:"trust,omitempty"`
		Text   string `json:"text"`
		Status string `json:"status,omitempty"`
	}
	var msgs []*msg
	byID := map[string]*msg{}
	var next uint64
	for _, ev := range evs {
		var m *msg
		switch b := ev.Body.(type) {
		case *pb.StreamEvent_AgentMessage:
			if prev := byID[ev.Id]; prev != nil {
				if b.AgentMessage.Append {
					prev.Text += b.AgentMessage.Text
				} else {
					prev.Text = b.AgentMessage.Text
				}
				continue
			}
			m = &msg{Seq: ev.Seq, From: "agent", Text: b.AgentMessage.Text}
		case *pb.StreamEvent_UserMessage:
			m = &msg{Seq: ev.Seq, From: "human", Trust: "human", Text: b.UserMessage.Text}
		case *pb.StreamEvent_PeerMessage:
			m = &msg{Seq: ev.Seq, From: b.PeerMessage.FromThread, Trust: b.PeerMessage.Trust, Text: b.PeerMessage.Text}
		case *pb.StreamEvent_ToolCall:
			if !tools || b.ToolCall.Tool == nil {
				continue
			}
			if prev := byID[ev.Id]; prev != nil {
				prev.Status = b.ToolCall.Status
				continue
			}
			m = &msg{Seq: ev.Seq, From: "tool", Text: b.ToolCall.Tool.Title, Status: b.ToolCall.Status}
		default:
			continue
		}
		if len(msgs) == limit {
			next = m.Seq - 1
			break
		}
		msgs = append(msgs, m)
		if ev.Id != "" {
			byID[ev.Id] = m
		}
	}
	for _, m := range msgs {
		m.Text = cut(m.Text)
	}
	b, _ := json.Marshal(map[string]any{"session": o.ID, "messages": msgs, "next_seq": next})
	return string(b), nil
}

// sessionSend delivers one message from a thread: environment rules, inbound setting, loop limits, then the
// target's inbox (its running process, a new turn, or an Inbox card when it asks first).
func (s *Server) sessionSend(ctx context.Context, from store.Thread, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	out := func(v any) (string, error) { b, _ := json.Marshal(v); return string(b), nil }
	msg := str("text")
	mode := str("mode")
	if mode == "" {
		mode = "notify"
	}
	if mode != "notify" && mode != "ask" && mode != "steer" {
		return "", bad("mode is notify, ask or steer")
	}
	if msg == "" {
		return "", bad("text is empty")
	}
	to := str("to")
	if to == "coordinator" {
		if mode == "steer" {
			return "", wire.Errf("forbidden", "only the coordinator, the parent thread or the person can steer")
		}
		id := ids.New("pm")
		s.wake(ctx, from.ProjectID, "thread.message", envelope("thread.message", from.ID, "thread", "peer", from.Title, msg))
		return out(map[string]any{"msg_id": id, "status": "delivered"})
	}
	target, err := s.peer(ctx, from, to)
	if err != nil {
		return "", err
	}
	if mode == "steer" && text(target.ParentID) != from.ID {
		return "", wire.Errf("forbidden", "only the coordinator, the parent thread or the person can steer")
	}
	// Environment rules: same environment may notify and ask; prod may only notify other environments; nothing
	// else crosses (capability calls are the way into prod).
	if fe, te := envOf(from), envOf(target); fe != te {
		if fe != "prod" || mode != "notify" {
			return "", wire.Errf("forbidden", "a %s thread may not %s a %s thread", fe, mode, te)
		}
	}
	inbound := s.inboundOf(ctx, target)
	if inbound == "refuse" {
		return "", wire.Errf("forbidden", "%q does not take messages from other threads", target.Title)
	}
	if n, _ := s.q.CountSentSince(ctx, store.CountSentSinceParams{FromThread: from.ID, CreatedAt: tsz(time.Now().Add(-time.Minute))}); n >= sendsPerMinute {
		return "", wire.Errf("rate_limited", "too many messages this minute; wait and try again")
	}
	if n, _ := s.q.CountPendingInbox(ctx, target.ID); n >= inboxCap {
		return "", wire.Errf("rate_limited", "%q has %d messages waiting", target.Title, n)
	}
	hop := int32(1)
	var conv store.Conversation
	replyTo := str("reply_to")
	if replyTo != "" {
		orig, err := s.q.GetPeerMessage(ctx, replyTo)
		if err != nil || orig.ToThread != from.ID || orig.FromThread != target.ID {
			return "", bad("reply_to is not a message %q sent to this thread", target.Title)
		}
		if conv, err = s.q.GetConversation(ctx, orig.ConvID); err != nil {
			return "", err
		}
		hop = orig.Hop + 1
	} else if conv, err = s.q.CreateConversation(ctx, store.CreateConversationParams{ID: ids.New("cv"), ProjectID: from.ProjectID}); err != nil {
		return "", err
	}
	if conv.Closed {
		return out(map[string]any{"status": "closed", "reason": "this conversation has ended"})
	}
	if strings.EqualFold(msg, "SKIP") {
		_ = s.q.CloseConversation(ctx, conv.ID)
		return out(map[string]any{"status": "closed"})
	}
	if hop > maxHops {
		return "", wire.Errf("rate_limited", "this conversation is %d hops deep; report back instead", hop-1)
	}
	if last, err := s.q.LastPeerMessageBetween(ctx, store.LastPeerMessageBetweenParams{FromThread: from.ID, ToThread: target.ID}); err == nil && last.Text == msg {
		return out(map[string]any{"msg_id": last.ID, "status": "dropped", "reason": "identical to your last message"})
	}
	if mode == "ask" {
		if conv, err = s.q.BumpConversationRounds(ctx, conv.ID); err != nil {
			return "", err
		}
		if conv.Rounds > maxRounds {
			return "", wire.Errf("rate_limited", "this conversation reached %d rounds; report what you have to the coordinator", maxRounds)
		}
	}
	state := "delivered"
	switch {
	case s.finished(ctx, target):
		state = "stored"
	case inbound == "ask" && !conv.Allowed:
		state = "held"
	}
	m, err := s.q.CreatePeerMessage(ctx, store.CreatePeerMessageParams{
		ID: ids.New("pm"), ConvID: conv.ID, ProjectID: from.ProjectID, FromThread: from.ID, ToThread: target.ID, Trust: "peer",
		Mode: mode, Text: msg, ReplyTo: ptext(replyTo), Hop: hop, State: state,
	})
	if err != nil {
		return "", err
	}
	s.audit(ctx, "thread:"+from.ID, "session.send", map[string]string{"msg": m.ID, "to": target.ID, "mode": mode, "state": state})
	switch state {
	case "held":
		s.holdPeerMessage(ctx, from, target, m)
		return out(map[string]any{"msg_id": m.ID, "status": "held", "reason": fmt.Sprintf("%q asks the person before reading messages; it waits in their Inbox", target.Title)})
	case "stored":
		s.showPeerMessage(ctx, from, target, m)
		return out(map[string]any{"msg_id": m.ID, "status": "stored", "reason": fmt.Sprintf("%q is %s; the message is kept but does not wake it", target.Title, map[string]string{"done": "resolved", "failed": "failed"}[target.State])})
	}
	var wait chan store.PeerMessage
	waitS := time.Duration(num(args["wait_s"])) * time.Second
	if waitS > maxWait {
		waitS = maxWait
	}
	if mode == "ask" && waitS > 0 {
		wait = make(chan store.PeerMessage, 1)
		s.sw.mu.Lock()
		s.sw.init()
		s.sw.replies[m.ID] = wait
		s.sw.mu.Unlock()
		defer func() {
			s.sw.mu.Lock()
			delete(s.sw.replies, m.ID)
			s.sw.mu.Unlock()
		}()
	}
	s.deliverPeerMessage(ctx, from, target, m)
	if wait == nil {
		return out(map[string]any{"msg_id": m.ID, "status": "delivered"})
	}
	select {
	case rep := <-wait:
		return out(map[string]any{"msg_id": m.ID, "status": "replied", "reply": map[string]string{"msg_id": rep.ID, "from": rep.FromThread, "text": rep.Text}})
	case <-time.After(waitS):
		return out(map[string]any{"msg_id": m.ID, "status": "pending", "reason": "no reply yet; it will arrive as a message with reply_to " + m.ID})
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *Server) showPeerMessage(ctx context.Context, from, to store.Thread, m store.PeerMessage) {
	pm := &pb.PeerMessage{FromThread: from.ID, FromTitle: from.Title, Trust: m.Trust, Text: m.Text, Id: m.ID, Mode: m.Mode,
		ReplyTo: text(m.ReplyTo), ToThread: to.ID, ToTitle: to.Title}
	s.emit(ctx, eventlog.ThreadStream(to.ID), &pb.StreamEvent{Id: "pm:" + m.ID, Body: &pb.StreamEvent_PeerMessage{PeerMessage: pm}})
}

// deliverPeerMessage shows the message on the target thread and hands it to the agent, unless the sender of the
// message it answers is waiting for it inline.
func (s *Server) deliverPeerMessage(ctx context.Context, from, to store.Thread, m store.PeerMessage) {
	s.showPeerMessage(ctx, from, to, m)
	if m.ReplyTo.Valid {
		s.sw.mu.Lock()
		s.sw.init()
		ch := s.sw.replies[m.ReplyTo.String]
		s.sw.mu.Unlock()
		if ch != nil {
			select {
			case ch <- m:
				return
			default:
			}
		}
	}
	head := fmt.Sprintf("From thread %q (session %s, msg %s, %s).", from.Title, from.ID, m.ID, m.Mode)
	switch {
	case m.Mode == "ask":
		head += fmt.Sprintf(" It expects a reply: sessions_send to=%q reply_to=%q (or text SKIP to end the conversation).", from.ID, m.ID)
	case m.ReplyTo.Valid:
		head += " This answers your message " + m.ReplyTo.String + "."
	}
	env, _ := json.Marshal(map[string]string{"from": from.ID, "msg": m.ID, "mode": m.Mode, "conv": m.ConvID, "trust": m.Trust, "reply_to": text(m.ReplyTo)})
	s.hub.Deliver(ctx, to.ID, head+"\n"+m.Text+"\n"+string(env), "peer", m.Mode == "steer")
}

func (s *Server) holdPeerMessage(ctx context.Context, from, to store.Thread, m store.PeerMessage) {
	first, _, _ := strings.Cut(m.Text, "\n")
	ap := &pb.Approval{
		Id: ids.New("ap"), Project: to.ProjectID, Thread: to.ID, ThreadTitle: to.Title, Env: envOf(to), Action: "peer_message",
		Detail: m.Text, Why: first, Risk: "low", Status: "pending", Count: 1, FromThread: from.ID, FromTitle: from.Title,
		Facts:     []string{"msg " + m.ID, "conversation " + m.ConvID},
		CreatedMs: time.Now().UnixMilli(), ExpiresMs: time.Now().Add(7 * 24 * time.Hour).UnixMilli(),
	}
	if pr, err := s.q.GetProject(ctx, to.ProjectID); err == nil {
		ap.ProjectName = pr.Name
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, ThreadID: ptext(to.ID), ProjectID: ptext(to.ProjectID), Pattern: "peer|" + m.ID, Body: b,
		ExpiresAt: tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		return
	}
	s.inbox.Publish(ctx, ap, store.Thread{})
}

// peerDecided: a held message you allowed is delivered (and, for "Allow this conversation", the rest of it too);
// one you denied is dropped.
func (s *Server) peerDecided(ctx context.Context, ap *pb.Approval, allowed bool, scope string) {
	var msgID, convID string
	for _, f := range ap.Facts {
		if v, ok := strings.CutPrefix(f, "msg "); ok {
			msgID = v
		}
		if v, ok := strings.CutPrefix(f, "conversation "); ok {
			convID = v
		}
	}
	m, err := s.q.GetPeerMessage(ctx, msgID)
	if err != nil || m.State != "held" {
		return
	}
	if !allowed {
		_ = s.q.SetPeerMessageState(ctx, store.SetPeerMessageStateParams{ID: m.ID, State: "refused"})
		return
	}
	if scope == "conversation" && convID != "" {
		_ = s.q.AllowConversation(ctx, convID)
	}
	_ = s.q.SetPeerMessageState(ctx, store.SetPeerMessageStateParams{ID: m.ID, State: "delivered"})
	from, err1 := s.q.GetThread(ctx, m.FromThread)
	to, err2 := s.q.GetThread(ctx, m.ToThread)
	if err1 == nil && err2 == nil {
		s.deliverPeerMessage(ctx, from, to, m)
	}
}

// sessionSpawn starts a sub-thread of the caller; it reports back once when it finishes.
func (s *Server) sessionSpawn(ctx context.Context, parent store.Thread, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	goal := str("goal")
	if goal == "" {
		return "", bad("goal is empty")
	}
	if depth := len(s.ancestors(ctx, parent)) + 1; depth >= maxSpawnDepth {
		return "", &wire.Error{Code: "forbidden", Reason: "depth", Counts: map[string]int32{"depth": int32(depth), "limit": maxSpawnDepth},
			Message: fmt.Sprintf("threads you start can start threads at most %d deep; do this part yourself", maxSpawnDepth)}
	}
	if n, _ := s.q.CountOpenStarted(ctx, ptext(parent.ID)); n >= maxStarted {
		return "", &wire.Error{Code: "forbidden", Reason: "per_thread", Counts: map[string]int32{"open": n, "limit": maxStarted},
			Message: fmt.Sprintf("you already have %d open threads you started; wait for one or do this part yourself", n)}
	}
	needs := &pb.Needs{}
	if n, ok := args["needs"]; ok {
		b, _ := json.Marshal(n)
		_ = jsonIn.Unmarshal(b, needs)
	}
	pn := needsFromJSON(parent.Needs)
	if needs.Env == "" {
		needs.Env = pn.Env
	}
	if needs.Env != pn.Env {
		return "", wire.Errf("forbidden", "a %s thread may not start work in %s", pn.Env, needs.Env)
	}
	if needs.Repo == "" {
		needs.Repo = pn.Repo
	}
	title := str("title")
	if title == "" {
		title = titleOf(goal)
	}
	full := goal
	if str("context") == "fork" {
		full += s.contextFrom(ctx, parent, "the thread that started this one")
	}
	visible := true
	if v, ok := args["visible"].(bool); ok {
		visible = v
	}
	th, err := s.hub.Start(ctx, startThreadArgs{Project: parent.ProjectID, Parent: parent.ID, Title: title, Goal: full, Needs: needs,
		Harness: str("harness"), Model: str("model"), Hidden: !visible})
	if err != nil {
		return "", err
	}
	s.wake(ctx, parent.ProjectID, "thread.spawned", envelope("thread.spawned", th.Id, "thread", "relay", parent.Title, "started thread "+th.Title))
	b, _ := json.Marshal(map[string]string{"session_id": th.Id, "status": "queued"})
	return string(b), nil
}

// threadSpawn is New Thread in a thread's menu: an ordinary thread whose brief carries the source thread's goal and
// latest summary. It has no parent, so nothing reports back and no limit applies.
func (s *Server) threadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error) {
	goal := strings.TrimSpace(ts.Goal)
	if ts.FromThread == "" {
		return s.threadStartIn(ctx, who, ts, goal)
	}
	from, err := s.q.GetThread(ctx, ts.FromThread)
	if err != nil {
		return nil, wire.Errf("not_found", "no such thread")
	}
	if goal == "" {
		return nil, bad("say what the new thread should do")
	}
	title := strings.TrimSpace(ts.Title)
	if title == "" {
		title = titleOf(goal)
	}
	th, err := s.hub.Start(ctx, startThreadArgs{Project: from.ProjectID, Title: title, Goal: goal + s.contextFrom(ctx, from, "the thread this one was started from"), Needs: ts.Needs})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, who, "thread.spawn", map[string]string{"thread": th.Id, "from": from.ID})
	s.wake(ctx, from.ProjectID, "thread.spawned", envelope("thread.spawned", th.Id, "thread", "relay", th.Title, "the person started this thread from "+from.Title))
	return s.threadDetail(ctx, th.Id)
}

// threadStartIn starts a thread in a project from its first message (the Overview's New thread): placed like any other,
// named after the goal, and the coordinator hears that you started it.
func (s *Server) threadStartIn(ctx context.Context, who string, ts *pb.ThreadSpawn, goal string) (*pb.ThreadDetail, error) {
	if _, err := s.q.GetProject(ctx, ts.Project); err != nil {
		return nil, wire.Errf("not_found", "no such project")
	}
	if goal == "" {
		return nil, bad("say what the new thread should do")
	}
	title := strings.TrimSpace(ts.Title)
	if title == "" {
		title = titleOf(goal)
	}
	th, err := s.hub.Start(ctx, startThreadArgs{Project: ts.Project, Title: title, Goal: goal, Needs: ts.Needs})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, who, "thread.spawn", map[string]string{"thread": th.Id, "project": ts.Project})
	s.wake(ctx, ts.Project, "thread.spawned", envelope("thread.spawned", th.Id, "thread", "relay", th.Title, "the person started this thread from the Overview"))
	return s.threadDetail(ctx, th.Id)
}

// contextFrom is the paragraph a new thread's brief gets about the thread it came from.
func (s *Server) contextFrom(ctx context.Context, t store.Thread, what string) string {
	out := "\n\nContext from " + what + " (" + t.Title + "). Its goal: " + cut(t.Goal)
	if lr, err := s.q.LastRunForThread(ctx, t.ID); err == nil {
		if sum := s.hub.LastAgentText(ctx, t.ID, lr.ID); sum != "" {
			out += "\nWhere it is: " + cut(sum)
		}
	}
	return out
}

// titleOf is a goal's first sentence, cut to 60 characters.
func titleOf(goal string) string {
	t := goal
	if i := strings.IndexAny(t, ".\n"); i > 0 {
		t = t[:i]
	}
	if len(t) > 60 {
		t = t[:60]
	}
	return t
}

// sessionWait: the caller ends its turn; the broker wakes it with the first finished result, or a timeout notice.
func (s *Server) sessionWait(ctx context.Context, t store.Thread, args map[string]any) (string, error) {
	want := anyStrings(args["ids"])
	if len(want) == 0 {
		return "", bad("ids is empty")
	}
	for _, id := range want {
		o, err := s.peer(ctx, t, id)
		if err != nil {
			return "", err
		}
		if st := s.sessionStatus(ctx, o); st == "done" || st == "failed" || (st == "idle" && o.State != "paused") {
			b, _ := json.Marshal(map[string]string{"status": "finished", "id": o.ID, "state": st, "summary": cut(s.hub.LastSummary(ctx, o.ID))})
			return string(b), nil
		}
	}
	timeout := time.Duration(num(args["timeout_s"])) * time.Second
	if timeout <= 0 || timeout > 24*time.Hour {
		timeout = time.Hour
	}
	w := &spawnWait{ids: want}
	tid := t.ID
	w.timer = time.AfterFunc(timeout, func() {
		s.sw.mu.Lock()
		cur := s.sw.waits[tid]
		if cur == w {
			delete(s.sw.waits, tid)
		}
		s.sw.mu.Unlock()
		if cur == w {
			s.hub.Deliver(context.Background(), tid, fmt.Sprintf("sessions_wait timed out after %s; still running: %s", timeout, strings.Join(want, ", ")), "system", false)
		}
	})
	s.sw.mu.Lock()
	s.sw.init()
	if old := s.sw.waits[tid]; old != nil {
		old.timer.Stop()
	}
	s.sw.waits[tid] = w
	s.sw.mu.Unlock()
	return `{"status":"waiting","note":"End your turn now; you will be woken when one of them finishes."}`, nil
}

// waitersFor: threads waiting on finished, removed from the wait list.
func (s *Server) waitersFor(finished string) []string {
	s.sw.mu.Lock()
	defer s.sw.mu.Unlock()
	var out []string
	for tid, w := range s.sw.waits {
		if slices.Contains(w.ids, finished) {
			w.timer.Stop()
			delete(s.sw.waits, tid)
			out = append(out, tid)
		}
	}
	return out
}

// sessionFinished tells anyone waiting on it, and the parent when its turn ended (not again when it is resolved).
func (s *Server) sessionFinished(ctx context.Context, t store.Thread, summary string, parent bool) {
	st := s.sessionStatus(ctx, t)
	tail, _ := json.Marshal(map[string]string{"finished": t.ID, "state": st})
	note := fmt.Sprintf("Sub-thread %q (%s) finished: %s\n%s", t.Title, t.ID, summary, tail)
	waiting := s.waitersFor(t.ID)
	if parent && t.ParentID.Valid && !slices.Contains(waiting, t.ParentID.String) {
		s.hub.Deliver(ctx, t.ParentID.String, note, "system", false)
	}
	for _, w := range waiting {
		s.hub.Deliver(ctx, w, fmt.Sprintf("sessions_wait: %q (%s) %s: %s\n%s", t.Title, t.ID, st, summary, tail), "system", false)
	}
}
