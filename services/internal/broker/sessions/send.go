package sessions

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// send delivers one message from a thread: environment rules, inbound setting, loop limits, then the
// target's inbox (its running process, a new turn, or an Inbox card when it asks first).
func (s *Service) send(ctx context.Context, from store.Thread, args map[string]any) (string, error) {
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
		s.host.Wake(ctx, from.ProjectID, "thread.message", s.host.Envelope("thread.message", from.ID, "thread", "peer", from.Title, msg))
		return out(map[string]any{"msg_id": id, "status": "delivered"})
	}
	target, err := s.peer(ctx, from, to)
	if err != nil {
		return "", err
	}
	if mode == "steer" && pgval.Text(target.ParentID) != from.ID {
		return "", wire.Errf("forbidden", "only the coordinator, the parent thread or the person can steer")
	}
	// Environment rules: same environment may notify and ask; prod may only notify other environments; nothing
	// else crosses (capability calls are the way into prod).
	if fe, te := EnvOf(from), EnvOf(target); fe != te {
		if fe != "prod" || mode != "notify" {
			return "", wire.Errf("forbidden", "a %s thread may not %s a %s thread", fe, mode, te)
		}
	}
	inbound := s.inboundOf(ctx, target)
	if inbound == "refuse" {
		return "", wire.Errf("forbidden", "%q does not take messages from other threads", target.Title)
	}
	if n, _ := s.q.CountSentSince(ctx, store.CountSentSinceParams{FromThread: from.ID, CreatedAt: pgval.Tsz(time.Now().Add(-time.Minute))}); n >= sendsPerMinute {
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
		Mode: mode, Text: msg, ReplyTo: pgval.PText(replyTo), Hop: hop, State: state,
	})
	if err != nil {
		return "", err
	}
	s.host.Audit(ctx, "thread:"+from.ID, "session.send", map[string]string{"msg": m.ID, "to": target.ID, "mode": mode, "state": state})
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
		s.waits.mu.Lock()
		s.waits.replies[m.ID] = wait
		s.waits.mu.Unlock()
		defer func() {
			s.waits.mu.Lock()
			delete(s.waits.replies, m.ID)
			s.waits.mu.Unlock()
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

func (s *Service) showPeerMessage(ctx context.Context, from, to store.Thread, m store.PeerMessage) {
	pm := &pb.PeerMessage{FromThread: from.ID, FromTitle: from.Title, Trust: m.Trust, Text: m.Text, Id: m.ID, Mode: m.Mode,
		ReplyTo: pgval.Text(m.ReplyTo), ToThread: to.ID, ToTitle: to.Title}
	s.host.Emit(ctx, eventlog.ThreadStream(to.ID), &pb.StreamEvent{Id: "pm:" + m.ID, Body: &pb.StreamEvent_PeerMessage{PeerMessage: pm}})
}

// deliverPeerMessage shows the message on the target thread and hands it to the agent, unless the sender of the
// message it answers is waiting for it inline.
func (s *Service) deliverPeerMessage(ctx context.Context, from, to store.Thread, m store.PeerMessage) {
	s.showPeerMessage(ctx, from, to, m)
	if m.ReplyTo.Valid {
		s.waits.mu.Lock()
		ch := s.waits.replies[m.ReplyTo.String]
		s.waits.mu.Unlock()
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
	env, _ := json.Marshal(map[string]string{"from": from.ID, "msg": m.ID, "mode": m.Mode, "conv": m.ConvID, "trust": m.Trust, "reply_to": pgval.Text(m.ReplyTo)})
	s.hub.Deliver(ctx, to.ID, head+"\n"+m.Text+"\n"+string(env), "peer", m.Mode == "steer")
}

func (s *Service) holdPeerMessage(ctx context.Context, from, to store.Thread, m store.PeerMessage) {
	first, _, _ := strings.Cut(m.Text, "\n")
	ap := &pb.Approval{
		Id: ids.New("ap"), Project: to.ProjectID, Thread: to.ID, ThreadTitle: to.Title, Env: EnvOf(to), Action: "peer_message",
		Detail: m.Text, Why: first, Risk: "low", Status: "pending", Count: 1, FromThread: from.ID, FromTitle: from.Title,
		Facts:     []string{"msg " + m.ID, "conversation " + m.ConvID},
		CreatedMs: time.Now().UnixMilli(), ExpiresMs: time.Now().Add(7 * 24 * time.Hour).UnixMilli(),
	}
	if pr, err := s.q.GetProject(ctx, to.ProjectID); err == nil {
		ap.ProjectName = pr.Name
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, ThreadID: pgval.PText(to.ID), ProjectID: pgval.PText(to.ProjectID), Pattern: "peer|" + m.ID, Body: b,
		ExpiresAt: pgval.Tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		return
	}
	s.inbox.Publish(ctx, ap, store.Thread{})
}

// Decided: a held message you allowed is delivered (and, for "Allow this conversation", the rest of it too);
// one you denied is dropped.
func (s *Service) Decided(ctx context.Context, ap *pb.Approval, allowed bool, scope string) {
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
