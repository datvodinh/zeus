package gateway

import (
	"cmp"
	"context"
	"slices"
	"sort"
	"strings"
	"time"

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

// Routed is the project side as the sockets see it: the broker holds no project, so a request about one goes to
// the computer that holds its records, and the broker answers only what is its own (your agents and rules, the
// screens it shows, its GitHub App's repositories, the cards of computers that want to join, the usage meters).
type Routed struct {
	// Local is the part of the project side the broker runs itself, for what names no project.
	Local Project
	Homes *homes.Service
	Relay *relay.Service
	// Cards are the cards of computers that want to join, the only approvals the broker keeps.
	Cards Cards
	// WakeWait is how long a new project waits for its computer's project side (20 s when zero).
	WakeWait time.Duration
	// CheckHost refuses a named computer that cannot run a coordinator; nil checks nothing.
	CheckHost func(ctx context.Context, machine string) error
	// MachineName names a computer in a refusal; nil leaves its id.
	MachineName func(ctx context.Context, machine string) string
	// PickHost is the computer a new project's coordinator runs on when you named none: the first connected one
	// that can, one paired for coordinators before the others. "" when there is none yet. Set once, at start.
	PickHost func(ctx context.Context) string
	// Delete deletes a project wherever its records are (project.delete); the socket checked the step-up.
	Delete func(ctx context.Context, who auth.Identity, id string) error
	// SteppedUp says the person's session confirmed with its passkey a moment ago.
	SteppedUp func(ctx context.Context, who auth.Identity) bool
	// Audit writes what was done to the audit log, for what the broker answers itself. Set once, at start.
	Audit func(ctx context.Context, actor, action string, detail any)
}

// Cards are the cards that ask you to approve a computer that wants to join (fleet.Cards).
type Cards interface {
	Pending(ctx context.Context) ([]*pb.Approval, error)
	// Resolve decides one from the Inbox; mine is false when id is not such a card.
	Resolve(ctx context.Context, who auth.Identity, res *pb.ApprovalResolve) (mine bool, err error)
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
		// An editor's: the records of the threads it shows answer (the broker filled them in from the session).
		if th := p.GitCredentialGet.GetThreads(); p.GitCredentialGet.GetEditorSession() != "" && len(th) > 0 {
			return "thread", th[0]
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
	res, ok, err := r.request(ctx, who, viewer, req)
	if _, trees := req.Params.(*pb.Request_EditorTreesGet); trees && fromOldDaemon(err) {
		return nil, true, errOldDaemon
	}
	return res, ok, err
}

func (r *Routed) request(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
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
		return r.newProject(ctx, who, req)
	case *pb.Request_ProjectList:
		return r.projects(ctx, who, viewer, req, p.ProjectList.GetArchived())
	case *pb.Request_ApprovalList:
		return r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
			all.GetApprovals().Approvals = append(all.GetApprovals().Approvals, theirs.GetApprovals().GetApprovals()...)
		})
	case *pb.Request_ApprovalResolve:
		if r.Cards != nil {
			if mine, err := r.Cards.Resolve(ctx, who, p.ApprovalResolve); mine {
				return nil, true, err
			}
		}
	case *pb.Request_QuestionList:
		return r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
			all.GetQuestions().Questions = append(all.GetQuestions().Questions, theirs.GetQuestions().GetQuestions()...)
		})
	case *pb.Request_UsageList:
		return r.everywhere(ctx, who, viewer, req, addUsage)
	case *pb.Request_NodeCalls:
		return r.everywhere(ctx, who, viewer, req, addNodeCalls)
	case *pb.Request_FilesSearch:
		// With no project it searches every project's files, wherever each project's records are.
		if p.FilesSearch.GetProject() == "" {
			return r.everywhere(ctx, who, viewer, req, func(all, theirs *pb.Response) {
				all.GetFileSearch().Names = append(all.GetFileSearch().Names, theirs.GetFileSearch().GetNames()...)
				all.GetFileSearch().Lines = append(all.GetFileSearch().Lines, theirs.GetFileSearch().GetLines()...)
			})
		}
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
		case *pb.Request_AgentSet, *pb.Request_AgentDelete, *pb.Request_RuleDelete:
			// The computers that hold projects place with your agents and ask with your rules: they take the change
			// now, not at the next second's pass, so what comes right after it sees it.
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
		return nil, true, notFound(kind)
	}
	project := ""
	if kind == "project" {
		project = id
	}
	res, err := r.Relay.Ask(r.stepped(ctx, who, req), who.UserID, who.Name, owner, project, req)
	return res, true, err
}

