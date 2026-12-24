package chat

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/project/journals"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// On the durable core (docs/projects/durable-core) a project's coordinator is an agent like those of its threads: its
// computer keeps its journal and has it in a stay, and what is said to it waits in its mail. A wake is one thing said to
// it. It gets them one at a time, so each has a turn, tools and a time limit of its own.

// longJournal is after how many lines a coordinator gets a new journal: it takes the last session along, and what else
// it has to know is in the project.
const longJournal = 5000

const stayPrefix = "cs_"

// ProjectOfStay is the project whose coordinator has a stay, or "" when a run is none. The id says it, so that whoever
// has the project can also speak of a stay that is over.
func ProjectOfStay(run string) string {
	id, ok := strings.CutPrefix(run, stayPrefix)
	k := strings.LastIndexByte(id, '_')
	if !ok || k < 0 {
		return ""
	}
	return id[:k]
}

// Stays parts the runs of a computer: those of threads, and the stays of coordinators.
func Stays(runs []string) (threads, stays []string) {
	for _, id := range runs {
		if ProjectOfStay(id) == "" {
			threads = append(threads, id)
		} else {
			stays = append(stays, id)
		}
	}
	return threads, stays
}

// yours are the kinds of wake that are a person's own words. They come before any news (NextWakeOf).
var yours = map[string]bool{"chat.message": true, "decision.answered": true, "message.edited": true, "message.deleted": true}

// alone has one at a time give a project's coordinator work, move it or take what comes of it.
func (s *Coordinator) alone(project string) (free func()) {
	mu, _ := s.each.LoadOrStore(project, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	return mu.(*sync.Mutex).Unlock
}

// journaled says whether a project's coordinator is an agent with a journal on a computer.
func (s *Coordinator) journaled(ctx context.Context, project, machine string) (bool, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil || pr.Core != journals.Core {
		return false, err
	}
	m, err := s.q.GetMachine(ctx, machine)
	return err == nil && computers.FactsOf(m).AllAgents, err
}

// held are the wakes of coordinators that go on with them by themselves.
func (s *Coordinator) held(ctx context.Context) ([]string, error) {
	held, err := s.q.HeldWakes(ctx)
	if noTable(err) {
		err = nil
	}
	return text.NonNil(held), err
}

// noTable: the records are from before a coordinator could have a journal.
func noTable(err error) bool {
	e, ok := errors.AsType[*pgconn.PgError](err)
	return ok && e.Code == "42P01"
}

// forget has a project's coordinator begin anew the next time it has a journal: what it is about to do is in none.
func (s *Coordinator) forget(ctx context.Context, project string) error {
	err := s.q.ForgetCoordinator(ctx, project)
	if noTable(err) {
		return nil
	}
	return err
}

// Requeue: the project side was started again. The turns that went with it are handed out again.
func (s *Coordinator) Requeue(ctx context.Context) {
	held, err := s.held(ctx)
	if err == nil {
		err = s.q.RequeueRunningWakes(ctx, held)
	}
	if err != nil {
		s.logger.Error("hand out again what was running", "err", err)
	}
}

// agentOf is a project's coordinator with its journal; both are empty when it has none yet.
func (s *Coordinator) agentOf(ctx context.Context, project string) (r store.CoordinatorAgent, j *journals.Journal, err error) {
	r, err = s.q.GetCoordinatorAgent(ctx, project)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.CoordinatorAgent{ProjectID: project}, &journals.Journal{Idle: true}, nil
	}
	if err == nil {
		j, err = s.Journals.Read(ctx, r.Agent)
	}
	return r, j, err
}

