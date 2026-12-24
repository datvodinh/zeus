package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/seam"

	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/artifacts"
	"example.com/app/project/files"
	"example.com/app/project/inbox"
	"example.com/app/project/journals"
	"example.com/app/project/memory"
	"example.com/app/project/schedules"
	"example.com/app/project/sessions"
	"example.com/app/project/state"
	"example.com/app/project/threads"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Coordinator is the coordinator's side of the broker: the wake queue, the computers that run its turns, its tools
// and the agents' tools that reach the chat.
type Coordinator struct {
	q      *store.Queries
	log    *eventlog.Log
	logger *slog.Logger
	online *computers.Online
	host   CoordinatorHost
	Parts

	mu       sync.Mutex
	wakeKick chan struct{}
	// turns are the wakes a computer runs now, by wake.
	turns map[string]*wakeTurn
	// adrift are the wakes the last sweep found running with no turn, and took the time of each turn that a journal
	// has. Only Loop touches them.
	adrift map[string]bool
	took   map[string]time.Duration
	// each has a lock for a project's coordinator that has a journal (alone). unheard counts the heartbeats in a row that
	// left out its stay, and resets has when its host's last limit is over. mu guards these two.
	each    sync.Map
	unheard map[string]int
	resets  map[string]int64
	// across counts the messages each project's coordinator sent other projects (across.go).
	across across
	// outboxMu lets one writer or pass at a time at the outbox, so a message that did not go returns to its place.
	outboxMu sync.Mutex
	// sent remembers the app's id of each message a person sent (sendonce.go).
	sent sentOnce
}

// Parts are the broker's parts the coordinator's tools work with.
type Parts struct {
	Hub       *threads.Hub
	Journals  *journals.Service
	Messages  *Messages
	Sessions  *sessions.Service
	Memory    *memory.Service
	Inbox     *inbox.Service
	Files     *files.Service
	Artifacts *artifacts.Service
	Schedules *schedules.Service
	State     *state.Service
	Logins    seam.Logins
}

// CoordinatorHost is what the coordinator needs from the rest of the broker.
type CoordinatorHost interface {
	Host
	// EmitAll stores events of a stream and what also writes, all of it or nothing.
	EmitAll(ctx context.Context, stream string, evs []*pb.StreamEvent, also func(*store.Queries) error) error
	Settings(ctx context.Context) *pb.Settings
	Usages(ctx context.Context) ([]*pb.Usage, error)
	Machines(ctx context.Context) ([]*pb.Machine, error)
	// Connections are the outside systems agents may use, without their values.
	Connections(ctx context.Context) []*pb.CredentialInfo
	// HostChanged: a project's coordinator computer changed or went on or offline. Its row goes out again, and so do
	// the rows of the computers named.
	HostChanged(ctx context.Context, project string, machines ...string)
	// Projects are all your projects, and MessageProject hands another project's coordinator a message, wherever
	// that project's records are.
	Projects(ctx context.Context) ([]seam.ProjectName, error)
	MessageProject(ctx context.Context, m seam.ProjectMessage) error
}

func NewCoordinator(q *store.Queries, log *eventlog.Log, online *computers.Online, logger *slog.Logger, parts Parts, host CoordinatorHost) *Coordinator {
	return &Coordinator{
		q: q, log: log, online: online, logger: logger, host: host, Parts: parts,
		wakeKick: make(chan struct{}, 1), turns: map[string]*wakeTurn{}, unheard: map[string]int{}, resets: map[string]int64{},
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
	"files_list": true, "files_read": true, "files_search": true, "usage": true, "fleet": true, "connections": true,
	"schedule_list": true, "schedule_runs": true, "list_projects": true,
}

func turnLimit(kind string) time.Duration {
	if kind == "chat.message" {
		return chatTurn
	}
	return otherTurn
}

func (s *Coordinator) KickWakes() {
	select {
	case s.wakeKick <- struct{}{}:
	default:
	}
}

// Wake queues one coordinator turn for a project.
func (s *Coordinator) Wake(ctx context.Context, project, kind, env string) {
	if err := s.QueueWake(ctx, s.q, project, kind, env); err != nil {
		s.logger.Error("enqueue wake", "err", err)
		return
	}
	s.KickWakes()
}

// QueueWake has q store a coordinator turn, with what else it stores.
func (s *Coordinator) QueueWake(ctx context.Context, q *store.Queries, project, kind, env string) error {
	_, err := q.EnqueueWake(ctx, store.EnqueueWakeParams{ID: ids.New("wk"), ProjectID: project, Kind: kind, Envelope: env})
	return err
}

// hostOf is the host that runs a project's coordinator now: the first one again, once the limit that had it passed over
// has reset.
func (s *Coordinator) hostOf(ctx context.Context, project string) (*pb.CoordinatorHost, store.CoordinatorState) {
	hosts := s.host.Settings(ctx).CoordinatorHosts
	cs, _ := s.q.GetCoordinatorState(ctx, project)
	if cs.HostIndex > 0 && cs.SwitchedUntil.Valid && time.Now().After(cs.SwitchedUntil.Time) {
		cs.HostIndex, cs.HostSession, cs.SwitchedUntil = 0, "", pgtype.Timestamptz{}
		_ = s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: project})
		s.host.Emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{
			Harness: hosts[0].Harness, Model: hosts[0].Model, Reason: "limit reset",
		}}})
	}
	if int(cs.HostIndex) >= len(hosts) {
		return hosts[0], cs
	}
	return hosts[cs.HostIndex], cs
}

// buildWake adds the host to use and, for a new host, the context pack.
func (s *Coordinator) buildWake(ctx context.Context, w store.Wake) (*pb.Wake, error) {
	h, cs := s.hostOf(ctx, w.ProjectID)
	wk := &pb.Wake{
		Id: w.ID, Project: w.ProjectID, Kind: w.Kind, Envelope: w.Envelope, Host: h, ResumeSession: cs.HostSession,
		TimeoutMs: turnLimit(w.Kind).Milliseconds(), Attempt: w.Attempts,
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

// contextPack: project instructions, memory, files threads proposed, open threads, items waiting on you, the last 50
// chat messages.
func (s *Coordinator) contextPack(ctx context.Context, project string) (string, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Project: %s\n", pr.Name)
	if in := s.State.Instructions(ctx, pr); in != "" {
		fmt.Fprintf(&sb, "Instructions:\n%s\n", in)
	}
	sb.WriteString(s.Memory.Brief(ctx, project, nil, false))
	sb.WriteString(s.Files.ProposalsBrief(ctx, project))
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
