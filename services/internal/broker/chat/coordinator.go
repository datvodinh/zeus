package chat

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/files"
	"example.com/app/services/internal/broker/inbox"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/broker/memory"
	"example.com/app/services/internal/broker/schedules"
	"example.com/app/services/internal/broker/sessions"
	"example.com/app/services/internal/broker/threads"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// Coordinator is the coordinator's side of the broker: its socket, the wake queue, its tools and the agents' tools
// that reach the chat, and the daily brief.
type Coordinator struct {
	q      *store.Queries
	log    *eventlog.Log
	lease  *lease.Leaser
	logger *slog.Logger
	token  string
	host   CoordinatorHost
	Parts

	mu       sync.Mutex
	coords   map[*coordSess]struct{}
	wakeKick chan struct{}
	inflight map[string]*coordSess // wake id -> coordinator running it
	// replied holds a *wakeReply per running wake that posted its reply with post_message.
	replied sync.Map
	// wakes holds a *wakeTurn per running wake: its kind, start and the read calls it used.
	wakes sync.Map
}

// Parts are the broker's parts the coordinator's tools work with.
type Parts struct {
	Hub       *threads.Hub
	Messages  *Messages
	Sessions  *sessions.Service
	Memory    *memory.Service
	Inbox     *inbox.Service
	Files     *files.Service
	Schedules *schedules.Service
	Logins    *logins.Service
}

// CoordinatorHost is what the coordinator needs from the rest of the broker.
type CoordinatorHost interface {
	Host
	Settings(ctx context.Context) *pb.Settings
	Usages(ctx context.Context) ([]*pb.Usage, error)
	Machines(ctx context.Context) ([]*pb.Machine, error)
}

func NewCoordinator(q *store.Queries, log *eventlog.Log, leaser *lease.Leaser, logger *slog.Logger, token string, parts Parts, host CoordinatorHost) *Coordinator {
	return &Coordinator{
		q: q, log: log, lease: leaser, logger: logger, token: token, host: host, Parts: parts,
		coords: map[*coordSess]struct{}{}, wakeKick: make(chan struct{}, 1), inflight: map[string]*coordSess{},
	}
}

var jsonOut = protojson.MarshalOptions{}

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

func plural(n int, w string) string {
	if n == 1 {
		return "1 " + w
	}
	return fmt.Sprintf("%d %ss", n, w)
}

func harnessOfLogin(login string) string {
	if i := strings.Index(login, ":"); i > 0 {
		return login[:i]
	}
	return login
}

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
func (s *Coordinator) budget(wake, tool string) error {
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

func (s *Coordinator) Serve(w http.ResponseWriter, r *http.Request) {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(tok), []byte(s.token)) != 1 {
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

func (s *Coordinator) kickWakes() {
	select {
	case s.wakeKick <- struct{}{}:
	default:
	}
}

// Wake queues one coordinator turn for a project.
func (s *Coordinator) Wake(ctx context.Context, project, kind, env string) {
	if _, err := s.q.EnqueueWake(ctx, store.EnqueueWakeParams{ID: ids.New("wk"), ProjectID: project, Kind: kind, Envelope: env}); err != nil {
		s.logger.Error("enqueue wake", "err", err)
		return
	}
	s.kickWakes()
}

// Loop hands queued wakes to a connected coordinator, one running wake per project.
func (s *Coordinator) Loop(ctx context.Context) {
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

func (s *Coordinator) pickCoordinator() *coordSess {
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
func (s *Coordinator) buildWake(ctx context.Context, w store.Wake) (*pb.Wake, error) {
	st := s.host.Settings(ctx)
	cs, _ := s.q.GetCoordinatorState(ctx, w.ProjectID)
	idx := int(cs.HostIndex)
	// Switch back to the primary once its limit has reset.
	if idx > 0 && cs.SwitchedUntil.Valid && time.Now().After(cs.SwitchedUntil.Time) {
		idx = 0
		cs.HostSession = ""
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: 0, HostSession: "", SwitchedUntil: pgtype.Timestamptz{}})
		h := st.CoordinatorHosts[0]
		s.host.Emit(ctx, eventlog.ChatStream(w.ProjectID), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{Harness: h.Harness, Model: h.Model, Reason: "limit reset"}}})
	}
	if idx >= len(st.CoordinatorHosts) {
		idx = 0
	}
	wk := &pb.Wake{
		Id: w.ID, Project: w.ProjectID, Kind: w.Kind, Envelope: w.Envelope, Host: st.CoordinatorHosts[idx], ResumeSession: cs.HostSession,
		TimeoutMs: turnLimit(w.Kind).Milliseconds(),
	}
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
func (s *Coordinator) contextPack(ctx context.Context, project string) (string, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Project: %s\n", pr.Name)
	if pr.Instructions != "" {
		fmt.Fprintf(&sb, "Instructions:\n%s\n", pr.Instructions)
	}
	sb.WriteString(s.Memory.Brief(ctx, project, nil, false))
	ts, _ := s.q.ListThreads(ctx, store.ListThreadsParams{ProjectID: project})
	if len(ts) > 0 {
		sb.WriteString("Threads:\n")
		for _, t := range ts {
			fmt.Fprintf(&sb, "- %s %q [%s] %s\n", t.ID, t.Title, t.State, t.Latest)
		}
	}
	if aps, err := s.Inbox.Pending(ctx); err == nil {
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
			fmt.Fprintf(&sb, "[%s %s] %s%s\n", ev.GetChatMessage().Author, ev.Id, ev.GetChatMessage().Text, MarksLine(ev))
		}
	}
	return sb.String(), nil
}