// giveWake has a project's coordinator work on its next wake, once it is done with the last one.
func (s *Coordinator) giveWake(ctx context.Context, project string, d *computers.Machine) {
	free := s.alone(project)
	defer free()
	w, err := s.q.NextWakeOf(ctx, project)
	if err != nil {
		return
	}
	r, j, err := s.agentOf(ctx, project)
	if err != nil {
		s.logger.Error("read a coordinator", "project", project, "err", err)
		return
	}
	if r.Stay != "" && r.MachineID == d.ID && (!j.Idle || len(j.Mail) > 0) {
		return
	}
	h, cs := s.hostOf(ctx, project)
	had, old := r, ""
	stays := r.Stay != "" && r.MachineID == d.ID && r.Harness == h.Harness && r.Model == h.Model
	if !stays {
		if r.Agent == "" || j.N > longJournal {
			if r.Session = cs.HostSession; r.Agent != "" && r.Harness != h.Harness {
				r.Session = ""
			}
			old, r.Agent, j = r.Agent, ids.New("co"), &journals.Journal{Idle: true}
		}
		r.Stay, r.MachineID, r.Harness, r.Model = ids.New(stayPrefix+project), d.ID, h.Harness, h.Model
	}
	item := s.wakeItem(ctx, &w)
	err = s.host.EmitAll(ctx, eventlog.ChatStream(project), []*pb.StreamEvent{working(w.ID, true)}, func(q *store.Queries) error {
		if n, err := q.BeginWake(ctx, w.ID); err != nil || n == 0 {
			return cmp.Or(err, error(errNoWake))
		}
		if old != "" {
			if err := q.DropJournal(ctx, old); err != nil {
				return err
			}
		}
		if err := journals.Say(ctx, q, project, r.Agent, item); err != nil {
			return err
		}
		if !stays {
			if err := journals.Give(ctx, q, r.Agent, r.Stay); err != nil {
				return err
			}
		}
		return q.GiveCoordinatorWake(ctx, store.GiveCoordinatorWakeParams{
			ProjectID: project, Agent: r.Agent, Stay: r.Stay, MachineID: r.MachineID, Harness: r.Harness, Model: r.Model,
			Session: r.Session, Wake: w.ID, Since: int64(j.N),
		})
	})
	if err != nil {
		s.logger.Error("give a coordinator its next wake", "project", project, "err", err)
		return
	}
	r.Wake = w.ID
	if stays {
		s.sendMail(ctx, &r)
		return
	}
	s.begin(ctx, &had, &r, d)
}

// wakeItem is a wake as the coordinator hears it. Handed out again, it is said again.
func (s *Coordinator) wakeItem(ctx context.Context, w *store.Wake) *pb.AgentItem {
	i := &pb.AgentItem{Id: fmt.Sprintf("%s:%d", w.ID, w.Attempts+1), Text: w.Envelope}
	var env map[string]any
	if json.Unmarshal([]byte(w.Envelope), &env) == nil {
		i.Text = "New event (" + w.Kind + "):\n" + w.Envelope
	}
	if yours[w.Kind] {
		i.From = "human"
	}
	if yours[w.Kind] || w.Kind == machineGone {
		if st, err := s.now(ctx, w.ProjectID); err == nil {
			i.Context = "How your project stands now:\n" + st.brief().String()
		}
	}
	return i
}

// goOn has a coordinator go on in a stay on d, with the host whose turn it is, as far as its journal says.
func (s *Coordinator) goOn(ctx context.Context, r store.CoordinatorAgent, d *computers.Machine) {
	ok, err := s.journaled(ctx, r.ProjectID, d.ID)
	switch {
	case err != nil:
		return
	case !ok:
		s.handBack(ctx, &r)
		return
	}
	h, _ := s.hostOf(ctx, r.ProjectID)
	had := r
	r.Stay, r.MachineID, r.Harness, r.Model = ids.New(stayPrefix+r.ProjectID), d.ID, h.Harness, h.Model
	err = s.host.EmitAll(ctx, eventlog.ChatStream(r.ProjectID), nil, func(q *store.Queries) error {
		if err := q.MoveCoordinator(ctx, store.MoveCoordinatorParams{ProjectID: r.ProjectID, Stay: r.Stay, MachineID: r.MachineID, Harness: r.Harness, Model: r.Model}); err != nil {
			return err
		}
		return journals.Give(ctx, q, r.Agent, r.Stay)
	})
	if err != nil {
		s.logger.Error("move a coordinator", "project", r.ProjectID, "err", err)
		return
	}
	s.begin(ctx, &had, &r, d)
}

