package host

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/sealbox"
	"example.com/app/services/internal/common/sealstream"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
)

// backupIn starts a restore (ADR 0007): a project's sealed backup arrives as the broker keeps it, and this computer
// was handed its data key, sealed for its own box key by the app that holds the recovery phrase. It is opened as it
// arrives and kept as a standby keeps a copy; copy.take then runs the project from it. A backup that does not open
// whole, or is another project's, is not kept. The caller holds copies.mu.
func (s *Service) backupIn(body []byte) error {
	var b tunnel.BackupIn
	if err := json.Unmarshal(body, &b); err != nil || b.Project == "" || b.Machine == "" || len(b.Key) == 0 {
		return wire.Errf("bad_request", "the backup to restore does not parse")
	}
	if s.Box == nil {
		return wire.Errf("failed_precondition", "this computer has no box key")
	}
	data, err := sealbox.Open(s.Box(), tunnel.RestoreInfo(b.Project, b.Machine), b.Key)
	if err != nil {
		return wire.Errf("permission_denied", "the backup's key is not sealed for this computer")
	}
	s.keepDrop()
	c := &s.copies
	sealed, in := io.Pipe()
	k := &keeping{begin: tunnel.CopyBegin{Project: b.Project}, in: in, put: make(chan struct{}), sealed: true}
	store := c.store
	go func() {
		plain, out := io.Pipe()
		opened := make(chan error, 1)
		head := &copyHead{w: out, project: b.Project}
		go func() {
			err := sealstream.OpenWith(sealed, data, head)
			if err == nil && !head.read {
				err = errors.New("the backup has no head")
			}
			_ = out.CloseWithError(err)
			opened <- err
		}()
		// A copy kept here before stays until this one is whole: the store puts a blob in place only at its end.
		_, err := store.Put(b.Project, b.Project, plain, 0)
		_ = plain.CloseWithError(err)
		_ = sealed.CloseWithError(err)
		if oerr := <-opened; oerr != nil {
			err = oerr
		}
		k.begin.Schema, k.begin.Mark = head.begin.Schema, head.begin.Mark
		k.failed = err
		close(k.put)
	}()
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

// copyHead passes the records of a copy on and reads its head, the first record: the backup must be of the project
// it was asked for.
type copyHead struct {
	w       io.Writer
	project string
	buf     []byte
	read    bool
	begin   tunnel.CopyBegin
}

func (h *copyHead) Write(b []byte) (int, error) {
	if h.read {
		return h.w.Write(b)
	}
	h.buf = append(h.buf, b...)
	if len(h.buf) < 4 {
		return len(b), nil
	}
	n := int(binary.BigEndian.Uint32(h.buf))
	if n > 1<<16 {
		return 0, errors.New("the backup does not start with a head")
	}
	if len(h.buf)-4 < n {
		return len(b), nil
	}
	f := &pb.HostFrame{}
	if err := proto.Unmarshal(h.buf[4:4+n], f); err != nil || f.Kind != tunnel.KindCopyHead {
		return 0, errors.New("the backup does not start with a head")
	}
	if err := json.Unmarshal(f.Body, &h.begin); err != nil || h.begin.Project != h.project {
		return 0, errors.New("the backup is another project's")
	}
	h.read = true
	if _, err := h.w.Write(h.buf); err != nil {
		return 0, err
	}
	h.buf = nil
	return len(b), nil
}