// stepped marks ctx for a request the project's computer answers only after a passkey (always allowing a machine),
// when this person confirmed with theirs a moment ago: the computer takes the broker's word, having no sessions.
func (r *Routed) stepped(ctx context.Context, who auth.Identity, req *pb.Request) context.Context {
	asks := req.GetQuestionAnswer() != nil || len(req.GetProjectUpdate().GetAllowMachines()) > 0 || len(req.GetProjectCreate().GetMachines()) > 0
	if asks && r.SteppedUp != nil && r.SteppedUp(ctx, who) {
		return relay.Stepped(ctx)
	}
	return ctx
}

// notFound is the answer about a thing no computer's records hold.
func notFound(kind string) error { return wire.Errf("not_found", "no such %s", kind) }

// projects is the list of projects: those each computer holds, and for a computer that is away the rows it last
// sent, marked away. Pinned first, then the latest message first, as each place orders its own.
func (r *Routed) projects(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request, archived bool) (*pb.Response, bool, error) {
	res, err := r.own(ctx, who, viewer, req)
	if err != nil {
		return nil, true, err
	}
	// A computer that does not answer is one whose connection is ending before the broker has marked it away: its
	// projects are listed as it last sent them, not left out for that moment.
	var silent []string
	for _, machine := range r.Homes.RunningHomes() {
		theirs, err := r.Relay.Ask(ctx, who.UserID, who.Name, machine, "", req)
		if err != nil {
			silent = append(silent, machine)
			continue
		}
		// A project that is on its way to a computer can be in both answers for a moment: the computer's is the one
		// that stays.
		for _, p := range theirs.GetProjects().GetProjects() {
			res.GetProjects().Projects = slices.DeleteFunc(res.GetProjects().Projects, func(o *pb.Project) bool { return o.Id == p.Id })
		}
		res.GetProjects().Projects = append(res.GetProjects().Projects, theirs.GetProjects().GetProjects()...)
	}
	have := map[string]bool{}
	for i, p := range res.GetProjects().GetProjects() {
		have[p.Id] = true
		res.GetProjects().Projects[i] = r.Homes.Lay(p)
	}
	for _, p := range r.Homes.AwayProjects(ctx, silent...) {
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

// everywhere answers a request that spans projects (the list of projects, the Inbox): the broker's own part, with
// what each computer that holds projects adds to it. A computer that is away adds nothing until it is back.
func (r *Routed) everywhere(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request, add func(all, theirs *pb.Response)) (*pb.Response, bool, error) {
	res, err := r.own(ctx, who, viewer, req)
	if err != nil {
		return nil, true, err
	}
	for _, machine := range r.Homes.RunningHomes() {
		if theirs, err := r.Relay.Ask(ctx, who.UserID, who.Name, machine, "", req); err == nil {
			add(res, theirs)
		}
	}
	return res, true, nil
}

// own is the broker's part of a request that spans projects: the cards of computers that want to join, the usage
// meters, and nothing of any project.
func (r *Routed) own(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, error) {
	switch req.Params.(type) {
	case *pb.Request_ApprovalList:
		var cards []*pb.Approval
		if r.Cards != nil {
			var err error
			if cards, err = r.Cards.Pending(ctx); err != nil {
				return nil, err
			}
		}
		return &pb.Response{Result: &pb.Response_Approvals{Approvals: &pb.Approvals{Approvals: cards}}}, nil
	case *pb.Request_UsageList:
		res, ok, err := r.Local.Request(ctx, who, viewer, req)
		if err != nil || ok {
			return res, err
		}
		return &pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{}}}, nil
	case *pb.Request_ProjectList:
		return &pb.Response{Result: &pb.Response_Projects{Projects: &pb.Projects{}}}, nil
	case *pb.Request_QuestionList:
		return &pb.Response{Result: &pb.Response_Questions{Questions: &pb.Questions{}}}, nil
	case *pb.Request_NodeCalls:
		return &pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: &pb.NodeCallList{}}}, nil
	case *pb.Request_FilesSearch:
		return &pb.Response{Result: &pb.Response_FileSearch{FileSearch: &pb.FileSearchResult{}}}, nil
	case *pb.Request_ScheduleList:
		return &pb.Response{Result: &pb.Response_Schedules{Schedules: &pb.Schedules{}}}, nil
	}
	return nil, wire.Errf("internal", "no part of the broker's own for %T", req.Params)
}

