// Package sessions is the session protocol: every thread is a session other threads in the project can find,
// message, spawn and wait on. The broker filters what each one sees, stamps the trust label, applies the environment
// rules and the loop limits, and keeps every message once.
package sessions

import (
	"context"
	"slices"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/inbox"
	"example.com/app/services/internal/broker/nodes"
	"example.com/app/services/internal/broker/threads"
	"example.com/app/services/internal/common/wire"
)

type Service struct {
	q     *store.Queries
	log   *eventlog.Log
	hub   *threads.Hub
	nodes *nodes.Service
	inbox *inbox.Service
	host  Host
	waits waits
}

// Host is what sessions need from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	Settings(ctx context.Context) *pb.Settings
	// Wake queues a wake for the project's coordinator; Envelope is the text it reads.
	Wake(ctx context.Context, project, kind, env string)
	Envelope(kind, id, from, trust, name, text string) string
}

func New(q *store.Queries, log *eventlog.Log, hub *threads.Hub, n *nodes.Service, in *inbox.Service, host Host) *Service {
	return &Service{
		q: q, log: log, hub: hub, nodes: n, inbox: in, host: host,
		waits: waits{replies: map[string]chan store.PeerMessage{}, waits: map[string]*spawnWait{}},
	}
}

var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

func anyStrings(v any) []string {
	list, _ := v.([]any)
	var out []string
	for _, x := range list {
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

func EnvOf(t store.Thread) string {
	if e := threads.NeedsFromJSON(t.Needs).Env; e != "" {
		return e
	}
	return "dev"
}

func (s *Service) status(_ context.Context, t store.Thread) string {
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
func (s *Service) inboundOf(ctx context.Context, t store.Thread) string {
	if t.Inbound != "" {
		return t.Inbound
	}
	env := EnvOf(t)
	if v := s.host.Settings(ctx).EnvInbound[env]; v != "" {
		return v
	}
	return "accept"
}

func inboundRank(v string) int {
	return map[string]int{"accept": 0, "ask": 1, "refuse": 2}[v]
}

// SetInbound: you may set anything; the coordinator may only tighten.
func (s *Service) SetInbound(ctx context.Context, thread, inbound, by string) error {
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
	s.host.Audit(ctx, by, "thread.inbound", map[string]string{"thread": t.ID, "inbound": inbound})
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: threads.PB(t)}}})
	return nil
}

func (s *Service) ancestors(ctx context.Context, t store.Thread) []string {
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

// VisibleTo: may thread from see thread to? Per project: tree (its own spawns and its parents), env (same
// environment, the default) or project.
func (s *Service) VisibleTo(ctx context.Context, from, to store.Thread) bool {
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
		return EnvOf(from) == EnvOf(to)
	}
}

// finished: resolved or failed, whatever its process is doing. A message to it is kept and shown, not woken on.
// An idle thread (between turns, process open or closed) is woken.
func (s *Service) finished(_ context.Context, t store.Thread) bool {
	return t.State == "done" || t.State == "failed"
}

func (s *Service) card(ctx context.Context, t store.Thread) map[string]any {
	n := threads.NeedsFromJSON(t.Needs)
	card := map[string]any{
		"id": t.ID, "name": t.Title, "kind": n.Kind, "env": EnvOf(t), "thread": t.ID, "goal": t.Goal,
		"status": s.status(ctx, t), "updated_at": t.UpdatedAt.Time.UTC().Format(time.RFC3339),
	}
	if t.State == "paused" {
		card["paused_reason"] = threads.PB(t).PauseReason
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
			skills = append(skills, fleet.FactsOf(m).Apps...)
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

// peer is a session the caller may see.
func (s *Service) peer(ctx context.Context, from store.Thread, id string) (store.Thread, error) {
	o, err := s.q.GetThread(ctx, id)
	if err != nil || !s.VisibleTo(ctx, from, o) {
		return store.Thread{}, wire.Errf("not_found", "no session %s that this thread can see", id)
	}
	return o, nil
}

func cut(s string) string {
	if len(s) > historyCut {
		return s[:historyCut] + "…"
	}
	return s
}
