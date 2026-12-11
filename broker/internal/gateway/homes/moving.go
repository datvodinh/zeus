package homes

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// SetMoving marks a project as on its way from the broker's records to a computer, or not any more.
func (s *Service) SetMoving(project string, moving bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if moving {
		s.moving[project] = true
	} else {
		delete(s.moving, project)
	}
}

// Moving says whether a thing (a project, thread, run, wake, approval, question or schedule) belongs to a project
// that is on its way to a computer now. It costs nothing while no project moves.
func (s *Service) Moving(ctx context.Context, kind, id string) bool {
	s.mu.Lock()
	none, direct := len(s.moving) == 0, s.moving[id]
	s.mu.Unlock()
	if none || id == "" {
		return false
	}
	if kind == "project" {
		return direct
	}
	table, ok := tunnel.Tables[kind]
	if !ok {
		return false
	}
	// The table name is one of tunnel.Tables.
	q := `SELECT project_id FROM ` + table + ` WHERE id = $1`
	if kind == "run" {
		q = `SELECT t.project_id FROM runs r JOIN threads t ON t.id = r.thread_id WHERE r.id = $1`
	}
	var project string
	if err := s.pool.QueryRow(ctx, q, id).Scan(&project); err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.moving[project]
}

// Own is taken by the broker's own project side for as long as it works on a project it holds: a request, a run that
// moves off a computer, a pass over paused threads. A project is carried to its computer only while none is going
// (Hold), so the broker never does half of something to rows that then leave. The caller calls the result when done.
func (s *Service) Own() (done func()) {
	s.own.RLock()
	return s.own.RUnlock
}

// Hold is taken to carry a project away. ok is false when the broker's own project side is in the middle of
// something; the caller tries again later.
func (s *Service) Hold() (done func(), ok bool) {
	if !s.own.TryLock() {
		return nil, false
	}
	return s.own.Unlock, true
}

// settleWait is how long a request about a project that is on its way to a computer waits for it to arrive.
const settleWait = 20 * time.Second

// Settled waits while the thing's project is on its way to a computer, so a request made in that moment is answered
// by whoever holds the project after it. It says false when the project is still moving after the wait.
func (s *Service) Settled(ctx context.Context, kind, id string) bool {
	if !s.Moving(ctx, kind, id) {
		return true
	}
	end := time.NewTimer(settleWait)
	defer end.Stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-end.C:
			return false
		case <-tick.C:
			if !s.Moving(ctx, kind, id) {
				return true
			}
		}
	}
}

// Moved has every thing looked up again after a project's records went to a computer: what was remembered as the
// broker's own, or as the computer's it left, may be that project's.
func (s *Service) Moved(project, machine string) {
	s.mu.Lock()
	clear(s.owners)
	s.owners["project:"+project] = machine
	s.mu.Unlock()
	// An app that follows one of its streams reads what it lacks from where the project is now: what it asked the
	// computer that held it before may never have been answered.
	s.catchUp()
}

// Held is a project on a computer, with the computers chosen for its coordinator and as its standby as that
// computer last said.
type Held struct {
	Project, Machine, Coordinator, Standby, StandbyFor string
}

// HeldProjects are the projects whose records are on a computer.
func (s *Service) HeldProjects(ctx context.Context) []Held {
	rows, err := s.pool.Query(ctx, `SELECT project_id, machine_id, project FROM project_homes WHERE project IS NOT NULL`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []Held
	for rows.Next() {
		h := Held{}
		var body []byte
		pr := &pb.Project{}
		if rows.Scan(&h.Project, &h.Machine, &body) != nil || proto.Unmarshal(body, pr) != nil {
			continue
		}
		h.Coordinator, h.Standby, h.StandbyFor = pr.CoordinatorMachine, pr.CoordinatorStandby, pr.StandbyFor
		out = append(out, h)
	}
	return out
}

// HostedOn are the projects on a computer whose coordinator runs on machine: as each computer last said, and one
// whose records reached machine before its row did (carried or made there for its coordinator, which runs there).
func (s *Service) HostedOn(ctx context.Context, machine string) []string {
	var out []string
	for _, h := range s.HeldProjects(ctx) {
		if h.Coordinator == machine {
			out = append(out, h.Project)
		}
	}
	rows, err := s.pool.Query(ctx, `SELECT project_id FROM project_homes WHERE machine_id = $1 AND project IS NULL`, machine)
	if err != nil {
		return out
	}
	arriving, _ := pgx.CollectRows(rows, pgx.RowTo[string])
	return append(out, arriving...)
}

// MoveBegun lays moving over a project's row, from the moment a computer takes it (move.begin, or move.out.begin
// from the computer that holds it) until MoveEnded, and tells the apps. coordinator_machine already names the
// computer it goes to. row is the row as it is now; nil is the one its computer last sent.
func (s *Service) MoveBegun(ctx context.Context, project string, row *pb.Project) {
	s.mu.Lock()
	s.shown[project] = true
	if row == nil && s.rows[project] != nil {
		row = proto.Clone(s.rows[project]).(*pb.Project)
	}
	s.mu.Unlock()
	if row == nil {
		row = s.storedRow(ctx, project)
	}
	if row != nil {
		s.tellRow(ctx, s.Lay(row))
	}
}

// MoveEnded takes moving off a project's row. A project that landed is told by the computer it went to, which
// sends its row once it hears move.done; for a move called off the apps get the row as it was, row or, when nil,
// the one its computer last sent.
func (s *Service) MoveEnded(ctx context.Context, project string, landed bool, row *pb.Project) {
	s.mu.Lock()
	was := s.shown[project]
	delete(s.shown, project)
	if row == nil && s.rows[project] != nil {
		row = proto.Clone(s.rows[project]).(*pb.Project)
	}
	s.mu.Unlock()
	if !was || landed {
		return
	}
	if row == nil {
		row = s.storedRow(ctx, project)
	}
	if row != nil {
		s.tellRow(ctx, row)
	}
}

// Lay is a project's row as the apps see it: moving while it is on its way to a computer, else as given.
func (s *Service) Lay(pr *pb.Project) *pb.Project {
	s.mu.Lock()
	moving := s.shown[pr.GetId()]
	s.mu.Unlock()
	if !moving {
		return pr
	}
	out := proto.Clone(pr).(*pb.Project)
	out.CoordinatorState = "moving"
	return out
}

// layEvent is a computer's event as the apps see it: a row of a project on its way says moving.
func (s *Service) layEvent(ev *pb.StreamEvent) *pb.StreamEvent {
	pr := ev.GetProjectChanged().GetProject()
	if pr == nil {
		return ev
	}
	laid := s.Lay(pr)
	if laid == pr {
		return ev
	}
	out := proto.Clone(ev).(*pb.StreamEvent)
	out.GetProjectChanged().Project = laid
	return out
}

// tellRow puts a project's row on the projects stream, among what its computer says.
func (s *Service) tellRow(ctx context.Context, row *pb.Project) {
	ev := &pb.StreamEvent{Id: "p:" + row.Id, Kind: "project.changed", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: row}}}
	s.share(ctx, "", s.projects, ev, 0, false)
}

// storedRow is the row the broker stored of a project on a computer, or nil.
func (s *Service) storedRow(ctx context.Context, project string) *pb.Project {
	var body []byte
	if s.pool.QueryRow(ctx, `SELECT project FROM project_homes WHERE project_id = $1 AND project IS NOT NULL`, project).Scan(&body) != nil {
		return nil
	}
	pr := &pb.Project{}
	if proto.Unmarshal(body, pr) != nil {
		return nil
	}
	return pr
}
