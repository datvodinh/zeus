// Package side assembles the project side: the work and its records. Its features reach each other through this
// package's adapters and reach the control side (who you are, your computers, your secrets) only through Deps, so the
// broker and the computer that hosts a project can each run it.
package side

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/agents"
	"example.com/app/project/artifacts"
	"example.com/app/project/blob"
	"example.com/app/project/chat"
	"example.com/app/project/desktops"
	"example.com/app/project/files"
	"example.com/app/project/forge"
	"example.com/app/project/inbox"
	"example.com/app/project/journals"
	"example.com/app/project/late"
	"example.com/app/project/memory"
	"example.com/app/project/nodes"
	"example.com/app/project/projects"
	"example.com/app/project/schedules"
	"example.com/app/project/sessions"
	"example.com/app/project/state"
	"example.com/app/project/steps"
	"example.com/app/project/threads"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Config is the timing and limits of the project side.
type Config struct {
	// HandBack is how long a real screen you drive stays yours once the app goes quiet.
	HandBack                  time.Duration
	ApprovalTTL, QuestionWait time.Duration
	// Retention keeps raw deltas and terminal chunks this long.
	Retention                            time.Duration
	ScheduleJitter, ScheduleRetryBackoff time.Duration
	CheckpointMaxBytes                   int64
	CheckpointKeep                       time.Duration
	// PullPoll is how often an open pull request is asked about while an app shows a chat that names it, PullIdle
	// otherwise.
	PullPoll, PullIdle time.Duration
	// Core is the core that the agents of a new project use: 1, the durable one (docs/projects/durable-core), unless
	// AGENT_CORE is 0 in the environment.
	Core int32
}

// WithDefaults fills what is unset with the usual timings and limits.
func (c Config) WithDefaults() Config {
	set := func(d *time.Duration, v time.Duration) {
		if *d == 0 {
			*d = v
		}
	}
	set(&c.HandBack, 120*time.Second)
	set(&c.Retention, 30*24*time.Hour)
	set(&c.CheckpointKeep, 7*24*time.Hour)
	set(&c.PullPoll, time.Minute)
	set(&c.PullIdle, 10*time.Minute)
	set(&c.ApprovalTTL, 30*time.Minute)
	set(&c.QuestionWait, 2*time.Minute)
	set(&c.ScheduleJitter, time.Minute)
	set(&c.ScheduleRetryBackoff, 30*time.Second)
	if c.CheckpointMaxBytes == 0 {
		c.CheckpointMaxBytes = 200 << 20
	}
	if os.Getenv("AGENT_CORE") != "0" {
		c.Core = 1
	}
	return c
}

// Control is what the project side asks of the control side beyond the seam's services: your computers as the apps
// see them, and a push to your phone.
type Control interface {
	seam.Certs
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	Machines(ctx context.Context) ([]*pb.Machine, error)
	DecideMachine(ctx context.Context, who who.Identity, id, decision string) error
	// MachinesChanged sends these computers' rows to the apps again (empty ids are skipped).
	MachinesChanged(ctx context.Context, machines ...string)
	// SaveRule adds an "always allow" rule (its JSON) to the workspace's saved rules.
	SaveRule(ctx context.Context, rule []byte) error
	PushApproval(ap *pb.Approval)
	PushQuestion(q *pb.Question)
	// Projects are all your projects, wherever their records are; MessageProject hands the coordinator of one a
	// message from the coordinator of another.
	Projects(ctx context.Context) ([]seam.ProjectName, error)
	MessageProject(ctx context.Context, m seam.ProjectMessage) error
}

// Deps is everything the project side is built on.
type Deps struct {
	// ScheduleLate is told how late each due schedule fired; nil tells nobody.
	ScheduleLate func(time.Duration)
	Pool         *pgxpool.Pool
	Q            *store.Queries
	Log          *eventlog.Log
	Blobs        *blob.Store
	// Assets is the projects' bucket folders; nil keeps a project's binaries sealed blobs.
	Assets files.Assets
	Online *computers.Online
	Logger *slog.Logger

	Leases      seam.Leases
	Logins      seam.Logins
	Credentials seam.Credentials
	Models      seam.Models
	StepUp      seam.StepUp
	GitHub      seam.GitHub
	Control     Control
	// Elsewhere reaches the records other places hold, where there are any: nil on a computer, which knows only
	// its own.
	Elsewhere Elsewhere
}

