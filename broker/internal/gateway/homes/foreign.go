package homes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/shared/gen/protocolv1"
)

// strangerMachine says whether a computer's event is about a computer that is not one of this broker's. A computer
// paired before with another broker keeps that broker's computers in its records and may still speak of them; apps
// would list them, and a project made on one is refused.
func (s *Service) strangerMachine(ctx context.Context, ev *pb.StreamEvent) bool {
	id := ev.GetComputer().GetMachine().GetId()
	if id == "" {
		return false
	}
	var one int
	err := s.pool.QueryRow(ctx, `SELECT 1 FROM machines WHERE id = $1`, id).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		s.logger.Warn("a computer spoke of a computer that is not one of yours", "about", id)
		return true
	}
	return false
}

// elsewhere says whether another computer holds a project, so that what this one says of it is old: it was away while a
// standby or a restore took the project, and has yet to set its own rows aside.
func (s *Service) elsewhere(ctx context.Context, machine, project string) bool {
	holder := s.Owner(ctx, "project", project)
	return holder != "" && holder != machine
}

// heard takes a project's row a computer sent. A project that is in no place is the sender's: its records are there
// (a project made while the computer was paired with another broker), and without a home nothing reaches them.
func (s *Service) heard(ctx context.Context, machine string, pr *pb.Project) {
	if id := pr.GetId(); id != "" && machine != "" && !s.Deleted(ctx, id) {
		tag, err := s.pool.Exec(ctx, `INSERT INTO project_homes (project_id, machine_id) VALUES ($1, $2)
			ON CONFLICT (project_id) DO NOTHING`, id, machine)
		if err != nil {
			s.logger.Error("give a project with no home its computer", "project", id, "err", err)
		} else if tag.RowsAffected() == 1 {
			s.logger.Info("a project with no home is on the computer that sent its row", "project", id, "machine", machine)
			s.remember("project", id, machine)
		}
	}
	if !s.elsewhere(ctx, machine, pr.GetId()) {
		s.SaveProject(ctx, pr)
	}
}
