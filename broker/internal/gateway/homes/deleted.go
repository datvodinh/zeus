package homes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// Deleted says whether a project was deleted: its tombstone is kept for good, and nothing of it is taken again.
func (s *Service) Deleted(ctx context.Context, project string) bool {
	if project == "" {
		return false
	}
	s.mu.Lock()
	gone, known := s.gone[project]
	s.mu.Unlock()
	if known {
		return gone
	}
	err := s.pool.QueryRow(ctx, `SELECT true FROM deleted_projects WHERE id = $1`, project).Scan(&gone)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	s.mu.Lock()
	s.gone[project] = gone
	s.mu.Unlock()
	return gone
}

// Tombstone writes a project's tombstone and what each computer still has to remove of it: every computer in
// machines its folders and copies, and holder (when the project is on a computer) its records.
func (s *Service) Tombstone(ctx context.Context, project, name, holder string, machines []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := tx.Exec(ctx, `INSERT INTO deleted_projects (id, name) VALUES ($1, $2)`, project, name); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO project_drops (project_id, machine_id, what) SELECT $1, m, 'files' FROM unnest($2::text[]) m
		ON CONFLICT DO NOTHING`, project, machines); err != nil {
		return err
	}
	if holder != "" {
		if _, err := tx.Exec(ctx, `INSERT INTO project_drops (project_id, machine_id, what) VALUES ($1, $2, 'records')`, project, holder); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	s.gone[project] = true
	s.mu.Unlock()
	return nil
}

// Untombstone takes a tombstone back: the place that holds the project refused to delete it, so nothing went.
func (s *Service) Untombstone(ctx context.Context, project string) {
	_, _ = s.pool.Exec(ctx, `DELETE FROM project_drops WHERE project_id = $1`, project)
	_, _ = s.pool.Exec(ctx, `DELETE FROM deleted_projects WHERE id = $1`, project)
	s.mu.Lock()
	delete(s.gone, project)
	s.mu.Unlock()
}

// Dropped says a computer removed what it was told to of a deleted project.
func (s *Service) Dropped(ctx context.Context, project, machine, what string) {
	_, _ = s.pool.Exec(ctx, `DELETE FROM project_drops WHERE project_id = $1 AND machine_id = $2 AND what = $3`, project, machine, what)
}

// Forget lets go of everything the broker keeps of a deleted project: where it was, the asides written down for
// it, its row and its Inbox items in memory. The project.removed already on the projects stream stays.
func (s *Service) Forget(ctx context.Context, project string) {
	_, _ = s.pool.Exec(ctx, `DELETE FROM project_homes WHERE project_id = $1`, project)
	_, _ = s.pool.Exec(ctx, `DELETE FROM project_asides WHERE project_id = $1`, project)
	s.mu.Lock()
	delete(s.rows, project)
	delete(s.restoring, project)
	delete(s.owners, "project:"+project)
	s.mu.Unlock()
	s.sharing.Lock()
	for _, kept := range s.shared.kept {
		for id, ev := range kept {
			if aboutProject(ev) == project && ev.GetProjectRemoved() == nil {
				delete(kept, id)
			}
		}
	}
	s.sharing.Unlock()
}

// Removed tells the apps a project is gone when the computer that held it cannot say so itself.
func (s *Service) Removed(ctx context.Context, holder, project string) {
	ev := &pb.StreamEvent{Id: "p:" + project, Kind: "project.removed", Body: &pb.StreamEvent_ProjectRemoved{ProjectRemoved: &pb.ProjectRemoved{Id: project}}}
	s.share(ctx, holder, s.projects, ev, 0, false)
}

// aboutProject is the project an event on a shared stream is about: its row, an approval or a question.
func aboutProject(ev *pb.StreamEvent) string {
	switch {
	case ev.GetProjectChanged() != nil:
		return ev.GetProjectChanged().GetProject().GetId()
	case ev.GetProjectRemoved() != nil:
		return ev.GetProjectRemoved().GetId()
	case ev.GetApprovalRequested() != nil:
		return ev.GetApprovalRequested().GetApproval().GetProject()
	case ev.GetApprovalResolved() != nil:
		return ev.GetApprovalResolved().GetApproval().GetProject()
	case ev.GetQuestion() != nil:
		return ev.GetQuestion().GetProject()
	}
	return ""
}

// drops has a computer that says hello delete the records it still holds of projects deleted while it was away,
// before its first mirror, so nothing of them is routed to it or read from it. A computer whose daemon does not
// know how keeps them until it is updated; nothing of them is listed meanwhile.
func (s *Service) drops(ctx context.Context, h *home) {
	rows, err := s.pool.Query(ctx, `SELECT project_id FROM project_drops WHERE machine_id = $1 AND what = 'records'`, h.d.ID)
	if err != nil {
		return
	}
	projects, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return
	}
	for _, p := range projects {
		if _, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindProjectDelete, Body: []byte(p)}); err != nil {
			s.logger.Warn("a deleted project's records are still on a computer", "project", p, "machine", h.d.ID, "err", err)
			continue
		}
		s.Dropped(ctx, p, h.d.ID, "records")
		s.logger.Info("a computer deleted a project deleted while it was away", "project", p, "machine", h.d.ID)
	}
}

// TellForgets has a computer that connected remove the folders and copies of each project deleted while it was
// away.
func (s *Service) TellForgets(ctx context.Context, d *computers.Machine) {
	if s.pool == nil {
		return
	}
	rows, err := s.pool.Query(ctx, `SELECT project_id FROM project_drops WHERE machine_id = $1 AND what = 'files'`, d.ID)
	if err != nil {
		return
	}
	projects, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return
	}
	for _, p := range projects {
		if d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ProjectForget{ProjectForget: &pb.ProjectForget{Project: p}}}) == nil {
			s.Dropped(ctx, p, d.ID, "files")
		}
	}
}

// Row is a project on a computer as the broker last heard of it, nil when it knows of none.
func (s *Service) Row(ctx context.Context, project string) *pb.Project {
	s.mu.Lock()
	pr := s.rows[project]
	s.mu.Unlock()
	if pr != nil {
		return proto.Clone(pr).(*pb.Project)
	}
	var body []byte
	if err := s.pool.QueryRow(ctx, `SELECT project FROM project_homes WHERE project_id = $1 AND project IS NOT NULL`, project).Scan(&body); err != nil {
		return nil
	}
	out := &pb.Project{}
	if proto.Unmarshal(body, out) != nil {
		return nil
	}
	return out
}

// Restoring is the computer a project is being restored on from its backup, "" when it is not.
func (s *Service) Restoring(project string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restoring[project]
}

// deletedEvent says an event on a shared stream is about a deleted project and is not the word that it went.
func (s *Service) deletedEvent(ctx context.Context, ev *pb.StreamEvent) bool {
	p := aboutProject(ev)
	return p != "" && ev.GetProjectRemoved() == nil && s.Deleted(ctx, p)
}