func (r *Routed) ViewerGone(viewer desktops.Viewer) { r.Local.ViewerGone(viewer) }

// heartbeat gives each computer that holds projects its own part of what a computer runs: it cancels a run it does not
// know and takes one it does not hear of for lost. A run nobody holds is cancelled only once every one of them said so
// (homes.Whose). A turn nobody is found for goes to each: the one that knows it must not take it for lost.
func (r *Routed) heartbeat(ctx context.Context, d *computers.Machine, hb *pb.Heartbeat) (*pb.Response, bool, error) {
	theirs := map[string][]string{}
	for _, run := range hb.GetRuns() {
		owner, nobodys := r.Homes.Whose(ctx, "run", run)
		if owner != "" {
			theirs[owner] = append(theirs[owner], run)
		} else if nobodys {
			_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: run, Reason: "moved"}}})
		}
	}
	wakes := map[string][]*pb.RunningWake{}
	for _, w := range hb.GetWakes().GetWakes() {
		owner, _ := r.Homes.Whose(ctx, "wake", w.GetWake())
		wakes[owner] = append(wakes[owner], w)
	}
	for _, home := range r.Homes.RunningHomes() {
		part := &pb.Heartbeat{Runs: theirs[home]}
		if hb.Wakes != nil {
			part.Wakes = &pb.MachineWakes{Wakes: slices.Concat(wakes[home], wakes[""])}
		}
		go func() {
			hctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			_, _ = r.Homes.FromMachine(hctx, home, d.ID, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: part}})
		}()
	}
	return nil, true, nil
}

func (r *Routed) FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
	if hb, ok := req.Params.(*pb.Request_Heartbeat); ok {
		return r.heartbeat(ctx, d, hb.Heartbeat)
	}
	// A screen is shown by the broker, whichever computer holds the run; only the still for the thread's cover is
	// the records' business.
	if fr := req.GetScreenFrame(); fr != nil && !fr.Cover {
		return r.Local.FromMachine(ctx, d, req)
	}
	if kind, id := madeBy(req); id != "" {
		owner := r.Homes.Owner(ctx, kind, id)
		if owner == "" {
			return nil, true, r.nowhere(ctx, kind, id)
		}
		res, err := r.Homes.FromMachine(ctx, owner, d.ID, req)
		return res, true, err
	}
	return r.Local.FromMachine(ctx, d, req)
}

// nowhere is the answer about a thing no connected computer holds. A coordinator turn keeps what it has to say until
// its project hears it, so it is told whether the project can still come back.
func (r *Routed) nowhere(ctx context.Context, kind, id string) error {
	if kind == "wake" {
		if _, nobodys := r.Homes.Whose(ctx, kind, id); !nobodys {
			return &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
		}
	}
	return notFound(kind)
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
	r.Local.MachineLost(ctx, machine, why)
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
