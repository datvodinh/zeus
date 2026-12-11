// Package deletes deletes a project for good (project.delete): the broker writes its tombstone, the place that
// holds it deletes its records, every computer removes what it keeps of it, and the broker lets go of its backup
// and of where it was. The repository is never touched.
package deletes

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// Hooks are what a delete needs of the rest of the broker.
type Hooks struct {
	// Local has the broker's own project side delete a project it holds.
	Local func(ctx context.Context, who auth.Identity, req *pb.Request) error
	// Backup deletes the project's sealed backup.
	Backup func(ctx context.Context, project string) error
	Audit  func(ctx context.Context, actor, action string, detail any)
}

// Service deletes projects.
type Service struct {
	pool   *pgxpool.Pool
	homes  *homes.Service
	online *computers.Online
	hooks  Hooks
	logger *slog.Logger
	// wait is how long the project's computer has to delete it before the broker goes on without it.
	wait time.Duration
}

func New(pool *pgxpool.Pool, h *homes.Service, online *computers.Online, hooks Hooks, logger *slog.Logger) *Service {
	return &Service{pool: pool, homes: h, online: online, hooks: hooks, logger: logger, wait: 5 * time.Minute}
}

// target is the project a delete is about, as the broker knows it before anything is written.
type target struct {
	id, name string
	// holder is the computer whose records hold it, "" for the broker's own.
	holder string
}

// Delete deletes an archived project. The caller checked the step-up. Every refusal comes before anything is
// written: not_found, conflict not_archived, restoring or update_computer.
func (s *Service) Delete(ctx context.Context, who auth.Identity, id string) error {
	t, err := s.check(ctx, id)
	if err != nil {
		return err
	}
	machines, err := s.machines(ctx)
	if err != nil {
		return err
	}
	if err := s.homes.Tombstone(ctx, t.id, t.name, t.holder, machines); err != nil {
		return err
	}
	if t.holder == "" {
		req := &pb.Request{Method: "project.delete", Params: &pb.Request_ProjectDelete{ProjectDelete: &pb.ProjectDelete{Id: t.id}}}
		if err := s.hooks.Local(ctx, who, req); err != nil {
			// The broker's own records refused, so nothing went.
			s.homes.Untombstone(ctx, t.id)
			return err
		}
	} else {
		s.dropRecords(ctx, t)
	}
	s.homes.Forget(ctx, t.id)
	if err := s.hooks.Backup(ctx, t.id); err != nil {
		s.logger.Warn("a deleted project's backup is not removed", "project", t.id, "err", err)
	}
	for _, m := range machines {
		if d := s.online.Get(m); d != nil {
			s.homes.TellForgets(ctx, d)
		}
	}
	s.hooks.Audit(ctx, who.UserID, "project.deleted", map[string]string{"id": t.id, "name": t.name, "machine": t.holder})
	return nil
}

// dropRecords has the computer that holds the project delete it, or, when it is away or does not answer in time,
// tells the apps the project is gone itself: that computer deletes it when it is next here.
func (s *Service) dropRecords(ctx context.Context, t target) {
	if s.homes.Running(t.holder) {
		_, err := s.homes.AskFor(ctx, t.holder, &pb.HostFrame{Kind: tunnel.KindProjectDelete, Body: []byte(t.id)}, s.wait)
		if err == nil {
			s.homes.Dropped(ctx, t.id, t.holder, "records")
			return
		}
		s.logger.Warn("a deleted project's computer did not delete it now", "project", t.id, "machine", t.holder, "err", err)
	}
	s.homes.Removed(ctx, t.holder, t.id)
}

// check finds the project and refuses a delete before anything is written.
func (s *Service) check(ctx context.Context, id string) (target, error) {
	t := target{id: id}
	if id == "" || s.homes.Deleted(ctx, id) {
		return t, wire.Errf("not_found", "no such project")
	}
	if s.homes.Restoring(id) != "" {
		return t, &wire.Error{Code: "conflict", Message: "the project is being restored from its backup", Reason: "restoring"}
	}
	var archived bool
	t.holder = s.homes.Owner(ctx, "project", id)
	if t.holder == "" {
		err := s.pool.QueryRow(ctx, `SELECT name, archived FROM projects WHERE id = $1`, id).Scan(&t.name, &archived)
		if errors.Is(err, pgx.ErrNoRows) {
			return t, wire.Errf("not_found", "no such project")
		} else if err != nil {
			return t, err
		}
	} else {
		row := s.homes.Row(ctx, id)
		if row == nil {
			return t, wire.Errf("not_found", "no such project")
		}
		t.name, archived = row.Name, row.Archived
	}
	if !archived {
		return t, &wire.Error{Code: "conflict", Message: "archive the project before you delete it", Reason: "not_archived"}
	}
	if t.holder != "" && s.homes.Running(t.holder) && s.homes.Schemas()[t.holder] < tunnel.DeleteSchema {
		name := t.holder
		_ = s.pool.QueryRow(ctx, `SELECT name FROM machines WHERE id = $1`, t.holder).Scan(&name)
		return t, &wire.Error{Code: "conflict", Message: "Update " + name + " to delete this project", Reason: "update_computer"}
	}
	return t, nil
}

// machines are your approved computers: each removes what it keeps of the project.
func (s *Service) machines(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM machines WHERE status = 'approved' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
