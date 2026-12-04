package host

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/project/carry"
)

// taking is a project on its way in from the broker: its rows wait in tx, its blobs are on disk already.
type taking struct {
	project string
	tx      pgx.Tx
	stop    context.CancelFunc
	limit   *time.Timer
	blobs   []string
	// name, in and put are the blob that is arriving: its pieces go into in, and put ends with how storing it went.
	name string
	in   *io.PipeWriter
	put  chan error
}

// takeFor is how long a project may take to arrive before it is given up.
const takeFor = 30 * time.Minute

// move takes one step of a project the broker carries here.
func (s *Service) move(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	s.moveMu.Lock()
	defer s.moveMu.Unlock()
	if f.Kind == tunnel.KindMoveBegin {
		return nil, s.moveBegin(ctx, f.Body)
	}
	if f.Kind == tunnel.KindMoveAbort {
		return nil, s.moveAbort(ctx, string(f.Body))
	}
	if f.Kind == tunnel.KindMoveDone {
		if sd, err := s.running(); err == nil {
			sd.Projects.Changed(context.WithoutCancel(ctx), string(f.Body), true)
			// Its Inbox is told from here now: the broker forgets what it stored of it.
			sd.Inbox.Again(context.WithoutCancel(ctx), string(f.Body))
		}
		return nil, nil
	}
	m := s.taking
	if m == nil {
		return nil, wire.Errf("failed_precondition", "no project is on its way here")
	}
	switch f.Kind {
	case tunnel.KindMoveRows:
		return nil, carry.Import(ctx, m.tx, f.Stream, f.Body)
	case tunnel.KindMoveBlob:
		if err := s.blobOpen(m, f.Stream); err != nil {
			return nil, err
		}
		_, err := m.in.Write(f.Body)
		return nil, err
	case tunnel.KindMoveBlobEnd:
		if err := s.blobOpen(m, f.Stream); err != nil {
			return nil, err
		}
		_ = m.in.Close()
		err := <-m.put
		m.name, m.in, m.put = "", nil, nil
		return nil, err
	case tunnel.KindMoveCommit:
		if string(f.Body) != m.project || m.in != nil {
			return nil, wire.Errf("failed_precondition", "that project is not all here")
		}
		err := m.tx.Commit(ctx)
		if err == nil {
			m.blobs = nil
		}
		s.moveDrop()
		return nil, err
	}
	return nil, wire.Errf("bad_request", "this computer does not know %q", f.Kind)
}

func (s *Service) moveBegin(ctx context.Context, body []byte) error {
	var b tunnel.MoveBegin
	if err := json.Unmarshal(body, &b); err != nil || b.Project == "" {
		return wire.Errf("bad_request", "the project to take does not parse")
	}
	s.moveDrop()
	s.mu.Lock()
	pool, schema := s.pool, s.schema
	s.mu.Unlock()
	if pool == nil {
		return errNotRunning
	}
	if b.Schema != schema {
		return wire.Errf("failed_precondition", "the records here are on schema %d and the project is on %d", schema, b.Schema)
	}
	// The rows wait in one transaction over many frames, so it lives longer than the frame that starts it.
	run, stop := context.WithCancel(context.WithoutCancel(ctx))
	tx, err := pool.Begin(run)
	if err != nil {
		stop()
		return err
	}
	m := &taking{project: b.Project, tx: tx, stop: stop}
	// What an earlier try kept here goes: the broker still holds the project, and its rows are the true ones.
	if err := carry.Delete(run, tx, b.Project); err != nil {
		_ = tx.Rollback(run)
		stop()
		return err
	}
	m.limit = time.AfterFunc(takeFor, func() {
		s.moveMu.Lock()
		defer s.moveMu.Unlock()
		if s.taking == m {
			s.moveDrop()
		}
	})
	s.taking = m
	return nil
}

// blobOpen starts storing the blob that arrives, when it is not started yet.
func (s *Service) blobOpen(m *taking, name string) error {
	if m.in != nil {
		if m.name != name {
			return wire.Errf("failed_precondition", "another blob is arriving")
		}
		return nil
	}
	s.mu.Lock()
	blobs := s.blobs
	s.mu.Unlock()
	if blobs == nil {
		return errNotRunning
	}
	r, w := io.Pipe()
	m.name, m.in, m.put = name, w, make(chan error, 1)
	m.blobs = append(m.blobs, name)
	go func(put chan error) {
		_, err := blobs.Put(m.project, name, r, 0)
		_ = r.CloseWithError(err)
		put <- err
	}(m.put)
	return nil
}

// moveDrop gives up the project that is on its way in, if one is: its rows were never kept, its blobs go.
func (s *Service) moveDrop() {
	m := s.taking
	if m == nil {
		return
	}
	s.taking = nil
	m.limit.Stop()
	if m.in != nil {
		_ = m.in.CloseWithError(io.ErrClosedPipe)
		why := <-m.put
		s.log.Debug("blob on its way in given up", "blob", m.name, "err", why)
	}
	_ = m.tx.Rollback(context.Background())
	m.stop()
	s.mu.Lock()
	blobs := s.blobs
	s.mu.Unlock()
	for _, name := range m.blobs {
		if blobs != nil {
			_ = blobs.Delete(name)
		}
	}
}

// moveAbort gives a project up, also when its rows were kept already: the broker still holds it.
func (s *Service) moveAbort(ctx context.Context, project string) error {
	if s.taking != nil && s.taking.project == project {
		s.moveDrop()
	}
	s.mu.Lock()
	pool, blobs := s.pool, s.blobs
	s.mu.Unlock()
	if pool == nil {
		return errNotRunning
	}
	var names []string
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		if names, err = carry.Blobs(ctx, tx, project, blobs); err != nil {
			return err
		}
		return carry.Delete(ctx, tx, project)
	})
	if err != nil {
		return err
	}
	for _, name := range names {
		_ = blobs.Delete(name)
	}
	return nil
}