// begin has a new stay begin on d. The one before it, on the same computer, makes room for it by itself.
func (s *Coordinator) begin(ctx context.Context, had, r *store.CoordinatorAgent, d *computers.Machine) {
	s.Journals.Changed(r.Agent)
	if had.Stay != "" && had.MachineID != r.MachineID {
		if o := s.online.Get(had.MachineID); o != nil {
			cancelStay(ctx, o, had.Stay)
		}
	}
	s.assign(ctx, r, d)
}

func cancelStay(ctx context.Context, d *computers.Machine, stay string) {
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: stay, Reason: "moved"}}})
}

// handBack gives a wake back to be handed out without a journal: that is what its computer knows.
func (s *Coordinator) handBack(ctx context.Context, r *store.CoordinatorAgent) {
	err := s.host.EmitAll(ctx, eventlog.ChatStream(r.ProjectID), []*pb.StreamEvent{working(r.Wake, false)}, func(q *store.Queries) error {
		if err := q.RequeueWake(ctx, r.Wake); err != nil {
			return err
		}
		return q.ForgetCoordinator(ctx, r.ProjectID)
	})
	if err != nil {
		s.logger.Error("give a wake back", "wake", r.Wake, "err", err)
		return
	}
	s.KickWakes()
}

// drops has a coordinator drop what it has left of its wake.
func drops(ctx context.Context, q *store.Queries, r *store.CoordinatorAgent, j *journals.Journal) error {
	if r.Stay == "" && j.N == 0 {
		return journals.Take(ctx, q, r.Agent, j.Mail...)
	}
	return journals.Say(ctx, q, r.ProjectID, r.Agent, &pb.AgentItem{Id: "settle:" + r.Wake, From: "human", Do: journals.Settle})
}

// assign sends a computer the stay it has to begin. Sent again, it begins once.
func (s *Coordinator) assign(ctx context.Context, r *store.CoordinatorAgent, d *computers.Machine) {
	j, err := s.Journals.Read(ctx, r.Agent)
	pack := ""
	if err == nil {
		pack, err = s.contextPack(ctx, r.ProjectID)
	}
	if err != nil {
		s.logger.Error("a coordinator's stay is not sent", "stay", r.Stay, "err", err)
		return
	}
	stay := &pb.AgentStay{Lines: j.N, Items: j.Mail, Wake: r.Wake, Context: pack}
	if j.N == 0 {
		stay.Session = r.Session
	}
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: &pb.RunAssigned{
		Run:    &pb.Run{Id: r.Stay, Thread: r.Agent, Harness: r.Harness, Model: r.Model, Machine: d.ID, MachineName: d.Name()},
		Thread: &pb.Thread{Id: r.Agent, Project: r.ProjectID, Title: "Coordinator"},
		Agent:  stay,
	}}})
}

// sendMail sends a coordinator all that waits for it.
func (s *Coordinator) sendMail(ctx context.Context, r *store.CoordinatorAgent) {
	d := s.online.Get(r.MachineID)
	if d == nil || r.Stay == "" {
		return // it is told with the first word of its computer, or with its next stay
	}
	if j, err := s.Journals.Read(ctx, r.Agent); err == nil && len(j.Mail) > 0 {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: r.Stay, Items: j.Mail}}})
	}
}

// Tend hears from a computer which stays of coordinators it has (its heartbeat): it is sent what waits for them, one that
// is not known is over, and one that began there and is gone is lost, so Loop has the coordinator go on in another.
func (s *Coordinator) Tend(ctx context.Context, d *computers.Machine, has []string) {
	rs, err := s.q.CoordinatorAgentsOn(ctx, d.ID)
	if err != nil {
		return
	}
	for k := range rs {
		s.tend(ctx, rs[k].ProjectID, d, has)
	}
	for _, id := range has {
		if !slices.ContainsFunc(rs, func(r store.CoordinatorAgent) bool { return r.Stay == id }) {
			cancelStay(ctx, d, id)
		}
	}
}

