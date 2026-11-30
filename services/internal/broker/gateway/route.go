package gateway

import (
	"context"
	"strings"
	"time"

	"google.golang.org/protobuf/reflect/protoreflect"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/homes"
	"example.com/app/services/internal/broker/relay"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/desktops"
)

// Routed is the project side as the sockets see it when some projects' records are on your computers (ADR 0007):
// a request about such a project goes to the computer that holds it, and everything else to the project side the
// broker runs itself.
type Routed struct {
	// Local is the project side in this process.
	Local Project
	Homes *homes.Service
	Relay *relay.Service
	// NewOnHost has a new project's records kept on the computer chosen for its coordinator, when that computer's
	// project side runs.
	NewOnHost bool
}

// asked is what an app request is about: the kind of thing and its id; kind is "" when it names nothing.
func asked(req *pb.Request) (kind, id string) {
	switch p := req.Params.(type) {
	case *pb.Request_ProjectUpdate:
		return "project", p.ProjectUpdate.GetId()
	case *pb.Request_ProjectFlags:
		return "project", p.ProjectFlags.GetId()
	case *pb.Request_ApprovalResolve:
		return "approval", p.ApprovalResolve.GetId()
	case *pb.Request_QuestionAnswer:
		return "question", p.QuestionAnswer.GetId()
	case *pb.Request_ScheduleAct:
		return "schedule", p.ScheduleAct.GetId()
	case *pb.Request_ScheduleRuns:
		return "schedule", p.ScheduleRuns.GetId()
	case *pb.Request_ScheduleSet:
		return "project", p.ScheduleSet.GetSchedule().GetProject()
	case *pb.Request_ThreadSpawn:
		if p.ThreadSpawn.GetProject() == "" {
			return "thread", p.ThreadSpawn.GetFromThread()
		}
	}
	m := params(req)
	if m == nil {
		return "", ""
	}
	// The rest name what they are about in a field every such request spells the same way.
	for _, f := range []struct{ field, kind string }{{"project", "project"}, {"thread", "thread"}} {
		if fd := m.Descriptor().Fields().ByName(protoreflect.Name(f.field)); fd != nil && fd.Kind() == protoreflect.StringKind && !fd.IsList() {
			if id := m.Get(fd).String(); id != "" {
				return f.kind, id
			}
		}
	}
	if fd := m.Descriptor().Fields().ByName("stream"); fd != nil && fd.Kind() == protoreflect.StringKind {
		return ofStream(m.Get(fd).String())
	}
	return "", ""
}

// ofStream is the project or thread a stream belongs to.
func ofStream(stream string) (kind, id string) {
	k, id, ok := strings.Cut(stream, ":")
	if !ok {
		return "", ""
	}
	switch k {
	case "chat", "files", "schedules":
		return "project", id
	case "thread":
		return "thread", id
	}
	return "", ""
}

// params is the message in a request's params, whichever it is.
func params(req *pb.Request) protoreflect.Message {
	r := req.ProtoReflect()
	fd := r.WhichOneof(r.Descriptor().Oneofs().ByName("params"))
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		return nil
	}
	return r.Get(fd).Message()
}

// madeBy is what a computer's request is about: a run or a coordinator turn (a wake).
func madeBy(req *pb.Request) (kind, id string) {
	switch p := req.Params.(type) {
	case *pb.Request_WakeDone:
		return "wake", p.WakeDone.GetWake()
	case *pb.Request_CoordTool:
		return "wake", p.CoordTool.GetWake()
	case *pb.Request_CoordEvents:
		return "wake", p.CoordEvents.GetWake()
	case *pb.Request_LeaseGet:
		if p.LeaseGet.GetRun() == "" {
			return "wake", p.LeaseGet.GetRef()
		}
	}
	m := params(req)
	if m == nil {
		return "", ""
	}
	fd := m.Descriptor().Fields().ByName("run")
	if fd == nil || fd.Kind() != protoreflect.StringKind {
		return "", ""
	}
	id = m.Get(fd).String()
	if strings.HasPrefix(id, "wk_") {
		return "wake", id
	}
	return "run", id
}

func (r *Routed) Request(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
	switch p := req.Params.(type) {
	case *pb.Request_ProjectCreate:
		if machine := p.ProjectCreate.GetCoordinatorMachine(); r.NewOnHost && machine != "" && r.wake(ctx, who, machine) {
			return r.create(ctx, who, machine, req)
		}
	case *pb.Request_ProjectList:
		return r.projects(ctx, who, viewer, req)
	}
	kind, id := asked(req)
	if kind == "" {
		return r.Local.Request(ctx, who, viewer, req)
	}
	owner := r.Homes.Owner(ctx, kind, id)
	if owner == "" {
		return r.Local.Request(ctx, who, viewer, req)
	}
	project := ""
	if kind == "project" {
		project = id
	}
	res, err := r.Relay.Ask(ctx, who.UserID, who.Name, owner, project, req)
	return res, true, err
}

