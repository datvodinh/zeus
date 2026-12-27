package backup

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"example.com/app/shared/common/sealstream"
)

// Store is where backups are kept: the broker's blob store (project/blob), on disk or in a bucket, which seals what it
// keeps with the project's key. A missing blob is an error that is os.ErrNotExist.
type Store interface {
	// Put keeps what r gives as name, whole or not at all, refusing more than limit bytes (0 = no limit).
	Put(project, name string, r io.Reader, limit int64) (int64, error)
	Get(project, name string, w io.Writer) error
	Size(name string) (int64, error)
	Delete(name string) error
	Names(prefix string) ([]string, error)
}

// Name is the blob a project's backup is kept as, under that project in the broker's blob store.
func Name(project string) string { return "backup-" + project }

// headMax holds the start of a sealed backup: its magic, the data key sealed for the backup key and the nonce prefix.
const headMax = 4 << 10

// keep puts the pieces next gives into the store as the project's backup, in place of the one before only once the
// last has come; a piece that fails or a backup over the limit leaves the one before. done is the end of the pieces.
func (s *Service) keep(project string, next func() (piece []byte, done bool, err error)) (int64, error) {
	pr, pw := io.Pipe()
	type put struct {
		n   int64
		err error
	}
	stored := make(chan put, 1)
	go func() {
		n, err := s.blobs.Put(project, Name(project), pr, s.max)
		// A store that stopped reading (a backup over the limit) ends the write that waits for it.
		_ = pr.CloseWithError(err)
		stored <- put{n, err}
	}()
	var head bytes.Buffer
	for {
		piece, done, err := next()
		if err != nil {
			_ = pw.CloseWithError(err)
			<-stored
			return 0, err
		}
		if done {
			break
		}
		if head.Len() < headMax {
			head.Write(piece[:min(len(piece), headMax-head.Len())])
		}
		if _, err := pw.Write(piece); err != nil {
			if r := <-stored; r.err != nil {
				return 0, r.err
			}
			return 0, err
		}
	}
	_ = pw.Close()
	r := <-stored
	if r.err != nil {
		return 0, r.err
	}
	s.remember(project, head.Bytes())
	return r.n, nil
}

// remember keeps the sealed data key of a project's backup from its start, so a list does not read the store.
func (s *Service) remember(project string, start []byte) {
	var sealed []byte
	if h, err := sealstream.ReadHead(bytes.NewReader(start)); err == nil {
		sealed = h.Sealed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heads[project] = sealed
}

func (s *Service) forgetHead(project string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if project == "" {
		clear(s.heads)
		return
	}
	delete(s.heads, project)
}

// sealedKey is the data key of a project's backup as it is sealed for the backup key, nil when there is none.
func (s *Service) sealedKey(project string) []byte {
	s.mu.Lock()
	sealed, ok := s.heads[project]
	s.mu.Unlock()
	if ok {
		return sealed
	}
	r, err := s.reader(project)
	if err != nil {
		return nil
	}
	defer func() { _ = r.Close() }()
	start, _ := io.ReadAll(io.LimitReader(r, headMax))
	s.remember(project, start)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.heads[project]
}

// reader reads a project's backup from the store; a missing one is an error that is os.ErrNotExist.
func (s *Service) reader(project string) (*blobReader, error) {
	size, err := s.blobs.Size(Name(project))
	if err != nil {
		return nil, err
	}
	return &blobReader{size: size, get: func(w io.Writer) error { return s.blobs.Get(project, Name(project), w) }}, nil
}

// blobReader reads and seeks a blob the store can only give from its start: a seek back starts it again, and a
// seek forward skips. A range download reads at most what comes before its end.
type blobReader struct {
	get       func(w io.Writer) error
	size, pos int64
	r         *io.PipeReader
	// at is how much of the blob r has given.
	at int64
}

func (b *blobReader) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += b.pos
	case io.SeekEnd:
		offset += b.size
	}
	if offset < 0 {
		return 0, errors.New("seek before the start of the backup")
	}
	b.pos = offset
	return offset, nil
}

func (b *blobReader) Read(p []byte) (int, error) {
	if b.pos >= b.size {
		return 0, io.EOF
	}
	if b.r == nil || b.at > b.pos {
		_ = b.Close()
		pr, pw := io.Pipe()
		go func() { _ = pw.CloseWithError(b.get(pw)) }()
		b.r, b.at = pr, 0
	}
	if b.at < b.pos {
		n, err := io.CopyN(io.Discard, b.r, b.pos-b.at)
		b.at += n
		if err != nil {
			return 0, err
		}
	}
	n, err := b.r.Read(p[:min(int64(len(p)), b.size-b.pos)])
	b.pos += int64(n)
	b.at += int64(n)
	if errors.Is(err, io.EOF) && b.pos < b.size {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

// Close stops the store's read, if one is going.
func (b *blobReader) Close() error {
	if b.r != nil {
		_ = b.r.Close()
		b.r = nil
	}
	return nil
}

// Download sends a project's sealed backup as the broker keeps it: GET /v1/backups/{project}. The caller is signed
// in; what it gets opens only with the recovery phrase.
func (s *Service) Download(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if !projectID.MatchString(project) {
		http.Error(w, "no such backup", http.StatusNotFound)
		return
	}
	br, err := s.reader(project)
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "no such backup", http.StatusNotFound)
		return
	}
	if err != nil {
		s.logger.Warn("backup not read", "project", project, "err", err)
		http.Error(w, "the backup cannot be read now: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = br.Close() }()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+project+`.backup"`)
	http.ServeContent(w, r, "", time.Time{}, br)
}
