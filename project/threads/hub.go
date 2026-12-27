package threads

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/seam"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/agents"
	"example.com/app/project/desktops"
	"example.com/app/project/files"
	"example.com/app/project/forge"
	"example.com/app/project/inbox"
	"example.com/app/project/journals"
	"example.com/app/project/memory"
	"example.com/app/project/nodes"
	"example.com/app/project/schedules"
	"example.com/app/project/state"
	"example.com/app/project/steps"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Hub is the work itself: a thread from its start, through placement on a computer, its runs and turns, to its end.
type Hub struct {
	q      *store.Queries
	pool   *pgxpool.Pool
	log    *eventlog.Log
	online *computers.Online
	logger *slog.Logger
	host   Host
	Parts

	mu           sync.Mutex
	screens      map[string]bool    // run -> live screen announced
	lastActivity map[string]string  // machine -> activity last sent to the fleet
	release      map[string]bool    // run -> place the thread again when it stops (its credential was revoked)
	elsewhere    map[string]float64 // login -> what it has cost today on your other computers (SpentElsewhere)

	unheard  journals.Unheard // the runs that heartbeats leave out (lost.go)
	runLogin sync.Map         // run id -> subscription | api_key (what its computer said with its usage)
	stateMu  sync.Mutex       // one thread record goes out at a time
	usageMu  sync.Mutex       // one usage meter goes out at a time
	placeMu  sync.Mutex       // one re-placement pass at a time
	threads  sync.Map         // thread id -> *sync.Mutex (alone)
}

// Parts are the broker's parts the hub works with.
type Parts struct {
	Agents      *agents.Service
	Checkpoints *Checkpoints
	Credentials seam.Credentials
	Desktops    *desktops.Service
	Files       *files.Service
	Forge       *forge.Service
	Inbox       *inbox.Service
	Journals    *journals.Service
	Logins      seam.Logins
	Memory      *memory.Service
	Models      seam.Models
	Nodes       *nodes.Service
	Schedules   *schedules.Service
	State       *state.Service
	Steps       *steps.Service
}

// Host is what the hub needs from the rest of the broker: the chat and coordinator side, agent sessions and the apps.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	// EmitWith is Emit with what also writes: both are stored or neither.
	EmitWith(ctx context.Context, stream string, ev *pb.StreamEvent, also func(*store.Queries) error) error
	Audit(ctx context.Context, actor, action string, detail any)
	Settings(ctx context.Context) *pb.Settings
	// DailyLimit is what a key may cost a day, 0 for any amount.
	DailyLimit(ctx context.Context) (float64, error)
	TimeZone(ctx context.Context) *time.Location
	// QueueWake has q store a wake for the project's coordinator, and KickWakes has it begin once that is so. Envelope is
	// the text it reads.
	QueueWake(ctx context.Context, q *store.Queries, project, kind, env string) error
	KickWakes()
	Envelope(kind, id, from, trust, name, text string) string
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error)
	ReplyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error)
	RunAgentTool(ctx context.Context, r store.Run, t store.Thread, c *pb.AgentToolCall) (string, error)
	SessionFinished(ctx context.Context, t store.Thread, summary string, parent bool)
	CaptionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent)
}

func NewHub(q *store.Queries, pool *pgxpool.Pool, log *eventlog.Log, online *computers.Online, logger *slog.Logger, parts Parts, host Host) *Hub {
	return &Hub{
		q: q, pool: pool, log: log, online: online, logger: logger, host: host, Parts: parts,
		screens: map[string]bool{}, lastActivity: map[string]string{}, release: map[string]bool{},
	}
}

