package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/carry"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// moves carries the projects the broker's own records still hold to the computer chosen for their coordinator,
// one at a time.
type moves struct {
	s *Server
	// going is taken while a pass runs; later holds back a project or a computer that was just tried.
	going chan struct{}
	later map[string]time.Time
	// why is the last reason logged for each project the broker still holds.
	why map[string]string
}

func newMoves(s *Server) *moves {
	return &moves{s: s, going: make(chan struct{}, 1), later: map[string]time.Time{}, why: map[string]string{}}
}

// retryAfter is how long a project that could not be carried, or a computer that was asked to open its records,
// is left alone.
const retryAfter = 20 * time.Second

// Pass carries each project that can go now: its coordinator's computer is connected with its project side running,
// and no work of the project is in flight. A pass that finds another still running does nothing.
func (m *moves) Pass(ctx context.Context) {
	select {
	case m.going <- struct{}{}:
	default:
		return
	}
	defer func() { <-m.going }()
	s := m.s
	all, err := heldProjects(ctx, s.pool)
	if err != nil {
		return
	}
	for _, p := range all {
		if p.Status != "approved" {
			// No computer yet, or its computer was removed: it takes the one its coordinator would take, and goes
			// there at a later pass. The broker keeps no project for want of one.
			if s.Coordinator.TakeHost(ctx, p.ID) {
				continue
			}
			m.held(p, "no computer can run its coordinator")
			continue
		}
		if !s.online.Is(p.Machine) {
			m.held(p, "its computer is offline")
			continue
		}
		if time.Now().Before(m.later[p.ID]) {
			continue
		}
		if !s.homes.Running(p.Machine) {
			// A computer that never held a project opens its records when it is asked how it is.
			if time.Now().After(m.later[p.Machine]) {
				m.later[p.Machine] = time.Now().Add(retryAfter)
				m.open(ctx, p.Machine)
			}
			m.held(p, "its computer's records are not open")
			continue
		}
		if busy, err := carry.Busy(ctx, s.pool, p.ID); err != nil || busy {
			m.held(p, "it has work in flight")
			continue
		}
		start := time.Now()
		err := m.carry(ctx, p.ID, p.Machine)
		m.done(p.ID, p.Machine, start, err)
	}
	m.elsewhere(ctx)
}

// done writes down how carrying a project went, and leaves one that failed alone for a while.
func (m *moves) done(project, machine string, start time.Time, err error) {
	switch {
	case err == nil:
		m.s.logger.Info("project carried to its computer", "project", project, "machine", machine, "took", time.Since(start).String())
	case errors.Is(err, carry.ErrBusy):
	default:
		m.later[project] = time.Now().Add(retryAfter)
		m.why[project] = err.Error()
		m.s.logger.Warn("project not carried to its computer", "project", project, "machine", machine, "err", err)
	}
}

// held logs once why a project the broker holds stays here, each time the reason changes.
func (m *moves) held(p Held, why string) {
	if m.why[p.ID] == why {
		return
	}
	m.why[p.ID] = why
	m.s.logger.Info("project held by the broker", "project", p.ID, "name", p.Name, "machine", p.Machine, "why", why)
}

