package homes

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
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
	defer s.mu.Unlock()
	clear(s.owners)
	s.owners["project:"+project] = machine
}

// Held is a project on a computer, with the computer chosen for its coordinator as that computer last said.
type Held struct {
	Project, Machine, Coordinator string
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
		h.Coordinator = pr.CoordinatorMachine
		out = append(out, h)
	}
	return out
}
