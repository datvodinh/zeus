package sessions

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// Tool runs one of the session protocol's agent tools for the calling thread.
func (s *Service) Tool(ctx context.Context, _ store.Run, t store.Thread, tool string, args map[string]any) (string, error) {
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
			if !s.VisibleTo(ctx, t, o) {
				continue
			}
			c := s.card(ctx, o)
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
			cards = append([]map[string]any{{
				"id": "coordinator", "name": "Coordinator", "kind": "coordinator", "status": "working",
				"accepts": map[string]any{"inbound": "accept", "modes": []string{"notify", "ask"}},
			}}, cards...)
		}
		return out(map[string]any{"sessions": cards, "next_cursor": next})
	case "sessions_describe":
		o, err := s.peer(ctx, t, str("id"))
		if err != nil {
			return "", err
		}
		c := s.card(ctx, o)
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
		return s.history(ctx, o, uint64(num(args["after_seq"])), int(num(args["limit"])), args["include_tools"] == true)
	case "sessions_send":
		return s.send(ctx, t, args)
	case "sessions_spawn":
		return s.spawn(ctx, t, args)
	case "sessions_wait":
		return s.wait(ctx, t, args)
	}
	return "", wire.Errf("not_found", "unknown agent tool %s", tool)
}

func (s *Service) history(ctx context.Context, o store.Thread, after uint64, limit int, tools bool) (string, error) {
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
