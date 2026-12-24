package host

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/project/blob"
	"example.com/app/project/carry"
	"example.com/app/project/late"
	"example.com/app/project/side"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// takeover takes one step of a standby running a project in place of the computer that holds it.
func (s *Service) takeover(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	if f.Kind == tunnel.KindCopyAside {
		return nil, s.aside(ctx, string(f.Body))
	}
	var t tunnel.CopyTake
	if err := json.Unmarshal(f.Body, &t); err != nil || t.Project == "" || t.Machine == "" {
		return nil, wire.Errf("bad_request", "the project to take does not parse")
	}
	if f.Kind == tunnel.KindCopyReturn {
		return nil, s.giveBack(ctx, t)
	}
	return nil, s.take(ctx, t)
}

// take opens this computer's copy of a project into its records: from here on the project runs here, for the
// computer it was copied from. Work that was going when the copy was made starts again or moves, as it does when a
// computer is lost.
func (s *Service) take(ctx context.Context, t tunnel.CopyTake) error {
	c := &s.copies
	c.mu.Lock()
	defer c.mu.Unlock()
	s.mu.Lock()
	pool, blobs, schema, url := s.pool, s.blobs, s.schema, s.url
	s.mu.Unlock()
	sd, err := s.running()
	if err != nil || pool == nil {
		return errNotRunning
	}
	store, err := s.copyStore()
	if err != nil {
		return err
	}
	marks := s.marks()
	begin, has := marks[t.Project]
	if !has {
		return wire.Errf("not_found", "no copy of that project is here")
	}
	if begin.Schema > schema {
		// The broker takes it over once this computer's daemon has updated itself.
		return wire.Errf("failed_precondition", "the records here are on schema %d and the copy is on %d, which is newer", schema, begin.Schema)
	}
	taking := late.NewTaking()
	if err := readRows(store, t.Project, t.Project, taking.Add); err != nil {
		return fmt.Errorf("read the copy: %w", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := carry.Delete(ctx, tx, t.Project); err != nil {
		return err
	}
	if err := openCopy(ctx, url, tx, store, blobs, t.Project, begin.Schema, schema); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE projects SET coordinator_machine = $2, standby_for = $3, coordinator_standby = '' WHERE id = $1`, t.Project, t.Machine, t.For); err != nil {
		return err
	}
	if err := askAgain(ctx, tx, t.Project); err != nil {
		return err
	}
	// The computer it is taken for may have written events after this copy was made, under the numbers that come
	// next. What is written here from now on is numbered well past them, so an app that saw those reads on from
	// here without taking a new event for one it has.
	if _, err := tx.Exec(ctx, `UPDATE stream_heads t SET seq = t.seq + $2 WHERE `+carry.ItsStreams, t.Project, seqGap); err != nil {
		return err
	}
	if err := recordTake(ctx, tx, t, taking.Took(time.Now().Truncate(time.Millisecond))); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	delete(marks, t.Project)
	_ = s.saveMarks(marks)
	_ = store.Delete(t.Project)
	bg := context.WithoutCancel(ctx)
	lost, why := t.For, "its computer stayed away and the standby took the project"
	switch {
	case t.Lost != "" && t.MadeMs == 0:
		lost, why = t.Lost, "its computer was removed and the standby took the project"
	case t.Lost != "":
		lost, why = t.Lost, "its computer is gone and the project was restored from its backup"
	}
	if lost != "" && !s.online.Is(lost) {
		sd.MachineLost(bg, lost, why)
	}
	sd.Coordinator.HostMoved(bg, t.Project)
	if t.Lost != "" && t.MadeMs != 0 {
		s.restoredLine(bg, sd, t.Project, time.UnixMilli(t.MadeMs))
	}
	s.log.Info("a kept copy of a project runs here now", "project", t.Project, "for", t.For, "lost", t.Lost)
	return nil
}

// askAgain has a coordinator's turn that was running there be asked again here, unless the coordinator has a journal:
// then it goes on where that ends. Records on a schema before those have none.
func askAgain(ctx context.Context, tx pgx.Tx, project string) error {
	var has bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('coordinator_agents') IS NOT NULL`).Scan(&has); err != nil {
		return err
	}
	unless := ""
	if has {
		unless = ` AND id NOT IN (SELECT wake FROM coordinator_agents)`
	}
	_, err := tx.Exec(ctx, `UPDATE wakes SET state = 'queued' WHERE project_id = $1 AND state = 'running'`+unless, project)
	return err
}

// recordTake writes down where the copy ended, for the late records of the computer it was taken from. Records on
// a schema before project_takes (a daemon built with its migrations stopped short) keep nothing.
func recordTake(ctx context.Context, tx pgx.Tx, t tunnel.CopyTake, took late.Took) error {
	from := t.For
	if t.Lost != "" {
		from = t.Lost
	}
	var has bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('project_takes') IS NOT NULL`).Scan(&has); err != nil || !has || from == "" {
		return err
	}
	return late.Record(ctx, tx, t.Project, from, took)
}

// seqGap is how far a taken project's streams jump ahead of the copy's numbers.
const seqGap = 1 << 20

// restore writes a kept copy back: the records of the copy are written to it, and it puts each where a move would.
type restore struct {
	ctx     context.Context //nolint:containedctx // an io.Writer has no context of its own
	tx      pgx.Tx
	blobs   *blob.Store
	project string
	buf     []byte
	// name, in and put are the blob that is being written, as in a move.
	name string
	in   *io.PipeWriter
	put  chan error
}

func (r *restore) Write(b []byte) (int, error) {
	r.buf = append(r.buf, b...)
	for len(r.buf) >= 4 {
		n := int(binary.BigEndian.Uint32(r.buf))
		if len(r.buf)-4 < n {
			break
		}
		f := &pb.HostFrame{}
		if err := proto.Unmarshal(r.buf[4:4+n], f); err != nil {
			return 0, err
		}
		r.buf = r.buf[4+n:]
		if err := r.piece(f); err != nil {
			return 0, err
		}
	}
	return len(b), nil
}

func (r *restore) piece(f *pb.HostFrame) error {
	switch f.Kind {
	case tunnel.KindCopyHead:
		return nil
	case tunnel.KindMoveRows:
		return carry.Import(r.ctx, r.tx, f.Stream, f.Body)
	case tunnel.KindMoveBlob:
		if r.in == nil {
			pr, pw := io.Pipe()
			put := make(chan error, 1)
			go func() {
				_, err := r.blobs.Put(r.project, f.Stream, pr, 0)
				_ = pr.CloseWithError(err)
				put <- err
			}()
			r.name, r.in, r.put = f.Stream, pw, put
		}
		if r.name != f.Stream {
			return fmt.Errorf("a piece of %s inside %s", f.Stream, r.name)
		}
		_, err := r.in.Write(f.Body)
		return err
	case tunnel.KindMoveBlobEnd:
		if r.in == nil {
			// An empty blob has no pieces.
			_, err := r.blobs.Put(r.project, f.Stream, strings.NewReader(""), 0)
			return err
		}
		_ = r.in.Close()
		err := <-r.put
		r.name, r.in, r.put = "", nil, nil
		return err
	}
	return fmt.Errorf("a record of kind %q in a copy", f.Kind)
}

// drop gives up a blob that was cut short.
func (r *restore) drop() {
	if r.in != nil {
		_ = r.in.CloseWithError(io.ErrUnexpectedEOF)
		if err := <-r.put; err != nil {
			r.name = ""
		}
		r.in = nil
	}
}

// aside puts this computer's rows of a project aside: its standby runs the project now, so nothing here may act on
// them. They are kept sealed beside the copies, as <project>.aside, and the rows go.
func (s *Service) aside(ctx context.Context, project string) error {
	c := &s.copies
	c.mu.Lock()
	defer c.mu.Unlock()
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	if pool == nil {
		return errNotRunning
	}
	store, err := s.copyStore()
	if err != nil {
		return err
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	var here bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1)`, project).Scan(&here); err != nil || !here {
		return err
	}
	pr, pw := io.Pipe()
	put := make(chan error, 1)
	go func() {
		_, err := store.Put(project, project+".aside", pr, 0)
		_ = pr.CloseWithError(err)
		put <- err
	}()
	err = carry.Export(ctx, tx, project, func(table string, rows []byte) error {
		body, err := proto.Marshal(&pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: table, Body: rows})
		if err != nil {
			return err
		}
		return record(pw, body)
	})
	_ = pw.CloseWithError(err)
	if perr := <-put; err == nil {
		err = perr
	}
	if err != nil {
		return err
	}
	if err := carry.Delete(ctx, tx, project); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.log.Info("a project its standby took over was set aside", "project", project)
	return nil
}

