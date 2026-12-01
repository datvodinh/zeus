package backup

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/homes"
	"example.com/app/services/internal/common/sealstream"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
)

// piece is how much of a sealed backup one frame to the restoring computer carries.
const piece = 192 << 10

// Hooks are what a restore needs of the rest of the broker: whether a computer is connected, and having a computer
// that keeps a project's copy run it in place of the one that held it.
type Hooks struct {
	Online func(machine string) bool
	// Open has a connected computer open its records, which one that holds no project yet has not done.
	Open func(ctx context.Context, machine string)
	// Take has the computer open the backup it was given, made at madeMs, and run the project.
	Take func(ctx context.Context, p homes.Held, madeMs int64) error
}

// sealedKey is the data key of a project's backup as it is sealed for the backup key, nil when there is none.
func (s *Service) sealedKey(project string) []byte {
	f, err := os.Open(s.path(project))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	h, err := sealstream.ReadHead(f)
	if err != nil {
		return nil
	}
	return h.Sealed
}

// Restore has one of your computers run a project from its backup, when the computer that held it is away or gone.
// key is the backup's data key sealed for that computer by the app that holds the recovery phrase: the broker
// carries the sealed backup there and can open neither. The computer that held the project puts its rows aside if
// it comes back, as after a standby took over.
func (s *Service) Restore(ctx context.Context, project, machine string, key []byte) (err error) {
	if !projectID.MatchString(project) || machine == "" || len(key) == 0 {
		return wire.Errf("bad_request", "a restore names a project, a computer and the sealed key")
	}
	select {
	case s.going <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.going }()
	var held *homes.Held
	for _, p := range s.homes.HeldProjects(ctx) {
		if p.Project == project {
			held = &p
		}
	}
	switch {
	case held == nil:
		return wire.Errf("not_found", "that project is on none of your computers")
	case held.Machine == machine:
		return wire.Errf("failed_precondition", "the project is on that computer")
	case s.hooks.Online(held.Machine):
		return wire.Errf("failed_precondition", "the project's computer is connected: move the project instead")
	case !s.hooks.Online(machine):
		return wire.Errf("failed_precondition", "that computer is not connected")
	}
	var made time.Time
	if err := s.pool.QueryRow(ctx, `SELECT made_at FROM project_backups WHERE project_id = $1`, project).Scan(&made); err != nil {
		return wire.Errf("not_found", "there is no backup of that project")
	}
	// The apps show the project as restoring on that computer until it runs there or the restore failed.
	s.homes.SetRestoring(ctx, project, machine)
	defer s.homes.SetRestoring(context.WithoutCancel(ctx), project, "")
	if err := s.opened(ctx, machine); err != nil {
		return err
	}
	f, err := os.Open(s.path(project))
	if err != nil {
		return wire.Errf("not_found", "there is no backup of that project")
	}
	defer func() { _ = f.Close() }()
	ask := func(kind string, body []byte) error {
		_, err := s.homes.AskFor(ctx, machine, &pb.HostFrame{Kind: kind, Body: body}, time.Minute)
		return err
	}
	begin, err := json.Marshal(tunnel.BackupIn{Project: project, Machine: machine, Key: key})
	if err != nil {
		return err
	}
	if err := ask(tunnel.KindBackupInBegin, begin); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
			defer cancel()
			_, _ = s.homes.Ask(actx, machine, &pb.HostFrame{Kind: tunnel.KindCopyAbort, Body: []byte(project)})
		}
	}()
	buf := make([]byte, piece)
	for {
		n, rerr := io.ReadFull(f, buf)
		if n > 0 {
			if err := ask(tunnel.KindBackupPiece, buf[:n]); err != nil {
				return err
			}
		}
		if errors.Is(rerr, io.EOF) || errors.Is(rerr, io.ErrUnexpectedEOF) {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if err := ask(tunnel.KindCopyCommit, []byte(project)); err != nil {
		return err
	}
	if err := s.hooks.Take(ctx, homes.Held{Project: project, Machine: held.Machine, Coordinator: held.Coordinator, Standby: machine}, made.UnixMilli()); err != nil {
		return err
	}
	// The project is numbered anew where it runs now: its next backup is made from there.
	delete(s.later, project)
	s.logger.Info("project restored from its backup", "project", project, "on", machine, "was_on", held.Machine)
	return nil
}

// opened waits for a connected computer to have its records open, asking it to open them.
func (s *Service) opened(ctx context.Context, machine string) error {
	if s.homes.Running(machine) {
		return nil
	}
	s.hooks.Open(ctx, machine)
	wait := time.NewTicker(250 * time.Millisecond)
	defer wait.Stop()
	limit := time.After(time.Minute)
	for !s.homes.Running(machine) {
		select {
		case <-wait.C:
		case <-limit:
			return wire.Errf("failed_precondition", "that computer cannot take a project now")
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
