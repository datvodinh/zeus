package host

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/sealstream"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/project/carry"
)

// giving is a project on its way out to another of your computers: its rows are held still in tx until the broker
// says the other computer keeps them.
type giving struct {
	project string
	tx      pgx.Tx
	stop    context.CancelFunc
	limit   *time.Timer
	blobs   []string
	// pieces are the frames for the computer that takes the project, made as the broker asks for them; failed is
	// why making them stopped, read once pieces is closed.
	pieces chan *pb.HostFrame
	failed error
	// copy says this is a snapshot for the project's standby: nothing is held still and nothing leaves.
	copy bool
}

// moveOut takes one step of giving a project to another computer.
func (s *Service) moveOut(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	s.moveMu.Lock()
	defer s.moveMu.Unlock()
	project := string(f.Body)
	switch f.Kind {
	case tunnel.KindMoveOutBegin:
		_, err := s.outBegin(ctx, project, false, nil)
		return nil, err
	case tunnel.KindCopyOutBegin, tunnel.KindBackupOutBegin:
		if s.giving != nil && !s.giving.copy {
			return nil, wire.Errf("failed_precondition", "a project is on its way out")
		}
		if f.Kind == tunnel.KindCopyOutBegin {
			return s.outBegin(ctx, project, true, nil)
		}
		var b tunnel.BackupBegin
		if err := json.Unmarshal(f.Body, &b); err != nil || b.Project == "" || len(b.Key) != 32 {
			return nil, wire.Errf("bad_request", "the backup to make does not parse")
		}
		return s.outBegin(ctx, b.Project, true, b.Key)
	}
	g := s.giving
	if f.Kind == tunnel.KindMoveOutAbort {
		if g != nil && g.project == project {
			s.outDrop()
		}
		return nil, nil
	}
	if g == nil || g.project != project {
		return nil, wire.Errf("failed_precondition", "that project is not being given")
	}
	switch f.Kind {
	case tunnel.KindMoveOutNext:
		select {
		case p, more := <-g.pieces:
			if !more {
				return nil, g.failed
			}
			return proto.Marshal(p)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	case tunnel.KindMoveOutEnd:
		if g.copy {
			return nil, wire.Errf("failed_precondition", "a copy does not leave")
		}
		select {
		case _, more := <-g.pieces:
			if more {
				return nil, wire.Errf("failed_precondition", "the project was not all given")
			}
		default:
			return nil, wire.Errf("failed_precondition", "the project was not all given")
		}
		if g.failed != nil {
			return nil, g.failed
		}
		if err := carry.Delete(ctx, g.tx, project); err != nil {
			return nil, err
		}
		if err := g.tx.Commit(ctx); err != nil {
			return nil, err
		}
		s.mu.Lock()
		blobs := s.blobs
		s.mu.Unlock()
		for _, name := range g.blobs {
			_ = blobs.Delete(name)
		}
		s.outDrop()
		return nil, nil
	}
	return nil, wire.Errf("bad_request", "this computer does not know %q", f.Kind)
}

// outBegin opens a project to give. For a move its rows are held still; for a copy they are read as they stood at one
// moment, and the answer is that moment's mark.
// With sealFor (a backup), the pieces are one stream sealed for that key: the broker that carries and keeps them
// cannot read one.
func (s *Service) outBegin(ctx context.Context, project string, snapshot bool, sealFor []byte) ([]byte, error) {
	s.outDrop()
	s.mu.Lock()
	pool, blobs, schema := s.pool, s.blobs, s.schema
	s.mu.Unlock()
	if pool == nil {
		return nil, errNotRunning
	}
	var here bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1)`, project).Scan(&here); err != nil {
		return nil, err
	}
	if !here {
		return nil, wire.Errf("not_found", "that project is not here")
	}
	run, stop := context.WithCancel(context.WithoutCancel(ctx))
	opts := pgx.TxOptions{}
	if snapshot {
		opts = pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	}
	tx, err := pool.BeginTx(run, opts)
	if err != nil {
		stop()
		return nil, err
	}
	g := &giving{project: project, tx: tx, stop: stop, pieces: make(chan *pb.HostFrame), copy: snapshot}
	mark := ""
	if snapshot {
		mark, err = carry.Mark(run, tx, project)
	} else {
		err = carry.Lock(run, tx, project)
	}
	if err == nil {
		g.blobs, err = carry.Blobs(run, tx, project, blobs)
	}
	if err != nil {
		_ = tx.Rollback(run)
		stop()
		if errors.Is(err, carry.ErrBusy) {
			return nil, wire.Errf("failed_precondition", "the project has work in flight")
		}
		return nil, err
	}
	give := func(kind, stream string, body []byte) error {
		select {
		case g.pieces <- &pb.HostFrame{Kind: kind, Stream: stream, Body: body}:
			return nil
		case <-run.Done():
			return run.Err()
		}
	}
	go func() {
		defer close(g.pieces)
		out := give
		var sealed *sealstream.Writer
		packed := &tunnel.Pieces{Send: func(b []byte) error { return give(tunnel.KindBackupPiece, "", b) }}
		if sealFor != nil {
			if sealed, g.failed = sealstream.NewWriter(packed, sealFor, tunnel.BackupInfo(project)); g.failed != nil {
				return
			}
			// Inside the seal the pieces are the records of a copy, its head first.
			out = func(kind, stream string, body []byte) error {
				f, err := proto.Marshal(&pb.HostFrame{Kind: kind, Stream: stream, Body: body})
				if err != nil {
					return err
				}
				return record(sealed, f)
			}
			head, _ := json.Marshal(tunnel.CopyBegin{Project: project, Schema: schema, Mark: mark})
			if g.failed = out(tunnel.KindCopyHead, "", head); g.failed != nil {
				return
			}
		}
		if g.failed = carry.Export(run, tx, project, func(table string, rows []byte) error {
			return out(tunnel.KindMoveRows, table, rows)
		}); g.failed != nil {
			return
		}
		for _, name := range g.blobs {
			w := &tunnel.Pieces{Send: func(b []byte) error { return out(tunnel.KindMoveBlob, name, b) }}
			if g.failed = blobs.Get(project, name, w); g.failed != nil {
				return
			}
			if g.failed = w.Flush(); g.failed != nil {
				return
			}
			if g.failed = out(tunnel.KindMoveBlobEnd, name, nil); g.failed != nil {
				return
			}
		}
		if sealed != nil {
			if g.failed = sealed.Close(); g.failed == nil {
				g.failed = packed.Flush()
			}
		}
	}()
	g.limit = time.AfterFunc(takeFor, func() {
		s.moveMu.Lock()
		defer s.moveMu.Unlock()
		if s.giving == g {
			s.outDrop()
		}
	})
	s.giving = g
	return []byte(mark), nil
}

// outDrop stops giving a project, if one is being given: its rows stay as they are unless the end already removed
// them.
func (s *Service) outDrop() {
	g := s.giving
	if g == nil {
		return
	}
	s.giving = nil
	g.limit.Stop()
	g.stop()
	// Making the pieces has stopped once the channel is closed; only then is the transaction free to end.
	for p := range g.pieces {
		_ = p
	}
	_ = g.tx.Rollback(context.Background())
}