// wake waits a moment for a computer's project side to run, asking the computer how it is first: that opens its
// records when it never held a project. False when it does not run in time; the project is then kept here.
func (r *Routed) wake(ctx context.Context, who auth.Identity, machine string) bool {
	if r.Homes.Running(machine) {
		return true
	}
	_, _ = r.Relay.To(ctx, who.UserID, machine, "", &pb.RelayCall{Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if r.Homes.Running(machine) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(100 * time.Millisecond):
		}
	}
	return false
}

// create makes a project on the computer that will hold its records, and writes down that it is there.
func (r *Routed) create(ctx context.Context, who auth.Identity, machine string, req *pb.Request) (*pb.Response, bool, error) {
	res, err := r.Relay.Ask(ctx, who.UserID, who.Name, machine, "", req)
	if err != nil {
		return nil, true, err
	}
	pr := res.GetProject().GetProject()
	if err := r.Homes.SetProjectHome(ctx, pr.GetId(), machine); err != nil {
		return nil, true, err
	}
	return res, true, nil
}

// projects is every project: the broker's own and those each computer holds.
func (r *Routed) projects(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
	res, ok, err := r.Local.Request(ctx, who, viewer, req)
	if err != nil || !ok {
		return res, ok, err
	}
	homed, err := r.Homes.ProjectHomes(ctx)
	if err != nil {
		return nil, true, err
	}
	asked := map[string]bool{}
	for _, machine := range homed {
		if asked[machine] {
			continue
		}
		asked[machine] = true
		theirs, err := r.Relay.Ask(ctx, who.UserID, who.Name, machine, "", req)
		if err != nil {
			// A computer that is away: its projects are missing from the list until it is back.
			continue
		}
		res.GetProjects().Projects = append(res.GetProjects().Projects, theirs.GetProjects().GetProjects()...)
	}
	return res, true, nil
}

func (r *Routed) ViewerGone(viewer desktops.Viewer) { r.Local.ViewerGone(viewer) }

func (r *Routed) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
	if kind, id := madeBy(req); id != "" {
		if owner := r.Homes.Owner(ctx, kind, id); owner != "" {
			res, err := r.Homes.FromMachine(ctx, owner, d.ID, req)
			return res, true, err
		}
	}
	return r.Local.FromMachine(ctx, d, req)
}

func (r *Routed) MachineOnline(ctx context.Context, d *computers.Machine) {
	r.Local.MachineOnline(ctx, d)
}

func (r *Routed) MachineGone(ctx context.Context, machine string) { r.Local.MachineGone(ctx, machine) }

func (r *Routed) MachineLost(ctx context.Context, machine, why string) {
	r.Local.MachineLost(ctx, machine, why)
}

// Streams is where the app socket reads and follows streams.
type Streams interface {
	Head(ctx context.Context, stream string) (uint64, error)
	Replay(ctx context.Context, stream string, after, upto uint64) ([]*pb.StreamEvent, error)
	Subscribe(stream string, sub *eventlog.Sub)
	Unsubscribe(stream string, sub *eventlog.Sub)
}

// RoutedStreams reads a stream from the computer whose records hold it, or from the broker's own log.
type RoutedStreams struct {
	Local *eventlog.Log
	Homes *homes.Service
}

func (s RoutedStreams) Head(ctx context.Context, stream string) (uint64, error) {
	if owner := s.Homes.StreamOwner(ctx, stream); owner != "" {
		return s.Homes.Head(ctx, owner, stream)
	}
	return s.Local.Head(ctx, stream)
}

func (s RoutedStreams) Replay(ctx context.Context, stream string, after, upto uint64) ([]*pb.StreamEvent, error) {
	if owner := s.Homes.StreamOwner(ctx, stream); owner != "" {
		return s.Homes.Replay(ctx, owner, stream, after, upto)
	}
	return s.Local.Replay(ctx, stream, after, upto)
}

// Subscribe follows the stream in both places: its events come from whichever holds it.
func (s RoutedStreams) Subscribe(stream string, sub *eventlog.Sub) {
	s.Local.Subscribe(stream, sub)
	s.Homes.Subscribe(stream, sub)
}

func (s RoutedStreams) Unsubscribe(stream string, sub *eventlog.Sub) {
	s.Local.Unsubscribe(stream, sub)
	s.Homes.Unsubscribe(stream, sub)
}
