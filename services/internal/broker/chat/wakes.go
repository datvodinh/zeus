package chat

import (
	"context"
	"slices"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// handleCoord answers a coordinator method from the computer that runs the wake (FromMachine checked that).
func (s *Coordinator) handleCoord(ctx context.Context, machine string, req *pb.Request) (*pb.Response, error) {
	switch p := req.Params.(type) {
	case *pb.Request_WakeDone:
		s.wakeDone(ctx, p.WakeDone)
		return nil, nil
	case *pb.Request_LoginReport:
		s.Logins.CoordinatorReport(ctx, p.LoginReport)
		return nil, nil
	case *pb.Request_CoordTool:
		res, err := s.coordTool(ctx, p.CoordTool)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_CoordToolResult{CoordToolResult: &pb.CoordToolResult{ResultJson: res}}}, nil
	case *pb.Request_CoordEvents:
		s.coordEvents(ctx, machine, p.CoordEvents)
		return nil, nil
	case *pb.Request_LeaseGet:
		// The host's model login, for the host process only; "api_key" in kinds asks for the provider key.
		harness := firstOr(p.LeaseGet.Kinds, "claude-code")
		g, _ := s.lease.ModelLogin(ctx, harness, p.LeaseGet.Model, slices.Contains(p.LeaseGet.Kinds, "api_key"))
		l := &pb.Lease{Env: g.Env, ExpiresMs: g.Expires.UnixMilli(), Login: g.Login}
		// The subscription sign-in is kept on one of your computers, which seals it for the one running this turn.
		if d := s.online.Get(machine); d != nil && p.LeaseGet.Ref != "" {
			s.Logins.Lease(ctx, d, harness, p.LeaseGet.Model, p.LeaseGet.Ref, l)
		}
		return &pb.Response{Result: &pb.Response_Lease{Lease: l}}, nil
	}
	return nil, wire.Errf("forbidden", "%s is not a coordinator method", req.Method)
}

// coordEvents puts the host's live output into the project chat while the wake runs: thinking, tool calls, and its
// text as the coordinator's message, streamed by append. post_message calls show as the message they post. Once
// post_message has posted the reply (no thread_refs), later text in the wake is the host narrating what it did, not a
// message for the person, and is left out.
func (s *Coordinator) coordEvents(ctx context.Context, machine string, b *pb.CoordEvents) {
	if !s.runs(machine, b.Wake) {
		return
	}
	w, err := s.q.GetWake(ctx, b.Wake)
	if err != nil {
		return
	}
	out := liveChat(w.ID, b.Events, func() *wakeReply {
		if r, ok := s.replied.Load(w.ID); ok {
			return r.(*wakeReply)
		}
		return nil
	})
	if len(out) == 0 {
		return
	}
	if _, err := s.log.AppendMany(ctx, eventlog.ChatStream(w.ProjectID), out); err != nil {
		s.logger.Error("coordinator live events", "err", err)
	}
}

// coordWorking marks the project chat while a wake runs (the app's Thinking line before any output), one id per wake.
func (s *Coordinator) coordWorking(ctx context.Context, project, wake string, on bool) {
	state := "idle"
	if on {
		state = "running"
	}
	s.host.Emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Id: "coordinator:" + wake, Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: state}}})
}

func firstOr(xs []string, d string) string {
	if len(xs) > 0 {
		return xs[0]
	}
	return d
}

// wakeDone records the host session, or fails over to the next host on a limit or repeated error.
func (s *Coordinator) wakeDone(ctx context.Context, d *pb.WakeDone) {
	s.mu.Lock()
	delete(s.inflight, d.Wake)
	s.mu.Unlock()
	s.replied.Delete(d.Wake)
	turn, _ := s.wakes.LoadAndDelete(d.Wake)
	w, err := s.q.GetWake(ctx, d.Wake)
	if err != nil {
		return
	}
	s.Messages.SettleTags(ctx, w.ProjectID, w.ID)
	s.coordWorking(ctx, w.ProjectID, w.ID, false)
	cs, _ := s.q.GetCoordinatorState(ctx, w.ProjectID)
	switch d.Outcome {
	case "ok":
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "done"})
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: cs.HostIndex, HostSession: d.HostSession, SwitchedUntil: cs.SwitchedUntil})
		if t, ok := turn.(*wakeTurn); ok {
			s.host.Emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Id: "turn:" + w.ID, Turn: w.ID, Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{
				Reason: "completed", DurationMs: time.Since(t.start).Milliseconds(), Reads: t.reads.Load(),
			}}})
		}
	case "timed_out":
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
		if w.Kind == "chat.message" {
			s.host.Emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
				Text: "The coordinator ran out of time on this one. Ask again, or ask it to start a thread",
			}}})
		}
	case "limit", "error", "no_login":
		if d.Outcome == "error" && w.Attempts < 2 {
			_ = s.q.RequeueWake(ctx, w.ID)
			break
		}
		st := s.host.Settings(ctx)
		next := int(cs.HostIndex) + 1
		if next >= len(st.CoordinatorHosts) {
			_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
			text := "The coordinator can't answer right now: every host is at its limit"
			if d.Outcome == "no_login" {
				text = "The coordinator can't answer right now: no host has a login for its model"
			}
			s.host.Emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: text}}})
			break
		}
		until := time.Now().Add(time.Hour)
		if d.Usage != nil && d.Usage.ResetsMs > 0 {
			until = time.UnixMilli(d.Usage.ResetsMs)
		}
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: int32(next), HostSession: "", SwitchedUntil: pgval.Tsz(until)})
		h := st.CoordinatorHosts[next]
		hc := &pb.HostChanged{Harness: h.Harness, Model: h.Model, UntilMs: until.UnixMilli(), Reason: d.Outcome}
		if d.Outcome == "no_login" && int(cs.HostIndex) < len(st.CoordinatorHosts) {
			hc.SkippedModel = st.CoordinatorHosts[cs.HostIndex].Model
		}
		s.host.Emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: hc}})
		_ = s.q.RequeueWake(ctx, w.ID)
	default:
		_ = s.q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: "failed"})
	}
	s.kickWakes()
}
