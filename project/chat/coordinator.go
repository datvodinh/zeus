package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/seam"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/singleflight"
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

	wakeKick chan struct{}
	// each has a lock for a project's coordinator (alone).
	each sync.Map
	// took is the time of each turn. Only Loop touches it.
	took map[string]time.Duration
	// mu guards resets: when the last limit of a project's host is over.
	mu     sync.Mutex
	resets map[string]int64
	// unheard has the stays that heartbeats leave out.
	unheard journals.Unheard
	// across counts the messages each project's coordinator sent other projects (across.go).
	across across
	// outboxMu lets one writer or pass at a time at the outbox, so a message that did not go returns to its place.
	outboxMu sync.Mutex
	// sends has one at a time post what an app sends under one id.
	sends singleflight.Group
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
	// Hosts are the ones that coordinators run on, in your order.
	Hosts(ctx context.Context) ([]*pb.CoordinatorHost, error)
	Usages(ctx context.Context) ([]*pb.Usage, error)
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
		wakeKick: make(chan struct{}, 1), resets: map[string]int64{},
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

// ShowAndWake puts an event in a project's chat and queues the coordinator's turn for it: both are stored, or neither. Said
// in two steps, what the chat shows could be something that the coordinator never hears.
func (s *Coordinator) ShowAndWake(ctx context.Context, project string, ev *pb.StreamEvent, kind, env string) error {
	err := s.host.EmitAll(ctx, eventlog.ChatStream(project), []*pb.StreamEvent{ev}, func(q *store.Queries) error {
		return s.QueueWake(ctx, q, project, kind, env)
	})
	if err == nil {
		s.KickWakes()
	}
	return err
}

// QueueWake has q store a coordinator turn, with what else it stores.
func (s *Coordinator) QueueWake(ctx context.Context, q *store.Queries, project, kind, env string) error {
	_, err := q.EnqueueWake(ctx, store.EnqueueWakeParams{ID: ids.New("wk"), ProjectID: project, Kind: kind, Envelope: env})
	return err
}

// hostsOf are the hosts of a project's coordinator in your order, and which of them it has. One that has never worked has
// the first.
func (s *Coordinator) hostsOf(ctx context.Context, project string) ([]*pb.CoordinatorHost, store.CoordinatorState, error) {
	hosts, err := s.host.Hosts(ctx)
	if err != nil {
		return nil, store.CoordinatorState{}, err
	}
	cs, err := s.q.GetCoordinatorState(ctx, project)
	if errors.Is(err, pgx.ErrNoRows) {
		cs, err = store.CoordinatorState{ProjectID: project}, nil
	}
	if int(cs.HostIndex) >= len(hosts) {
		cs.HostIndex = 0
	}
	return hosts, cs, err
}

// triesFirst says whether the first host has the next wake, though another one stands in for it: the time that it was
// passed over for is up, or it was not signed in on m, and m does not say so any more. Its key has room for the day.
func (s *Coordinator) triesFirst(ctx context.Context, first *pb.CoordinatorHost, cs *store.CoordinatorState, m store.Machine) bool {
	may := computers.SignInState(computers.FactsOf(m).SignIns, first.Harness) != "no"
	if cs.SwitchedUntil.Valid {
		may = time.Now().After(cs.SwitchedUntil.Time)
	}
	if cs.HostIndex == 0 || !may {
		return false
	}
	spent, err := s.Hub.KeySpent(ctx, m, first.Harness)
	return err == nil && !spent
}

// hostFor is the host that has a wake on d: the one that the project has, or the first again. It is nil when the key that
// it is on there has cost its day's limit: the next host has the wake then, in another pass, or nobody.
func (s *Coordinator) hostFor(ctx context.Context, w *store.Wake, d *computers.Machine) (h *pb.CoordinatorHost, session string, err error) {
	hosts, cs, err := s.hostsOf(ctx, w.ProjectID)
	if err != nil {
		return nil, "", err
	}
	m, err := s.q.GetMachine(ctx, d.ID)
	if err != nil {
		return nil, "", err
	}
	h, session = hosts[cs.HostIndex], cs.HostSession
	if s.triesFirst(ctx, hosts[0], &cs, m) {
		h, session = hosts[0], ""
	}
	spent, err := s.Hub.KeySpent(ctx, m, h.Harness)
	if err != nil || !spent {
		return h, session, err
	}
	v := judge(w, &store.CoordinatorAgent{Harness: h.Harness, Model: h.Model}, &cs, hosts, &ending{outcome: "spent"}, time.Now())
	err = s.host.EmitAll(ctx, eventlog.ChatStream(w.ProjectID), v.shown, func(q *store.Queries) error {
		if v.host != nil {
			return q.UpsertCoordinatorState(ctx, *v.host)
		}
		return q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: v.state})
	})
	if err == nil {
		s.logger.Warn("a coordinator's key has cost its day's limit", "wake", w.ID, "project", w.ProjectID, "host", h.Harness)
		s.KickWakes()
	}
	return nil, "", err
}

// contextPack: project instructions, memory, files threads proposed, how its machines and threads stand, items waiting on
// you, the last 50 chat messages.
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
	if st, err := s.now(ctx, project); err == nil {
		sb.WriteString(st.String())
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
