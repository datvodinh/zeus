package projects

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/carry"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Records is where a project's rows and blobs are kept, for Delete.
type Records struct {
	Pool  *pgxpool.Pool
	Blobs *blob.Store
}

// sharedOfProject picks the events about project $1 on the streams every project writes to: its row, its approvals
// and its questions on the Inbox.
const sharedOfProject = `stream IN ('` + eventlog.InboxStream + `', '` + Stream + `') AND $1 IN (
	body->'projectChanged'->'project'->>'id', body->'approvalRequested'->'approval'->>'project',
	body->'approvalResolved'->'approval'->>'project', body->'question'->>'project')`

// Deletable refuses a project these records do not hold, or one that is not archived.
func (s *Service) Deletable(ctx context.Context, id string) error {
	p, err := s.q.GetProject(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such project")
	}
	if !p.Archived {
		return &wire.Error{Code: "conflict", Message: "archive the project before you delete it", Reason: "not_archived"}
	}
	return nil
}

// Delete removes an archived project from these records: every running run is told to end first, then its rows,
// its events on the shared streams and its blobs go, and project.removed goes out on the projects stream. Its
// repository is never touched. Nothing is deleted when it is refused.
func (s *Service) Delete(ctx context.Context, who who.Identity, id string, r Records) error {
	if err := s.Deletable(ctx, id); err != nil {
		return err
	}
	return s.Remove(ctx, who, id, r)
}

// Remove is Delete without asking whether the project is archived: the broker already deleted it while these
// records were away, and they only catch up. A project these records do not hold is not_found.
func (s *Service) Remove(ctx context.Context, who who.Identity, id string, r Records) error {
	if err := s.stopRuns(ctx, r.Pool, id); err != nil {
		return err
	}
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	var name string
	if err := tx.QueryRow(ctx, `SELECT name FROM projects WHERE id = $1 FOR UPDATE`, id).Scan(&name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return wire.Errf("not_found", "no such project")
		}
		return err
	}
	var blobs []string
	if r.Blobs != nil {
		if blobs, err = carry.Blobs(ctx, tx, id, r.Blobs); err != nil {
			return fmt.Errorf("list the project's blobs: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM events WHERE `+sharedOfProject, id); err != nil {
		return fmt.Errorf("delete the project's shared events: %w", err)
	}
	if err := carry.Delete(ctx, tx, id); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	for _, b := range blobs {
		_ = r.Blobs.Delete(b)
	}
	s.host.Emit(ctx, Stream, &pb.StreamEvent{
		Id: "p:" + id, Kind: "project.removed",
		Body: &pb.StreamEvent_ProjectRemoved{ProjectRemoved: &pb.ProjectRemoved{Id: id}},
	})
	if who.UserID != "" {
		s.host.Audit(ctx, who.UserID, "project.deleted", map[string]string{"id": id, "name": name})
	}
	return nil
}

// stopRuns tells the computer of every run of the project that is not over to end it, before its rows go.
func (s *Service) stopRuns(ctx context.Context, pool *pgxpool.Pool, project string) error {
	rows, err := pool.Query(ctx, `SELECT r.id, coalesce(r.machine_id, '') FROM runs r JOIN threads t ON t.id = r.thread_id
		WHERE t.project_id = $1 AND r.state IN ('queued', 'starting', 'running', 'handing_off')`, project)
	if err != nil {
		return err
	}
	type run struct{ ID, Machine string }
	runs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[run])
	if err != nil {
		return err
	}
	for _, r := range runs {
		s.host.StopRun(ctx, r.Machine, r.ID)
	}
	return nil
}