// giveBack names the computer a project was taken for as its coordinator's again, and this one as its standby. The
// records follow once nothing of the project is in flight, as in any move.
func (s *Service) giveBack(ctx context.Context, t tunnel.CopyTake) error {
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	sd, err := s.running()
	if err != nil || pool == nil {
		return errNotRunning
	}
	tag, err := pool.Exec(ctx, `UPDATE projects SET coordinator_machine = standby_for, coordinator_standby = $2, standby_for = ''
		WHERE id = $1 AND standby_for <> '' AND coordinator_machine = $2`, t.Project, t.Machine)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	sd.Coordinator.HostMoved(context.WithoutCancel(ctx), t.Project)
	sd.Projects.Changed(context.WithoutCancel(ctx), t.Project, true)
	return nil
}

// standbyStays keeps here each project this computer took over for a computer that was removed: it never comes
// back, so the project no longer waits to go back to it (standby_for), as after a restore.
func (s *Service) standbyStays(ctx context.Context, sd *side.Side, removed string) error {
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	if pool == nil || removed == "" {
		return errNotRunning
	}
	rows, err := pool.Query(ctx, `UPDATE projects SET standby_for = '' WHERE standby_for = $1 RETURNING id`, removed)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, id := range ids {
		sd.Projects.Changed(context.WithoutCancel(ctx), id, true)
	}
	return nil
}