// Elsewhere is the little the project side that shows screens needs from records it does not hold: a screen is a
// computer's, whichever place holds the thread that uses it.
type Elsewhere interface {
	// Run is a run and its thread from whichever place holds them.
	Run(ctx context.Context, id string) (store.Run, store.Thread, error)
	// Append has the place that holds stream append the event; false when no other place holds it.
	Append(ctx context.Context, stream string, ev *pb.StreamEvent) bool
}

// Side is the project side's features, built and wired.
type Side struct {
	Schedules   *schedules.Service
	Memory      *memory.Service
	Files       *files.Service
	Artifacts   *artifacts.Service
	Desktops    *desktops.Service
	Inbox       *inbox.Service
	Journals    *journals.Service
	Projects    *projects.Service
	Agents      *agents.Service
	Covers      *threads.Covers
	Steps       *steps.Service
	Checkpoints *threads.Checkpoints
	Nodes       *nodes.Service
	Forge       *forge.Service
	State       *state.Service
	Hub         *threads.Hub
	Sessions    *sessions.Service
	Messages    *chat.Messages
	Coordinator *chat.Coordinator
	Late        *late.Service

	cfg     Config
	pool    *pgxpool.Pool
	q       *store.Queries
	log     *eventlog.Log
	online  *computers.Online
	logger  *slog.Logger
	control Control
	stepUp  seam.StepUp
	blobs   *blob.Store
	// elsewhere is nil where no other place holds records.
	elsewhere Elsewhere
	// lastMemoryTick throttles the memory pass, lastFilesUpkeep the hourly files pass, lastFilesSync the files'
	// pass over the bucket folders, lastCompact the event compaction, lastOutbox the outbox's, lastStrays the threads'
	// that nobody works on (Tick's goroutine only).
	lastMemoryTick, lastFilesUpkeep, lastFilesSync, lastCompact, lastOutbox, lastStrays time.Time
	// retention is cfg's Retention, which Follow changes.
	retention atomic.Int64
	// filesEvery is how often files follow the bucket folders: cfg's PullPoll, which Follow changes, at most 2 minutes.
	filesEvery atomic.Int64
	// away are the computers that are waited for no more (StayAway).
	away atomic.Pointer[[]string]
}

