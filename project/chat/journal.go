package chat

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/journals"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// FromStay takes what a computer says of a coordinator's stay. ok is false when the request is about none.
func (s *Coordinator) FromStay(ctx context.Context, d *computers.Machine, req *pb.Request) (res *pb.Response, ok bool, err error) {
	var about interface{ GetRun() string }
	switch p := req.Params.(type) {
	case *pb.Request_RunAccept:
		about = p.RunAccept
	case *pb.Request_RunLines:
		about = p.RunLines
	case *pb.Request_JournalGet:
		about = p.JournalGet
	case *pb.Request_AgentTool:
		about = p.AgentTool
	case *pb.Request_UsageReport:
		about = p.UsageReport
	case *pb.Request_RunFinish:
		about = p.RunFinish
	default:
		return nil, false, nil
	}
	project := ProjectOfStay(about.GetRun())
	if project == "" {
		return nil, false, nil
	}
	switch p := req.Params.(type) {
	case *pb.Request_AgentTool:
		out, err := s.stayTool(ctx, d, p.AgentTool)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: out}}, true, nil
	case *pb.Request_JournalGet:
		r, err := s.stayOf(ctx, d, p.JournalGet.Run)
		if err != nil {
			return nil, true, err
		}
		page, err := s.Journals.Page(ctx, r.Agent, p.JournalGet.After)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_AgentLines{AgentLines: page}}, true, nil
	}
	free := s.alone(project)
	defer free()
	switch p := req.Params.(type) {
	case *pb.Request_RunAccept:
		return nil, true, s.accepted(ctx, d, p.RunAccept)
	case *pb.Request_RunLines:
		ack, err := s.lines(ctx, d, p.RunLines)
		if err != nil {
			return nil, true, err
		}
		return &pb.Response{Result: &pb.Response_RunLinesAck{RunLinesAck: ack}}, true, nil
	case *pb.Request_UsageReport:
		// Of what it says of its limits only this is used: when the one that it met is over.
		if u := p.UsageReport.Usage; u.GetStatus() == "limited" {
			s.mu.Lock()
			s.resets[project] = u.ResetsMs
			s.mu.Unlock()
		}
	case *pb.Request_RunFinish:
		return nil, true, s.finished(ctx, d, p.RunFinish)
	}
	return nil, true, nil
}

// accepted: a coordinator's program runs, in this session of its harness.
func (s *Coordinator) accepted(ctx context.Context, d *computers.Machine, a *pb.RunAccept) error {
	r, err := s.stayOf(ctx, d, a.Run)
	if err == nil {
		err = s.session(ctx, &r, a.NativeSession)
	}
	return err
}

// session is kept with the project too: its coordinator's next journal begins with that.
func (s *Coordinator) session(ctx context.Context, r *store.CoordinatorAgent, id string) error {
	if id == "" {
		return nil
	}
	if err := s.q.SetCoordinatorSession(ctx, store.SetCoordinatorSessionParams{ProjectID: r.ProjectID, Stay: r.Stay, Session: id}); err != nil {
		return err
	}
	return s.q.SetHostSession(ctx, store.SetHostSessionParams{ProjectID: r.ProjectID, HostSession: id})
}

// lines stores the next lines of a coordinator's journal, with what the chat is shown of them, and has it go on by them.
func (s *Coordinator) lines(ctx context.Context, d *computers.Machine, p *pb.RunLines) (*pb.RunLinesAck, error) {
	r, err := s.stayOf(ctx, d, p.Run)
	if err != nil {
		return nil, err
	}
	j, err := s.Journals.Read(ctx, r.Agent)
	if err != nil {
		return nil, err
	}
	lines, err := s.Journals.News(ctx, j, p.Lines)
	if err != nil {
		return nil, err
	}
	if len(lines) > 0 {
		var reply *wakeReply
		if r.Reply > 0 {
			reply = &wakeReply{cut: r.Reply > 1}
		}
		evs := shown(r.Wake, lines, reply)
		if err := s.Journals.Store(ctx, j, lines, eventlog.ChatStream(r.ProjectID), evs, func(q *store.Queries) error {
			if reply == nil || !reply.cut || r.Reply > 1 {
				return nil
			}
			return q.SetCoordinatorReply(ctx, store.SetCoordinatorReplyParams{ProjectID: r.ProjectID, Wake: r.Wake, Reply: 2})
		}); err != nil {
			return nil, err
		}
		// They are stored: what follows from them does not end with the one who sent them.
		ctx := context.WithoutCancel(ctx)
		for _, l := range lines {
			run := store.Run{ID: r.Stay, MachineID: pgval.PText(r.MachineID), Harness: r.Harness, Model: r.Model}
			s.Hub.Cost(ctx, run, l.Event.GetTurnEnd().GetCostUsd())
		}
		s.follow(ctx, r.ProjectID, nil)
	}
	ack := &pb.RunLinesAck{Upto: j.N}
	if now, j, err := s.agentOf(ctx, r.ProjectID); err == nil && now.Stay == p.Run {
		ack.Items = j.Mail
	}
	return ack, nil
}

