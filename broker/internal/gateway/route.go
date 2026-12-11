package gateway

import (
	"cmp"
	"context"
	"slices"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Routed is the project side as the sockets see it when some projects' records are on your computers:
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
	// PickHost is the computer a new project's coordinator runs on when you named none: the first connected one
	// that can, one paired for coordinators before the others. "" when there is none yet. Set once, at start.
	PickHost func(ctx context.Context) string
	// Delete deletes a project wherever its records are (project.delete); the socket checked the step-up.
	Delete func(ctx context.Context, who auth.Identity, id string) error
	// Audit writes what was done to the audit log, for what the broker answers itself. Set once, at start.
	Audit func(ctx context.Context, actor, action string, detail any)
}

// asked is what an app request is about: the kind of thing and its id; kind is "" when it names nothing.
func asked(req *pb.Request) (kind, id string) {
	switch p := req.Params.(type) {
	case *pb.Request_ProjectUpdate:
		return "project", p.ProjectUpdate.GetId()
	case *pb.Request_ProjectFlags:
		return "project", p.ProjectFlags.GetId()
	case *pb.Request_ProjectDelete:
		return "project", p.ProjectDelete.GetId()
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

// madeBy is what a computer's request is about: a run, a coordinator turn (a wake), or a question it was asked.
func madeBy(req *pb.Request) (kind, id string) {
	switch p := req.Params.(type) {
	case *pb.Request_WakeDone:
		return "wake", p.WakeDone.GetWake()
	case *pb.Request_CoordTool:
		return "wake", p.CoordTool.GetWake()
	case *pb.Request_CoordEvents:
		return "wake", p.CoordEvents.GetWake()
	case *pb.Request_DiffReport:
		return "diff", p.DiffReport.GetId()
	case *pb.Request_CapabilityResult:
		return "capability", p.CapabilityResult.GetCall()
	case *pb.Request_LoginReport:
		// A run's sign-in is the control side's to handle, whoever holds the run; a coordinator turn's goes with it.
		if !strings.HasPrefix(p.LoginReport.GetRun(), "wk_") {
			return "", ""
		}
	case *pb.Request_GitCredentialGet:
		// The computer that keeps a project's clone asks for its credential: the project's records answer.
		if project := p.GitCredentialGet.GetProject(); project != "" {
			return "project", project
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
	case *pb.Request_RepositoryList:
		return r.repositories(ctx, who, viewer, req)
	case *pb.Request_ProjectUpdate:
		if err := r.repositoryFree(ctx, who, viewer, p.ProjectUpdate.GetRepository(), p.ProjectUpdate.GetId()); err != nil {
			return nil, true, err
		}
	case *pb.Request_ProjectCreate:
		if err := r.repositoryFree(ctx, who, viewer, p.ProjectCreate.GetRepository(), ""); err != nil {
			return nil, true, err
		}
		if !r.NewOnHost {
			break
		}
		if machine := p.ProjectCreate.GetCoordinatorMachine(); machine != "" {
			if r.wake(ctx, who, machine) {
				return r.create(ctx, who, machine, req)
			}
			break
		}
		// You named no computer: the project starts on the one its coordinator would take at its first turn, so the
		// broker never holds it. With no such computer yet, the broker holds it until there is one.
		if machine := r.PickHost(ctx); machine != "" && r.wake(ctx, who, machine) {
			on := proto.Clone(req).(*pb.Request)
			on.GetProjectCreate().CoordinatorMachine = machine
			return r.create(ctx, who, machine, on)
		}
	case *pb.Request_ProjectList:
		return r.projects(ctx, who, viewer, req, p.ProjectList.GetArchived())
	case *pb.Request_ApprovalList:
		return r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
			all.GetApprovals().Approvals = append(all.GetApprovals().Approvals, theirs.GetApprovals().GetApprovals()...)
		})
	case *pb.Request_QuestionList:
		return r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
			all.GetQuestions().Questions = append(all.GetQuestions().Questions, theirs.GetQuestions().GetQuestions()...)
		})
	case *pb.Request_UsageList:
		return r.everywhere(ctx, who, viewer, req, addUsage)
	case *pb.Request_NodeCalls:
		return r.everywhere(ctx, who, viewer, req, addNodeCalls)
	case *pb.Request_ScheduleList:
		// With no project it is the Schedules tab: every project's schedules, wherever each project's records are.
		if p.ScheduleList.GetProject() == "" {
			return r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
				all.GetSchedules().Schedules = append(all.GetSchedules().Schedules, theirs.GetSchedules().GetSchedules()...)
			})
		}
	}
	kind, id := asked(req)
	if kind == "" {
		res, ok, err := r.Local.Request(ctx, who, viewer, req)
		switch req.Params.(type) {
		case *pb.Request_AgentSet, *pb.Request_AgentDelete:
			// The computers that hold projects place with your agents: they take the change now, not at the next
			// second's pass, so a thread started right after it runs where the agent may.
			if ok && err == nil {
				r.Homes.Sync(ctx)
			}
		}
		return res, ok, err
	}
	if !r.Homes.Settled(ctx, kind, id) {
		return nil, true, &wire.Error{Code: "unavailable", Message: "the project is moving to its computer", Reason: "moving"}
	}
	if res := r.flagLost(ctx, who, req); res != nil {
		return res, true, nil
	}
	if del := req.GetProjectDelete(); del != nil && r.Delete != nil {
		if err := r.Delete(ctx, who, del.GetId()); err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}, true, nil
	}
	owner := r.Homes.Owner(ctx, kind, id)
	if owner == "" {
		// The project is not carried away while this is answered; it may have left just before.
		done := r.Homes.Own()
		if owner = r.Homes.Owner(ctx, kind, id); owner == "" {
			defer done()
			return r.Local.Request(ctx, who, viewer, req)
		}
		done()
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
	deadline := time.Now().Add(20 * time.Second)
	// A computer that was just approved connects a moment after: asking it before it is here would ask nobody.
	waiting, cancel := context.WithDeadline(ctx, deadline)
	here := r.Relay.Await(waiting, machine)
	cancel()
	if !here {
		return false
	}
	_, _ = r.Relay.To(ctx, who.UserID, machine, "", &pb.RelayCall{Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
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
	r.Homes.SaveProject(ctx, pr)
	return res, true, nil
}

// projects is the list of projects: the broker's own, those each computer holds, and for a computer that is away
// the rows it last sent, marked away. Pinned first, then the latest message first, as each place orders its own.
func (r *Routed) projects(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request, archived bool) (*pb.Response, bool, error) {
	res, ok, err := r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
		// A project that is on its way to a computer can be in both answers for a moment: the computer's is the one
		// that stays.
		for _, p := range theirs.GetProjects().GetProjects() {
			all.GetProjects().Projects = slices.DeleteFunc(all.GetProjects().Projects, func(o *pb.Project) bool { return o.Id == p.Id })
		}
		all.GetProjects().Projects = append(all.GetProjects().Projects, theirs.GetProjects().GetProjects()...)
	})
	if err != nil || !ok {
		return res, ok, err
	}
	have := map[string]bool{}
	for i, p := range res.GetProjects().GetProjects() {
		have[p.Id] = true
		res.GetProjects().Projects[i] = r.Homes.Lay(p)
	}
	for _, p := range r.Homes.AwayProjects(ctx) {
		if p.Archived == archived && !have[p.Id] {
			res.GetProjects().Projects = append(res.GetProjects().Projects, p)
		}
	}
	latest := func(p *pb.Project) int64 {
		if p.GetLastMessage().GetAtMs() > 0 {
			return p.GetLastMessage().GetAtMs()
		}
		return p.GetCreatedMs()
	}
	sort.SliceStable(res.GetProjects().Projects, func(i, j int) bool {
		a, b := res.GetProjects().Projects[i], res.GetProjects().Projects[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		return latest(a) > latest(b)
	})
	return res, true, nil
}

// everywhere answers a request that spans projects (the list of projects, the Inbox): the broker's own answer,
// with what each computer that holds projects adds to it. A computer that is away adds nothing until it is back.
func (r *Routed) everywhere(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request, add func(all, theirs *pb.Response)) (*pb.Response, bool, error) {
	res, ok, err := r.Local.Request(ctx, who, viewer, req)
	if err != nil || !ok {
		return res, ok, err
	}
	for _, machine := range r.Homes.RunningHomes() {
		if theirs, err := r.Relay.Ask(ctx, who.UserID, who.Name, machine, "", req); err == nil {
			add(res, theirs)
		}
	}
	return res, true, nil
}

func (r *Routed) ViewerGone(viewer desktops.Viewer) { r.Local.ViewerGone(viewer) }

// heartbeat gives each place its own part of a computer's list of running runs: a place takes a run it does not
// know for one that moved away and cancels it, and one it shows as running and does not hear of for lost.
func (r *Routed) heartbeat(ctx context.Context, d *computers.Machine, hb *pb.Heartbeat) (*pb.Response, bool, error) {
	theirs := map[string][]string{}
	var ours []string
	for _, run := range hb.GetRuns() {
		if owner := r.Homes.Owner(ctx, "run", run); owner != "" {
			theirs[owner] = append(theirs[owner], run)
		} else {
			ours = append(ours, run)
		}
	}
	for _, home := range r.Homes.RunningHomes() {
		go func() {
			hctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			_, _ = r.Homes.FromMachine(hctx, home, d.ID, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: theirs[home]}}})
		}()
	}
	return r.Local.FromMachine(ctx, d, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: ours}}})
}