// New builds the project side.
func New(cfg Config, d Deps) *Side {
	s := &Side{cfg: cfg, pool: d.Pool, q: d.Q, log: d.Log, online: d.Online, logger: d.Logger, control: d.Control, stepUp: d.StepUp, blobs: d.Blobs, elsewhere: d.Elsewhere, lastStrays: time.Now()}
	q, pool, online := d.Q, d.Pool, d.Online
	// The state writer reaches GitHub through Forge, which it asks for only when it writes.
	s.State = state.New(q, d.Logger, stateHost{s})
	s.Schedules = schedules.New(schedules.Config{Jitter: cfg.ScheduleJitter, RetryBackoff: cfg.ScheduleRetryBackoff, Late: d.ScheduleLate}, pool, q, d.Log, scheduleHost{s}, s.State, d.Logger)
	s.Memory = memory.New(q, d.Log, memoryHost{s}, s.State, d.Logger)
	s.Files = files.New(q, d.Blobs, filesHost{s}, stateFiles{s.State})
	if d.Assets != nil {
		s.Files.UseAssets(d.Assets)
	}
	s.Artifacts = artifacts.New(pool, q, d.Blobs, artifactsHost{filesHost{s}}, stateFiles{s.State}, d.Logger)
	s.Desktops = desktops.New(desktops.Config{HandBack: cfg.HandBack},
		q, d.StepUp, online, desktopsHost{s})
	s.Inbox = inbox.New(inbox.Config{ApprovalTTL: cfg.ApprovalTTL, QuestionWait: cfg.QuestionWait}, pool, q, d.Logger, inboxHost{s})
	s.Inbox.UsePolicyFiles(s.State)
	s.keepers()
	s.Projects = projects.New(q, d.Log, projectsHost{s}, cfg.Core)
	s.Agents = agents.New(q, agentsHost{s})
	s.Covers = threads.NewCovers(q, d.Blobs, d.Logger)
	s.Steps = steps.New(q, d.Log, d.Blobs, d.Logger)
	s.Checkpoints = threads.NewCheckpoints(threads.CheckpointConfig{MaxBytes: cfg.CheckpointMaxBytes, Keep: cfg.CheckpointKeep}, q, d.Log, d.Blobs, d.Control, online, d.Logger, threadsHost{s})
	s.Nodes = nodes.New(q, online, nodesHost{s})
	s.Forge = forge.New(q, d.GitHub, d.Leases, d.Log, online, d.Blobs, d.Logger, forgeHost{threadsHost{s}})
	s.Journals = journals.New(q, pool, d.Log, journalsHost{s})
	s.Hub = threads.NewHub(q, pool, d.Log, online, d.Logger, threads.Parts{
		Agents: s.Agents, Checkpoints: s.Checkpoints, Credentials: d.Credentials,
		Desktops: s.Desktops, Files: s.Files, Forge: s.Forge, Inbox: s.Inbox, Journals: s.Journals, Logins: d.Logins, Memory: s.Memory, Models: d.Models, Nodes: s.Nodes,
		Schedules: s.Schedules, State: s.State, Steps: s.Steps,
	}, hubHost{threadsHost{s}})
	s.Sessions = sessions.New(q, d.Log, s.Hub, s.Nodes, s.Inbox, sessionsHost{hubHost{threadsHost{s}}})
	s.Messages = chat.NewMessages(q, d.Log, s.Hub, s.Forge, hubHost{threadsHost{s}})
	s.Coordinator = chat.NewCoordinator(q, d.Log, online, d.Logger, chat.Parts{
		Hub: s.Hub, Journals: s.Journals, Messages: s.Messages, Sessions: s.Sessions,
		Memory: s.Memory, Inbox: s.Inbox, Files: s.Files, Artifacts: s.Artifacts, Schedules: s.Schedules, State: s.State, Logins: d.Logins,
	}, chatHost{hubHost{threadsHost{s}}})
	s.Late = late.New(pool, q, lateHost{hubHost{threadsHost{s}}}, d.Logger)
	s.retention.Store(int64(cfg.Retention))
	return s
}

// Follow takes the timings and limits the broker was started with, which a computer's mirror carries: each one
// that is set replaces the one the project side runs with.
func (s *Side) Follow(c Config) {
	s.Inbox.SetWaits(c.ApprovalTTL, c.QuestionWait)
	s.Schedules.SetTiming(c.ScheduleJitter, c.ScheduleRetryBackoff)
	s.Checkpoints.SetLimits(c.CheckpointMaxBytes, c.CheckpointKeep)
	if c.Retention > 0 {
		s.retention.Store(int64(c.Retention))
	}
	s.Forge.SetPace(c.PullPoll, c.PullIdle)
	s.State.SetRetry(c.PullPoll)
	s.Schedules.SetFilesPace(c.PullPoll)
	s.Inbox.SetFilesPace(c.PullPoll)
	if c.PullPoll > 0 {
		s.filesEvery.Store(int64(c.PullPoll))
	}
}