// shown is what the chat gets of the lines of a coordinator: what its host wrote and did, as that of the wake it has. An
// event keeps its id, under the stay that it is from.
func shown(wake string, lines []*pb.AgentLine, reply *wakeReply) []*pb.StreamEvent {
	var evs []*pb.StreamEvent
	for _, l := range lines {
		if l.Event == nil {
			continue
		}
		ev := &pb.StreamEvent{Id: l.Event.Id, TsMs: l.Event.TsMs, Body: l.Event.Body}
		if ev.Id == "" {
			ev.Id = ids.New("ev")
		}
		ev.Id = l.Run[strings.LastIndexByte(l.Run, '_')+1:] + ":" + ev.Id
		evs = append(evs, ev)
	}
	return liveChat(wake, evs, reply)
}

// finished: a stay is over. A coordinator that is not done with its wake goes on in another one, and one that could not
// begin or go on there does with the next host.
func (s *Coordinator) finished(ctx context.Context, d *computers.Machine, f *pb.RunFinish) error {
	r, err := s.stayOf(ctx, d, f.Run)
	if errors.Is(err, errStayOver) {
		return nil
	}
	if err == nil {
		err = s.session(ctx, &r, f.NativeSession)
	}
	if err == nil {
		err = s.leaves(ctx, &r)
	}
	if err != nil {
		return err
	}
	var broke *ending
	if f.State == "failed" {
		s.logger.Warn("a coordinator's stay failed", "stay", f.Run, "err", f.Error)
		if broke = (&ending{outcome: "error", last: true, on: d.Name()}); f.NoLogin {
			broke.outcome = "no_login"
		}
	}
	s.follow(context.WithoutCancel(ctx), r.ProjectID, broke)
	return nil
}

// works is a project's coordinator, the wake that it had last, and its journal.
func (s *Coordinator) works(ctx context.Context, project string) (r store.CoordinatorAgent, w store.Wake, j *journals.Journal, err error) {
	if r, j, err = s.agentOf(ctx, project); err != nil || r.Wake == "" {
		return r, w, j, err
	}
	w, err = s.q.GetWake(ctx, r.Wake)
	return r, w, j, err
}

// follow has a coordinator go on with its wake, or be done with it, as its journal says. broke is how its last stay ended,
// if that broke. Whatever a caller missed the next one catches up with, and Loop is one every few seconds. The caller has
// the coordinator alone.
func (s *Coordinator) follow(ctx context.Context, project string, broke *ending) {
	r, w, j, err := s.works(ctx, project)
	if err != nil || w.State != "running" {
		return
	}
	d := s.hostMachine(ctx, project)
	if d != nil && r.Stay != "" && r.MachineID != d.ID {
		// The project moved, or its computer was removed.
		if o := s.online.Get(r.MachineID); o != nil {
			cancelStay(ctx, o, r.Stay)
		}
		if s.leaves(ctx, &r) != nil {
			return
		}
	}
	how, err := s.outcome(ctx, &r, &w, j)
	if err != nil {
		return
	}
	e := broke
	switch how {
	case "":
	case "limited":
		s.mu.Lock()
		e = &ending{outcome: "limit", resets: s.resets[project]}
		delete(s.resets, project)
		s.mu.Unlock()
	case "error":
		e = &ending{outcome: how}
	default:
		e = &ending{outcome: "ok"}
	}
	switch {
	case e != nil:
		s.over(ctx, &r, &w, j, e)
	case r.Stay == "" && d != nil:
		s.goOn(ctx, r, d)
	}
}

// outcome is how a coordinator's turn on a wake ended (TurnEnd.reason), or "" while it did not. It is done with the wake at
// the first turn that came to its end and left nothing to do: what it begins by itself after that is no part of it.
func (s *Coordinator) outcome(ctx context.Context, r *store.CoordinatorAgent, w *store.Wake, j *journals.Journal) (string, error) {
	if j.Wants() || j.Ended <= uint64(r.Since) {
		return "", nil
	}
	how, done := "", false
	for n, more := uint64(r.Since), true; more; {
		page, err := s.Journals.Page(ctx, r.Agent, n)
		if err != nil {
			return "", err
		}
		for _, l := range page.Lines {
			n = l.N
			if strings.Contains(l.Got, w.ID) {
				done = false // that was something before the wake
			}
			if l.Over != nil {
				how = l.Event.GetTurnEnd().GetReason()
				done = done || !l.More && how != "error" && how != "limited"
			}
		}
		more = page.More
	}
	switch {
	case done:
		return "completed", nil
	case !j.Idle:
		return "", nil
	}
	return how, nil
}

