package host

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/project/blob"
	"example.com/app/project/carry"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// copies are the projects this computer is the standby of: each one whole in one sealed file under
// copies/, beside the records and never in them, so nothing here acts on a copy.
type copies struct {
	mu    sync.Mutex
	store *blob.Store
	// keeping is the copy that is arriving, if one is.
	keeping *keeping
}

// keeping is a copy on its way in: its records go into in; put is closed when sealing them ended, and failed is how.
type keeping struct {
	begin  tunnel.CopyBegin
	in     *io.PipeWriter
	put    chan struct{}
	failed error
	limit  *time.Timer
	// sealed is a backup being restored: its pieces are the sealed bytes, opened here on their way in.
	sealed bool
}

// copyMark is the state a project here is in.
func (s *Service) copyMark(ctx context.Context, project string) ([]byte, error) {
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	if pool == nil {
		return nil, errNotRunning
	}
	mark, err := carry.Mark(ctx, pool, project)
	if err != nil {
		return nil, wire.Errf("not_found", "that project is not here")
	}
	return []byte(mark), nil
}

func (s *Service) marksPath() string { return filepath.Join(s.dir, "copies", "marks.json") }

// marks are the copies kept here, by project.
func (s *Service) marks() map[string]tunnel.CopyBegin {
	out := map[string]tunnel.CopyBegin{}
	if body, err := os.ReadFile(s.marksPath()); err == nil {
		_ = json.Unmarshal(body, &out)
	}
	return out
}

func (s *Service) saveMarks(m map[string]tunnel.CopyBegin) error {
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	tmp := s.marksPath() + ".tmp"
	if err := os.WriteFile(tmp, body, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.marksPath())
}

// copyStore is where the copies are kept, opened when first needed. The caller holds copies.mu.
func (s *Service) copyStore() (*blob.Store, error) {
	c := &s.copies
	if c.store == nil {
		store, err := blob.Open(filepath.Join(s.dir, "copies"))
		if err != nil {
			return nil, err
		}
		c.store = store
	}
	return c.store, nil
}

// keep takes one step of keeping a copy of a project this computer is the standby of.
func (s *Service) keep(f *pb.HostFrame) ([]byte, error) {
	c := &s.copies
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := s.copyStore(); err != nil {
		return nil, err
	}
	switch f.Kind {
	case tunnel.KindCopyList:
		return json.Marshal(s.marks())
	case tunnel.KindCopyDrop:
		m := s.marks()
		delete(m, string(f.Body))
		if err := s.saveMarks(m); err != nil {
			return nil, err
		}
		return nil, c.store.Delete(string(f.Body))
	case tunnel.KindCopyBegin:
		return nil, s.keepBegin(f.Body)
	case tunnel.KindBackupInBegin:
		return nil, s.backupIn(f.Body)
	case tunnel.KindCopyAbort:
		s.keepDrop()
		return nil, nil
	}
	k := c.keeping
	if k == nil {
		return nil, wire.Errf("failed_precondition", "no copy is on its way here")
	}
	switch f.Kind {
	case tunnel.KindCopyPiece, tunnel.KindBackupPiece:
		if k.sealed != (f.Kind == tunnel.KindBackupPiece) {
			return nil, wire.Errf("failed_precondition", "that piece is not of what is on its way here")
		}
		if k.sealed {
			_, err := k.in.Write(f.Body)
			return nil, err
		}
		return nil, record(k.in, f.Body)
	case tunnel.KindCopyCommit:
		if string(f.Body) != k.begin.Project {
			return nil, wire.Errf("failed_precondition", "that copy is not on its way here")
		}
		_ = k.in.Close()
		<-k.put
		k.limit.Stop()
		c.keeping = nil
		if k.failed != nil {
			return nil, k.failed
		}
		m := s.marks()
		m[k.begin.Project] = k.begin
		if err := s.saveMarks(m); err != nil {
			return nil, err
		}
		if s.Kept != nil && !k.sealed {
			s.Kept(k.begin.Project)
		}
		return nil, nil
	}
	return nil, wire.Errf("bad_request", "this computer does not know %q", f.Kind)
}

// record writes one record of a copy: its length, then its bytes.
func record(w io.Writer, body []byte) error {
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(body)))
	if _, err := w.Write(n[:]); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}

func (s *Service) keepBegin(body []byte) error {
	var b tunnel.CopyBegin
	if err := json.Unmarshal(body, &b); err != nil || b.Project == "" {
		return wire.Errf("bad_request", "the copy to keep does not parse")
	}
	s.keepDrop()
	c := &s.copies
	pr, pw := io.Pipe()
	k := &keeping{begin: b, in: pw, put: make(chan struct{})}
	store := c.store
	go func() {
		// The copy before stays until this one is whole: the store puts a blob in place only at its end.
		_, err := store.Put(b.Project, b.Project, pr, 0)
		_ = pr.CloseWithError(err)
		k.failed = err
		close(k.put)
	}()
	head, err := proto.Marshal(&pb.HostFrame{Kind: tunnel.KindCopyHead, Body: body})
	if err == nil {
		err = record(pw, head)
	}
	if err != nil {
		_ = pw.CloseWithError(err)
		<-k.put
		return err
	}
	k.limit = time.AfterFunc(takeFor, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.keeping == k {
			s.keepDrop()
		}
	})
	c.keeping = k
	return nil
}

// keepDrop gives up the copy that is arriving, if one is; the copy kept before it stays.
func (s *Service) keepDrop() {
	c := &s.copies
	k := c.keeping
	if k == nil {
		return
	}
	c.keeping = nil
	k.limit.Stop()
	_ = k.in.CloseWithError(errors.New("the copy was given up"))
	<-k.put
}
