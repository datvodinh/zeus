// Package homes is the broker's side of the computers that hold projects' records. Such a computer runs
// the project side on its own database and says so; the broker keeps a tunnel to it and sends it what that project
// side reads from the control side: your computers, which of them are connected, and the workspace's settings.
package homes

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/broker/internal/gateway/homes/kept"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/patient"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam/remote"
)

// Service keeps the tunnels.
type Service struct {
	pool   patient.Reads
	online *computers.Online
	logger *slog.Logger

	// log is the broker's own event log; sharedStreams names the streams every project writes to, and shared is
	// what the broker keeps of them for the projects on a computer. sharing guards shared; reading lets one read of
	// a computer's own shared streams run at a time.
	log           *eventlog.Log
	sharedStreams map[string]bool
	shared        *kept.Log
	sharing       sync.Mutex
	reading       sync.Mutex
	// projects is the stream the list of projects is followed on.
	projects string
	// control answers what a computer's project side asks the control side.
	control *remote.Server

	mu    sync.Mutex
	homes map[string]*home
	// readied is closed and made again whenever a home takes its first mirror or goes.
	readied chan struct{}
	// owners remembers whose records hold a thing ("kind:id" to machine id, "" for nobody's).
	owners map[string]string
	// rows are the projects' rows as their computers last sent them, whole; what is stored of a row leaves out the
	// words of its last message.
	rows map[string]*pb.Project
	// subs are the app subscriptions to streams kept on a computer.
	subs map[string]map[*eventlog.Sub]struct{}
	// moving are the projects on their way from the broker to a computer: requests about them wait their turn.
	moving map[string]bool
	// shown are the projects whose row says moving: from the moment a computer takes the project until the move
	// lands or is called off. Never stored, so a broker restart ends it with the move.
	shown map[string]bool
	// restoring are the projects being restored from their backup, each with the computer that will run it.
	restoring map[string]string
	// gone says which projects were deleted, as far as it was asked (Deleted).
	gone map[string]bool
	// giving are the computers a snapshot is being read from (Give).
	giving map[string]bool
	// MachinesChanged tells the apps that what Machines shows of these computers changed (empty ids are skipped);
	// set once, at start.
	MachinesChanged func(ctx context.Context, machines ...string)
	// Paces are what the broker was started with that the computers that hold projects follow. Set once, at start.
	Paces Paces
	// MoveAfter is how long a computer is waited for before what runs on it moves. Set once, at start.
	MoveAfter time.Duration
	// Zone is where you live: a key's day ends at midnight there. Set once, at start.
	Zone func(ctx context.Context) *time.Location
	// OtherWorkspaces is the project of another workspace of this broker whose repository repo is, "" for none; nil
	// asks none. Set once, at start.
	OtherWorkspaces func(ctx context.Context, repo string) (string, error)
	// watching orders what TellWatched sends.
	watching sync.Mutex
	// syncing lets one mirror go out at a time, so a computer never takes an older one after a newer.
	syncing sync.Mutex
}

// Paces are the project side's timings and limits the broker was started with (side.Config's, by its flags' names).
// The mirror carries them; zero leaves the computer's own.
type Paces struct {
	PullPoll, PullIdle, QuestionWait, Retention, CheckpointKeep, ApprovalTTL, ScheduleJitter, ScheduleRetry time.Duration
	CheckpointMaxBytes                                                                                      int64
}

// home is one computer whose project side runs.
type home struct {
	// d is the daemon session the tunnel rides on; a new session gets a new tunnel.
	d      *computers.Machine
	tun    *tunnel.Tunnel
	schema int64
	// greeted is set once the computer said hello on this session; sent is the sum of the mirror it last took.
	greeted bool
	// ready is set once the computer took its first mirror on this session: before that its project side does not
	// know your computers, so nothing is routed to it.
	ready bool
	sent  [32]byte
}

// New makes the service. log is the broker's own event log; inbox and projects are the streams every project writes
// to; control
// answers the questions a computer's project side asks.
func New(pool *pgxpool.Pool, online *computers.Online, log *eventlog.Log, inbox, projects string, control *remote.Server, logger *slog.Logger) *Service {
	s := &Service{
		pool: patient.New(pool), online: online, log: log, sharedStreams: map[string]bool{}, control: control, logger: logger,
		shared: kept.New(kept.Postgres{Pool: pool}),
		homes:  map[string]*home{}, readied: make(chan struct{}), owners: map[string]string{}, rows: map[string]*pb.Project{}, subs: map[string]map[*eventlog.Sub]struct{}{}, moving: map[string]bool{}, shown: map[string]bool{}, gone: map[string]bool{}, giving: map[string]bool{},
	}
	s.sharedStreams[inbox], s.sharedStreams[projects], s.projects = true, true, projects
	// The project side writes to fleet too (a sign-in's usage, a computer's approved setup): it is the broker's
	// stream, so a computer's event gets its seq there, as an Inbox event does.
	s.sharedStreams[eventlog.FleetStream] = true
	s.shared.Failed = func(err error) { logger.Error("keep a shared stream's event", "err", err) }
	s.Zone = func(context.Context) *time.Location { return time.UTC }
	s.shared.Midnight = func() int64 {
		now := time.Now().In(s.Zone(context.Background()))
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli()
	}
	return s
}

