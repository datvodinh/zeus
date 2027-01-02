// Package inbox is what waits for you: approvals (pairing, policy, peers) and the questions agents ask.
package inbox

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"example.com/app/shared/common/who"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/patient"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what the inbox needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	Settings(ctx context.Context) *pb.Settings
	// Wake wakes the project's coordinator with an event envelope. QueueWake has q store that, and KickWakes has it begin
	// once it is so.
	Wake(ctx context.Context, project, kind, env string)
	QueueWake(ctx context.Context, q *store.Queries, project, kind, env string) error
	KickWakes()
	SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread
	// DeliverWith sends a person's words into a thread's run, with ev on its page, if any, and with what also writes: all of
	// it is stored, or nothing.
	DeliverWith(ctx context.Context, thread, msg string, ev *pb.StreamEvent, also func(*store.Queries) error) error
	// SaveRule adds an "always allow" rule (its JSON) to the workspace's saved rules, which the control side holds.
	SaveRule(ctx context.Context, rule []byte) error
	PushApproval(ap *pb.Approval)
	PushQuestion(q *pb.Question)
	// PeerDecided follows up a decided peer-message approval.
	PeerDecided(ctx context.Context, ap *pb.Approval, allowed bool, scope string)
	// ConnectionAllowed tells the control side a person allowed a connection in a thread, for its page.
	ConnectionAllowed(ctx context.Context, ap *pb.Approval)
	// ThreadEgress is the network hosts a thread's run may reach beyond the default list: what its schedule's grant
	// names, and the hosts of each connection it names that it may have.
	ThreadEgress(ctx context.Context, thread string) []string
	// DefaultBranch is the default branch of the project's repository, empty when there is none or it is not known.
	DefaultBranch(ctx context.Context, project string) string
	// ScheduleDecided follows up a decided schedule card, which asked to allow what asked says.
	ScheduleDecided(ctx context.Context, pattern, status, by, asked string)
	// RepositoryDecided follows up a card of changes the project did not make: keep them, or put them back.
	RepositoryDecided(ctx context.Context, approval string, keep bool, by string)
	DecideMachine(ctx context.Context, who who.Identity, id, decision string) error
	// SteppedUp says the person confirmed with their passkey a moment ago; approving a computer needs it.
	SteppedUp(ctx context.Context, id who.Identity) bool
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	// MachinesChanged places the project's threads that wait for a machine again: an ask about one was answered.
	MachinesChanged(ctx context.Context, project string)
	// RepositoryName is owner/name in its one spelling, empty when it is none, and Readable checks that the GitHub App
	// reads it for this workspace.
	RepositoryName(name string) string
	Readable(ctx context.Context, repo string) error
	// ProjectChanged shows the apps the project's row again.
	ProjectChanged(ctx context.Context, project string)
	// OwnRun is a run, when it is on that computer.
	OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error)
}

// Config is the part of the broker's settings the inbox reads.
type Config struct {
	// ApprovalTTL is how long an approval waits; QuestionWait how long an agent's question blocks its turn.
	ApprovalTTL, QuestionWait time.Duration
}

type Service struct {
	// cfg is read and set under mu: a computer takes the broker's waits from its mirror (SetWaits).
	cfg    Config
	pool   patient.Reads
	q      *store.Queries
	logger *slog.Logger
	host   Host

	mu            sync.Mutex
	approvals     map[string]chan *pb.ApprovalDecision
	hostsSeen     map[string]bool
	questionWaits map[string]chan *pb.Question
	policy        policyFiles

	// asks is held while a question finds its card: the one that it waited on before, or that others wait on, or a new one.
	asks sync.Mutex

	// machines is held by who asks for a machine or takes an Allow Once: threads that begin in one moment ask once for it, and
	// one of them has it.
	machines sync.Mutex

	// repositories is held by who asks to read repositories, so that one is asked for once.
	repositories sync.Mutex

	// out is held while a card and its question go out, and while its end does. A card can be answered the moment it is
	// there, and the answer has to be the last that the apps hear of both.
	out sync.Mutex
}

func New(cfg Config, pool *pgxpool.Pool, q *store.Queries, logger *slog.Logger, host Host) *Service {
	return &Service{
		cfg: cfg, pool: patient.New(pool), q: q, logger: logger, host: host,
		approvals: map[string]chan *pb.ApprovalDecision{}, hostsSeen: map[string]bool{}, questionWaits: map[string]chan *pb.Question{},
	}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

func envelope(kind, id, from, trust, name, text string) string {
	b, _ := json.Marshal(map[string]string{"kind": kind, "id": id, "from": from, "trust": trust, "name": name, "text": text})
	return string(b)
}

var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

// SetWaits has approvals wait approvalTTL and an agent's question block its turn questionWait from now on; a value
// that is not positive leaves that wait as it was.
func (s *Service) SetWaits(approvalTTL, questionWait time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if approvalTTL > 0 {
		s.cfg.ApprovalTTL = approvalTTL
	}
	if questionWait > 0 {
		s.cfg.QuestionWait = questionWait
	}
}

func (s *Service) waits() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}