// Start requeues what a stop interrupted and runs the coordinator's loop and the pull requests' until ctx ends.
func (s *Side) Start(ctx context.Context) {
	s.Coordinator.Requeue(ctx)
	s.Hub.AwaitResets(ctx)
	go s.Hub.ShowThreads(ctx)
	go s.Coordinator.Loop(ctx)
	go s.Forge.Poll(ctx, s.cfg.PullPoll, s.cfg.PullIdle)
	// The state writer asks the git host again as often as an open pull request is asked about.
	go s.State.Loop(ctx, s.cfg.PullPoll)
	// Schedule files follow the records as often.
	go s.Schedules.FilesLoop(ctx, s.cfg.PullPoll)
	// The policy file is written from Settings as often.
	go s.Inbox.PolicyLoop(ctx, s.cfg.PullPoll)
}

// straysEvery is how often threads that nobody works on are looked for, or only a computer that is gone. After a start
// that leaves the computers time to come back, so that a thread goes on where it was.
const straysEvery = 20 * time.Second

// Tick is the project side's housekeeping, called every second: approvals that ran out, schedules that are due,
// memory and files upkeep, old checkpoints and old events, messages waiting for other projects, threads left behind.
func (s *Side) Tick(ctx context.Context) {
	if now := time.Now(); now.Sub(s.lastOutbox) >= chat.OutboxEvery {
		s.lastOutbox = now
		// A message to a computer that does not answer waits as long as a call does; the rest of the tick does not.
		go s.Coordinator.SendOutbox(ctx, now)
	}
	s.Inbox.Expire(ctx)
	s.Schedules.Tick(ctx)
	s.memoryTick(ctx)
	s.Checkpoints.Sweep(ctx)
	if time.Since(s.lastStrays) > straysEvery {
		s.lastStrays = time.Now()
		go func() {
			s.leaveAway(ctx)
			s.Hub.PlaceStrays(ctx)
		}()
	}
	if time.Since(s.lastCompact) > time.Hour {
		s.lastCompact = time.Now()
		s.compactEvents(ctx)
	}
}

// compactEvents shrinks events older than the retention window to what their stream folds to (eventlog.Compact):
// a thread still replays the same messages, tool summaries, outputs and approvals for as long as it exists.
func (s *Side) compactEvents(ctx context.Context) {
	n, err := s.log.Compact(ctx, time.Now().Add(-time.Duration(s.retention.Load())))
	if err != nil {
		s.logger.Error("compact events", "err", err)
	}
	if n > 0 {
		s.logger.Info("compacted events", "rows", n)
	}
}

// Audit writes one audit row.
func (s *Side) Audit(ctx context.Context, actor, action string, detail any) {
	b, _ := json.Marshal(detail)
	_ = s.q.Audit(ctx, store.AuditParams{Actor: actor, Action: action, Detail: b})
}

var jsonIn = protojson.UnmarshalOptions{DiscardUnknown: true}

// Emit appends an event to a stream; a chat event also refreshes its project's row.
func (s *Side) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	if err := s.emitWith(ctx, stream, []*pb.StreamEvent{ev}, nil); err != nil {
		s.logger.Error("append event", "stream", stream, "err", err)
	}
	return ev
}

// emitWith is Emit for some events with what also writes: all of it is stored or nothing.
func (s *Side) emitWith(ctx context.Context, stream string, evs []*pb.StreamEvent, also func(*store.Queries) error) error {
	if _, err := s.log.AppendManyWith(ctx, stream, evs, also); err != nil {
		return err
	}
	project, chat := strings.CutPrefix(stream, "chat:")
	if chat && slices.ContainsFunc(evs, func(ev *pb.StreamEvent) bool { return ev.GetPullRequestChanged() == nil }) {
		s.Projects.Changed(ctx, project, false)
	}
	for _, ev := range evs {
		s.Forge.Seen(ctx, stream, ev)
	}
	return nil
}

// OwnRun checks a run belongs to this machine.
func (s *Side) OwnRun(ctx context.Context, d *computers.Machine, runID string) (store.Run, error) {
	r, err := s.q.GetRun(ctx, runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, wire.Errf("not_found", "no such run")
	} else if err != nil {
		return r, err
	}
	if pgval.Text(r.MachineID) != d.ID {
		return r, wire.Errf("forbidden", "not your run")
	}
	return r, nil
}
