package homes

import (
	"context"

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

// Moved writes down that a project's records are on a computer now, inside the transaction that removes them from
// the broker's.
func (s *Service) Moved(project, machine string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// What was remembered as the broker's own may be that project's: it is looked up again.
	for key, owner := range s.owners {
		if owner == "" {
			delete(s.owners, key)
		}
	}
	s.owners["project:"+project] = machine
}