// open asks a computer how it is, which has it open its records.
func (m *moves) open(ctx context.Context, machine string) {
	user := m.s.owner(ctx)
	if user == "" {
		return
	}
	go func() {
		_, _ = m.s.relay.To(context.WithoutCancel(ctx), user, machine, "", &pb.RelayCall{Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
	}()
}

// carry moves one project's rows and blobs to the computer and, once that computer keeps them, removes them here.
// The rows are held still from the first read to the removal, and requests about the project are refused meanwhile.
func (m *moves) carry(ctx context.Context, project, machine string) (err error) {
	s := m.s
	schema, ok := s.homes.Schemas()[machine]
	var ours int64
	if err := s.pool.QueryRow(ctx, `SELECT max(version_id) FROM goose_db_version`).Scan(&ours); err != nil {
		return err
	}
	if !ok || schema != ours {
		return fmt.Errorf("the computer's records are on schema %d and the broker's on %d", schema, ours)
	}
	// Not while the broker's own project side is in the middle of something: it would find the rows gone.
	release, ok := s.homes.Hold()
	if !ok {
		return carry.ErrBusy
	}
	defer release()
	s.homes.SetMoving(project, true)
	defer s.homes.SetMoving(project, false)
	ask := func(kind, stream string, body []byte, wait time.Duration) error {
		_, err := s.homes.AskFor(ctx, machine, &pb.HostFrame{Kind: kind, Stream: stream, Body: body}, wait)
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := carry.Lock(ctx, tx, project); err != nil {
		return err
	}
	begin, _ := json.Marshal(tunnel.MoveBegin{Project: project, Schema: ours})
	if err := ask(tunnel.KindMoveBegin, "", begin, 0); err != nil {
		return err
	}
	s.homes.MoveBegun(ctx, project, m.row(ctx, project))
	defer func() {
		if err != nil {
			// The computer drops what it took, also when it kept it and the answer was lost.
			actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
			defer cancel()
			_, _ = s.homes.Ask(actx, machine, &pb.HostFrame{Kind: tunnel.KindMoveAbort, Body: []byte(project)})
			s.homes.MoveEnded(actx, project, false, m.row(actx, project))
		}
	}()
	if err := carry.Export(ctx, tx, project, func(table string, rows []byte) error {
		return ask(tunnel.KindMoveRows, table, rows, 0)
	}); err != nil {
		return err
	}
	names, err := carry.Blobs(ctx, tx, project, s.blobs)
	if err != nil {
		return err
	}
	for _, name := range names {
		w := &tunnel.Pieces{Send: func(b []byte) error { return ask(tunnel.KindMoveBlob, name, b, 0) }}
		if err := s.blobs.Get(project, name, w); err != nil {
			return fmt.Errorf("blob %s: %w", name, err)
		}
		if err := w.Flush(); err != nil {
			return err
		}
		if err := ask(tunnel.KindMoveBlobEnd, name, nil, time.Minute); err != nil {
			return err
		}
	}
	if err := ask(tunnel.KindMoveCommit, "", []byte(project), 2*time.Minute); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO project_homes (project_id, machine_id) VALUES ($1, $2)
		ON CONFLICT (project_id) DO UPDATE SET machine_id = EXCLUDED.machine_id`, project, machine); err != nil {
		return err
	}
	if err := carry.Delete(ctx, tx, project); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.homes.MoveEnded(ctx, project, true, nil)
	s.homes.Moved(project, machine)
	for _, name := range names {
		_ = s.blobs.Delete(name)
	}
	// The computer sends the project's row: the apps see it there, and the broker keeps it for when it is away.
	// It also says the project's Inbox items again, and the broker removes the ones it stored.
	if err := s.homes.Arrived(ctx, machine, project); err != nil {
		s.logger.Warn("a carried project's Inbox not handed over yet", "project", project, "err", err)
	}
	// A thread that was about to be placed here when its rows left is placed there.
	_, _ = s.homes.Side(ctx, machine, tunnel.SideCall{Op: tunnel.SideReplacePaused})
	return nil
}

// row is the row of a project the broker's own records hold, as the apps see it, or nil.
func (m *moves) row(ctx context.Context, project string) *pb.Project {
	p, err := m.s.q.GetProject(ctx, project)
	if err != nil {
		return nil
	}
	return m.s.Projects.Row(ctx, p)
}

// Held is a project the broker's own records still hold: its computer, and that computer's status ("" when the
// project names none or the computer is not one of yours).
type Held struct {
	ID, Name, Machine, Status string
}

// heldProjects are the projects the broker's own records hold, the oldest first.
func heldProjects(ctx context.Context, pool *pgxpool.Pool) ([]Held, error) {
	rows, err := pool.Query(ctx, `SELECT p.id, p.name, p.coordinator_machine, coalesce(m.status, '')
		FROM projects p LEFT JOIN machines m ON m.id = p.coordinator_machine AND p.coordinator_machine <> ''
		ORDER BY p.created_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Held])
}