func (r *Routed) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
	if hb, ok := req.Params.(*pb.Request_Heartbeat); ok {
		return r.heartbeat(ctx, d, hb.Heartbeat)
	}
	// A screen is shown by the broker, whichever place holds the run; only the still for the thread's cover is the
	// records' business.
	if fr := req.GetScreenFrame(); fr != nil && !fr.Cover {
		return r.Local.FromMachine(ctx, d, req)
	}
	if kind, id := madeBy(req); id != "" {
		if owner := r.Homes.Owner(ctx, kind, id); owner != "" {
			res, err := r.Homes.FromMachine(ctx, owner, d.ID, req)
			return res, true, err
		}
		done := r.Homes.Own()
		if owner := r.Homes.Owner(ctx, kind, id); owner != "" {
			done()
			res, err := r.Homes.FromMachine(ctx, owner, d.ID, req)
			return res, true, err
		}
		defer done()
	}
	return r.Local.FromMachine(ctx, d, req)
}

func (r *Routed) MachineOnline(ctx context.Context, d *computers.Machine) {
	r.Local.MachineOnline(ctx, d)
	// A computer that was away while projects were deleted removes what it keeps of them.
	if r.Homes != nil {
		r.Homes.TellForgets(ctx, d)
	}
}

func (r *Routed) MachineGone(ctx context.Context, machine string) { r.Local.MachineGone(ctx, machine) }

func (r *Routed) MachineLost(ctx context.Context, machine, why string) {
	done := r.Homes.Own()
	r.Local.MachineLost(ctx, machine, why)
	done()
	r.Homes.Tell(ctx, &pb.HostFrame{Kind: tunnel.KindMachineLost, Machine: machine, Body: []byte(why)})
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
	evs, err := s.Local.Replay(ctx, stream, after, upto)
	if err != nil || !s.Homes.Shared(stream) {
		return evs, err
	}
	// A stream every project writes to: what the broker stored of it, and what it keeps in memory of the projects
	// on their computers, in the one order of their seqs.
	evs = append(evs, s.Homes.Kept(stream, after, upto)...)
	slices.SortStableFunc(evs, func(a, b *pb.StreamEvent) int { return cmp.Compare(a.Seq, b.Seq) })
	return evs, nil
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