// alone has one at a time say whether a thread runs, and where: who gives it a run, moves or ends that, or puts the
// thread to rest. Whoever holds it calls nothing that can come back here for this thread or for another one.
func (s *Hub) alone(thread string) (free func()) {
	mu, _ := s.threads.LoadOrStore(thread, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	return mu.(*sync.Mutex).Unlock
}

// ReleaseWhenStopped marks a run whose thread is placed again when the run stops (its credential was revoked).
func (s *Hub) ReleaseWhenStopped(run string) {
	s.mu.Lock()
	s.release[run] = true
	s.mu.Unlock()
}

var jsonOut = protojson.MarshalOptions{}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// ownRepo says whether a thread may work in repo: one of its project's repositories, since a repository belongs to
// one project. A project from before repositories, with none, names none.
func ownRepo(pr store.Project, repo string) bool {
	name := func(r string) string {
		return strings.ToLower(strings.Trim(strings.TrimSuffix(strings.TrimSpace(r), ".git"), "/"))
	}
	own := slices.DeleteFunc(append([]string{pr.Repository}, pr.Repos...), func(r string) bool { return name(r) == "" })
	return repo == "" || len(own) == 0 || slices.ContainsFunc(own, func(r string) bool { return name(r) == name(repo) })
}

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
	// Store, when set, stores the thread, as create does, together with what it is for.
	Store func(thread string, create func(*store.Queries) error) error
	// Who started it (coordinator | you; a schedule's run says so itself), and the person's chat messages it is for.
	By   string
	From []*pb.StartedFrom
}

// Start creates a thread, posts its card and places it.
func (s *Hub) Start(ctx context.Context, a StartArgs) (*pb.Thread, error) {
	if strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.Goal) == "" {
		return nil, bad("a thread needs a title and a goal")
	}
	// A script is a schedule's, and has no agent.
	if a.Harness != "" && !slices.Contains(agents.KnownHarnesses, a.Harness) && (a.Harness != "script" || a.ScheduleRun == "") {
		return nil, bad("there is no agent %q, only %s", a.Harness, strings.Join(agents.KnownHarnesses, ", "))
	}
	if a.Needs == nil {
		a.Needs = &pb.Needs{}
	}
	if a.Needs.Kind == "" {
		a.Needs.Kind = "code"
	}
	pr, err := s.q.GetProject(ctx, a.Project)
	if err != nil {
		return nil, err
	}
	if a.Needs.Repo == "" && len(pr.Repos) == 1 {
		a.Needs.Repo = pr.Repos[0]
	}
	if !ownRepo(pr, a.Needs.Repo) {
		return nil, bad("a thread works in its project's repository: %s is not %s's", a.Needs.Repo, pr.Name)
	}
	// No model given: the agent's model once placement picks the agent (see place).
	model := a.Model
	if model == "" && a.Harness != "" {
		model = s.ModelFor(ctx, a.Harness)
	}
	needs, _ := jsonOut.Marshal(a.Needs)
	id := ids.New("th")
	free := s.alone(id)
	defer free()
	var t store.Thread
	create := func(q *store.Queries) (err error) {
		t, err = q.CreateThread(ctx, store.CreateThreadParams{
			ID: id, ProjectID: a.Project, ParentID: pgval.PText(a.Parent), Title: a.Title, Goal: a.Goal, State: "working",
			Needs: needs, Harness: a.Harness, Provider: "", Model: model, ScheduleLabel: a.Label,
		})
		return err
	}
	if a.Store != nil {
		err = a.Store(id, create)
	} else {
		err = create(s.q)
	}
	if err != nil {
		return nil, err
	}
	tp := PB(t)
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: tp}}})
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: originID, Body: &pb.StreamEvent_ThreadOrigin{ThreadOrigin: &pb.ThreadOrigin{By: startedBy(a), From: a.From}}})
	if !a.Hidden {
		s.host.Emit(ctx, eventlog.ChatStream(a.Project), &pb.StreamEvent{Id: "card:" + t.ID, Body: &pb.StreamEvent_ThreadStarted{ThreadStarted: &pb.ThreadStarted{Thread: tp}}})
	}
	s.place(ctx, t, nil)
	if now, err := s.q.GetThread(ctx, t.ID); err == nil {
		t = now
	}
	return PB(t), nil
}