func (s *Coordinator) tend(ctx context.Context, project string, d *computers.Machine, has []string) {
	free := s.alone(project)
	defer free()
	r, err := s.q.GetCoordinatorAgent(ctx, project)
	if err != nil || r.Stay == "" || r.MachineID != d.ID {
		return
	}
	switch {
	case s.gone(r.Stay, !slices.Contains(has, r.Stay) && s.Journals.Began(ctx, r.Agent, r.Stay)):
		s.logger.Info("a coordinator's stay is lost", "stay", r.Stay)
		if s.leaves(ctx, &r) == nil {
			s.KickWakes()
		}
	case slices.Contains(has, r.Stay):
		s.sendMail(ctx, &r)
	case !s.Journals.Began(ctx, r.Agent, r.Stay):
		s.assign(ctx, &r, d)
	}
}

// gone counts the heartbeats in a row that leave out a stay, and says whether it is lost by that.
func (s *Coordinator) gone(stay string, out bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !out {
		delete(s.unheard, stay)
		return false
	}
	if s.unheard[stay]++; s.unheard[stay] < lostAfter {
		return false
	}
	delete(s.unheard, stay)
	return true
}

// leaves: a coordinator is in no stay any more, and that one adds nothing to its journal.
func (s *Coordinator) leaves(ctx context.Context, r *store.CoordinatorAgent) error {
	err := s.host.EmitAll(ctx, eventlog.ChatStream(r.ProjectID), nil, func(q *store.Queries) error {
		if err := q.EndCoordinatorStay(ctx, store.EndCoordinatorStayParams{ProjectID: r.ProjectID, Stay: r.Stay}); err != nil {
			return err
		}
		return q.LetJournalGo(ctx, store.LetJournalGoParams{Agent: r.Agent, Run: r.Stay})
	})
	if err != nil {
		s.logger.Error("end a coordinator's stay", "stay", r.Stay, "err", err)
		return err
	}
	s.Journals.Changed(r.Agent)
	r.Stay = ""
	return nil
}

// show has the chats of the coordinators on a computer say that they work, or that they do not for now: it came back or
// went away.
func (s *Coordinator) show(ctx context.Context, machine string, on bool) {
	rs, err := s.q.CoordinatorAgentsOn(ctx, machine)
	if err != nil {
		return
	}
	for k := range rs {
		if w, err := s.q.GetWake(ctx, rs[k].Wake); err == nil && w.State == "running" {
			s.coordWorking(ctx, w.ProjectID, w.ID, on)
		}
	}
	if d := s.online.Get(machine); on && d != nil {
		for k := range rs {
			s.comesBack(ctx, rs[k].ProjectID, d)
		}
	}
}

// comesBack sends a stay again that may not have arrived, or what waits for the one that is there.
func (s *Coordinator) comesBack(ctx context.Context, project string, d *computers.Machine) {
	free := s.alone(project)
	defer free()
	r, err := s.q.GetCoordinatorAgent(ctx, project)
	switch {
	case err != nil || r.Stay == "" || r.MachineID != d.ID:
	case s.Journals.Began(ctx, r.Agent, r.Stay):
		s.sendMail(ctx, &r)
	default:
		s.assign(ctx, &r, d)
	}
}

// stayOf is the coordinator that a computer speaks for. It is an error when that has another stay by now, or none.
func (s *Coordinator) stayOf(ctx context.Context, d *computers.Machine, run string) (store.CoordinatorAgent, error) {
	r, err := s.q.GetCoordinatorAgent(ctx, ProjectOfStay(run))
	switch {
	case errors.Is(err, pgx.ErrNoRows) || err == nil && r.Stay != run:
		return r, errStayOver
	case err != nil:
		return r, err
	case r.MachineID != d.ID:
		return r, wire.Errf("forbidden", "not your run")
	}
	return r, nil
}

var errStayOver = wire.Errf("conflict", "another run has the agent now")
