package threads

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/agents"
	"example.com/app/services/internal/broker/credentials"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/desktops"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/forge"
	"example.com/app/services/internal/broker/inbox"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/broker/memory"
	"example.com/app/services/internal/broker/models"
	"example.com/app/services/internal/broker/nodes"
	"example.com/app/services/internal/broker/schedules"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// Hub is the work itself: a thread from its start, through placement on a computer, its runs and turns, to its end.
type Hub struct {
	q      *store.Queries
	pool   *pgxpool.Pool
	log    *eventlog.Log
	lease  *lease.Leaser
	online *fleet.Online
	logger *slog.Logger
	host   Host
	Parts

	mu           sync.Mutex
	screens      map[string]bool    // run -> live screen announced
	lastActivity map[string]string  // machine -> activity last sent to the fleet
	release      map[string]bool    // run -> place the thread again when it stops (its credential was revoked)
	held         map[string][]input // run -> messages waiting until the run can take them (held.go)
	missing      map[string]int     // running run -> heartbeats in a row its computer did not list it (lost.go)

	runLogin sync.Map   // run id -> subscription | api_key (from its last lease)
	stateMu  sync.Mutex // one thread record goes out at a time
	placeMu  sync.Mutex // one re-placement pass at a time
	turns    sync.Map   // run id -> *turnState
	batches  sync.Map   // run id -> *sync.Mutex: one batch of a run's events is stored at a time
}

// Parts are the broker's parts the hub works with.
type Parts struct {
	Agents      *agents.Service
	Checkpoints *Checkpoints
	Credentials *credentials.Service
	Desktops    *desktops.Service
	Forge       *forge.Service
	Inbox       *inbox.Service
	Logins      *logins.Service
	Memory      *memory.Service
	Models      *models.Service
	Nodes       *nodes.Service
	Schedules   *schedules.Service
	Steps       *Steps
}

// Host is what the hub needs from the rest of the broker: the chat and coordinator side, agent sessions and the apps.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	Settings(ctx context.Context) *pb.Settings
	// Wake queues a wake for the project's coordinator; Envelope is the text it reads.
	Wake(ctx context.Context, project, kind, env string)
	Envelope(kind, id, from, trust, name, text string) string
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error)
	ReplyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error)
	RunAgentTool(ctx context.Context, r store.Run, t store.Thread, tool, argsJSON string) (string, error)
	SessionFinished(ctx context.Context, t store.Thread, summary string, parent bool)
	CaptionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent)
}

func NewHub(q *store.Queries, pool *pgxpool.Pool, log *eventlog.Log, leaser *lease.Leaser, online *fleet.Online, logger *slog.Logger, parts Parts, host Host) *Hub {
	return &Hub{
		q: q, pool: pool, log: log, lease: leaser, online: online, logger: logger, host: host, Parts: parts,
		screens: map[string]bool{}, lastActivity: map[string]string{}, release: map[string]bool{},
		held: map[string][]input{}, missing: map[string]int{},
	}
}

// ReleaseWhenStopped marks a run whose thread is placed again when the run stops (its credential was revoked).
func (s *Hub) ReleaseWhenStopped(run string) {
	s.mu.Lock()
	s.release[run] = true
	s.mu.Unlock()
}

// turnState knows whether a run is mid-turn and how many of your messages are queued behind the current turn,
// so a turn that ends with more queued does not report the thread done.
type turnState struct {
	mu     sync.Mutex
	inTurn bool
	queued int
}

func (s *Hub) turnOf(run string) *turnState {
	v, _ := s.turns.LoadOrStore(run, &turnState{inTurn: true})
	return v.(*turnState)
}

var jsonOut = protojson.MarshalOptions{}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

func harnessOfLogin(login string) string {
	if i := strings.Index(login, ":"); i > 0 {
		return login[:i]
	}
	return login
}

// StartArgs is what the coordinator's start_thread asks for.
type StartArgs struct {
	Project string
	Parent  string
	Title   string
	Goal    string
	Needs   *pb.Needs
	Harness string
	Model   string
	Label   string
	// Set when a schedule started it. Hidden threads (scripts) post no card and wake no coordinator.
	ScheduleRun string
	Hidden      bool
}

// Start creates a thread, posts its card and places it.
func (s *Hub) Start(ctx context.Context, a StartArgs) (*pb.Thread, error) {
	if strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.Goal) == "" {
		return nil, bad("a thread needs a title and a goal")
	}
	if a.Needs == nil {
		a.Needs = &pb.Needs{}
	}
	if a.Needs.Kind == "" {
		a.Needs.Kind = "code"
	}
	if pr, err := s.q.GetProject(ctx, a.Project); err == nil {
		if a.Needs.Env == "" {
			a.Needs.Env = pr.Env
		}
		if a.Needs.Repo == "" && len(pr.Repos) == 1 {
			a.Needs.Repo = pr.Repos[0]
		}
	}
	if a.Needs.Env == "" {
		a.Needs.Env = "dev"
	}
	// No model given: the agent's model once placement picks the agent (see place).
	model := a.Model
	if model == "" && a.Harness != "" {
		model = s.ModelFor(ctx, a.Harness)
	}
	needs, _ := jsonOut.Marshal(a.Needs)
	t, err := s.q.CreateThread(ctx, store.CreateThreadParams{
		ID: ids.New("th"), ProjectID: a.Project, ParentID: pgval.PText(a.Parent), Title: a.Title, Goal: a.Goal, State: "working",
		Needs: needs, Harness: a.Harness, Provider: "", Model: model, ScheduleLabel: a.Label,
	})
	if err != nil {
		return nil, err
	}
	tp := PB(t)
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: tp}}})
	if !a.Hidden {
		s.host.Emit(ctx, eventlog.ChatStream(a.Project), &pb.StreamEvent{Id: "card:" + t.ID, Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: tp}}})
	}
	if a.ScheduleRun != "" {
		_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: a.ScheduleRun, State: "running", ThreadID: pgval.PText(t.ID)})
	}
	s.Place(ctx, t, nil, "")
	t, _ = s.q.GetThread(ctx, t.ID)
	return PB(t), nil
}