// over takes how a turn on a wake ended. What follows from it is stored at once, so it counts once.
func (s *Coordinator) over(ctx context.Context, r *store.CoordinatorAgent, w *store.Wake, j *journals.Journal, e *ending) {
	e.took, e.reads = time.Since(w.StartedAt.Time), r.Reads
	if e.outcome != "ok" {
		s.logger.Warn("coordinator wake ended without a reply", "wake", w.ID, "project", w.ProjectID, "outcome", e.outcome)
	}
	hosts, cs, err := s.hostsOf(ctx, w.ProjectID)
	if err != nil {
		return
	}
	v := judge(w, r, &cs, hosts, e, time.Now())
	again := v.state == "queued"
	if !again {
		s.Messages.SettleTags(ctx, w.ProjectID, w.ID)
		v.shown = append([]*pb.StreamEvent{working(w.ID, false)}, v.shown...)
	}
	err = s.host.EmitAll(ctx, eventlog.ChatStream(w.ProjectID), v.shown, func(q *store.Queries) error {
		if v.host != nil {
			if err := q.UpsertCoordinatorState(ctx, *v.host); err != nil {
				return err
			}
		}
		if again {
			return another(ctx, q, r, w, j, v.host != nil)
		}
		if err := q.FinishWake(ctx, store.FinishWakeParams{ID: w.ID, State: v.state}); err != nil || v.state == "done" {
			return err
		}
		return drops(ctx, q, r, j)
	})
	if err != nil {
		s.logger.Error("the end of a coordinator's turn", "wake", w.ID, "err", err)
		return
	}
	if v.host == nil {
		s.sendMail(ctx, r)
	}
	s.KickWakes()
}

// another has a coordinator go on with what it left open of its wake, in a turn that counts as another one: right where it
// is, or with the next host, whose stay Loop begins.
func another(ctx context.Context, q *store.Queries, r *store.CoordinatorAgent, w *store.Wake, j *journals.Journal, moves bool) error {
	if err := q.TryWakeAgain(ctx, w.ID); err != nil {
		return err
	}
	if err := q.TryCoordinatorAgain(ctx, store.TryCoordinatorAgainParams{ProjectID: w.ProjectID, Since: int64(j.N)}); err != nil {
		return err
	}
	if !moves {
		i := &pb.AgentItem{Id: fmt.Sprintf("again:%s:%d", w.ID, w.Attempts), From: "human", Do: journals.GoOn}
		return journals.Say(ctx, q, w.ProjectID, r.Agent, i)
	}
	return q.EndCoordinatorStay(ctx, store.EndCoordinatorStayParams{ProjectID: w.ProjectID, Stay: r.Stay})
}

// watch looks after every coordinator that works on a wake: a turn that takes too long ends. passed is the time since the
// last look; it counts while the computer is there. Only Loop calls it.
func (s *Coordinator) watch(ctx context.Context, passed time.Duration) {
	projects, err := s.q.WorkingCoordinators(ctx)
	if err != nil {
		return
	}
	took := map[string]time.Duration{}
	for _, project := range projects {
		s.look(ctx, project, passed, took)
	}
	s.took = took
}

func (s *Coordinator) look(ctx context.Context, project string, passed time.Duration, took map[string]time.Duration) {
	free := s.alone(project)
	defer free()
	r, w, j, err := s.works(ctx, project)
	if err != nil || w.State != "running" {
		return
	}
	key := fmt.Sprint(w.ID, ":", w.Attempts)
	t := s.took[key]
	if s.online.Is(r.MachineID) {
		t += passed
	}
	if took[key] = t; t > turnLimit(w.Kind) {
		s.over(ctx, &r, &w, j, &ending{outcome: "timed_out"})
		return
	}
	s.follow(ctx, project, nil)
}

// stayTool carries out a call of a coordinator's tool, once, however often it is sent.
func (s *Coordinator) stayTool(ctx context.Context, d *computers.Machine, p *pb.AgentToolCall) (*pb.AgentToolResult, error) {
	r, err := s.stayOf(ctx, d, p.Run)
	if err != nil {
		return nil, err
	}
	return s.Journals.Call(ctx, r.Agent, p.Run, p.Call, p.Line, func(ctx context.Context, again bool) (string, error) {
		_, w, _, err := s.works(ctx, r.ProjectID)
		switch {
		case again:
			return "", journals.ErrUnknown
		case err != nil:
			return "", err
		case w.State != "running":
			return "", errTurnOver
		}
		return s.coordTool(ctx, &w, p.Tool, p.ArgsJson)
	})
}

// budget counts what a turn looks at, and refuses it when a person waits for the answer and it looked at enough.
func (s *Coordinator) budget(ctx context.Context, w *store.Wake, tool string) error {
	if !readTools[tool] {
		return nil
	}
	most := int32(math.MaxInt32)
	if w.Kind == "chat.message" {
		most = readBudget
	}
	_, err := s.q.CountCoordinatorRead(ctx, store.CountCoordinatorReadParams{ProjectID: w.ProjectID, Wake: w.ID, Most: most})
	if errors.Is(err, pgx.ErrNoRows) {
		return errRead
	}
	return err
}

// errRead has a turn that looked at enough answer; errTurnOver is for one whose time was up.
var (
	errRead     = wire.Errf("budget", "reply with what you have, or start a thread")
	errTurnOver = wire.Errf("budget", "this turn is over")
)