// of is the home on this daemon session, made when the computer first speaks on it. It is nil on a session a newer
// one replaced: its last frames may still arrive, and must not close the home on the newer one.
func (s *Service) of(d *computers.Machine) *home {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.homes[d.ID]
	if h != nil && h.d == d {
		return h
	}
	if now := s.online.Get(d.ID); now != nil && now != d {
		return nil
	}
	if h != nil {
		h.tun.Close()
	}
	h = &home{d: d}
	h.tun = tunnel.New(func(ctx context.Context, f *pb.HostFrame) error {
		return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_HostFrame{HostFrame: f}})
	}, func(ctx context.Context, f *pb.HostFrame) ([]byte, error) { return s.serve(ctx, h, f) }, 0)
	s.homes[d.ID] = h
	return h
}

// FromHost takes a frame a computer sent on its daemon socket.
func (s *Service) FromHost(ctx context.Context, d *computers.Machine, f *pb.HostFrame) {
	if h := s.of(d); h != nil {
		h.tun.Got(context.WithoutCancel(ctx), f)
	}
}

// MachineGone forgets the home on a session that ended, and tells the apps its projects are away.
func (s *Service) MachineGone(ctx context.Context, d *computers.Machine) {
	s.mu.Lock()
	h := s.homes[d.ID]
	// Whoever waits for this computer looks again, also when it went before it said hello.
	s.homesChanged()
	if h == nil || h.d != d {
		s.mu.Unlock()
		return
	}
	h.tun.Close()
	delete(s.homes, d.ID)
	s.mu.Unlock()
	for _, pr := range s.AwayProjects(ctx) {
		if pr.CoordinatorMachine != d.ID {
			continue
		}
		ev := &pb.StreamEvent{Id: "p:" + pr.Id, Kind: "project.changed", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: pr}}}
		s.share(ctx, d.ID, s.projects, ev, 0, false)
	}
}

// Schemas is the records' schema version of each computer whose project side runs, by machine id.
func (s *Service) Schemas() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int64{}
	for id, h := range s.homes {
		if h.greeted {
			out[id] = h.schema
		}
	}
	return out
}

func (s *Service) serve(ctx context.Context, h *home, f *pb.HostFrame) ([]byte, error) {
	switch f.Kind {
	case tunnel.KindHello:
		var st structpb.Struct
		if err := proto.Unmarshal(f.Body, &st); err != nil {
			return nil, wire.Errf("bad_request", "hello does not parse")
		}
		s.mu.Lock()
		h.schema, h.greeted, h.ready, h.sent = int64(st.Fields["schema"].GetNumberValue()), true, false, [32]byte{}
		s.mu.Unlock()
		s.logger.Info("project side running on a computer", "machine", h.d.ID, "schema", h.schema)
		go s.Sync(context.WithoutCancel(ctx))
		return nil, nil
	case tunnel.KindControl:
		return s.control.Answer(remote.From(ctx, h.d.ID), f.Body)
	case tunnel.KindMachineEvent:
		return nil, s.toMachine(ctx, h, f)
	case tunnel.KindEmit:
		s.emitted(ctx, h, f)
		return nil, nil
	default:
		return nil, wire.Errf("bad_request", "the broker does not know %q", f.Kind)
	}
}

// toMachine passes an event from a computer's project side on to another of your computers, and remembers the run it
// starts there, so that computer's answers find their way back.
func (s *Service) toMachine(ctx context.Context, h *home, f *pb.HostFrame) error {
	ev := &pb.Event{}
	if err := proto.Unmarshal(f.Body, ev); err != nil {
		return wire.Errf("bad_request", "the event does not parse")
	}
	d := s.online.Get(f.Machine)
	if d == nil {
		return &wire.Error{Code: "unavailable", Message: "that machine is not connected", Reason: "away"}
	}
	switch k := ev.Kind.(type) {
	case *pb.Event_RunAssigned:
		s.remember("run", k.RunAssigned.GetRun().GetId(), h.d.ID)
	case *pb.Event_DiffGet:
		// The computer's answer (DiffReport) names only the question.
		s.remember("diff", k.DiffGet.GetId(), h.d.ID)
	case *pb.Event_CapabilityRun:
		// The node's answer (CapabilityResult) names only the call, which waits on the computer that made it.
		s.remember("capability", k.CapabilityRun.GetCall(), h.d.ID)
	}
	return d.Conn.Push(ctx, ev)
}
