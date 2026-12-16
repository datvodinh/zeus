package host

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"example.com/app/project/blob"
	"example.com/app/project/late"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// asideSuffix names the file a project's rows were set aside in, beside the copies.
const asideSuffix = ".aside"

// latePiece is how much of a file one piece of a report carries.
const latePiece = 192 << 10

// lateState is the report of late records this computer is giving, and the one it is taking.
type lateState struct {
	mu  sync.Mutex
	out *lateOut
	in  *lateIn
}

// lateOut is a report on its way out: the report's text and the changed files, read one piece at a time.
type lateOut struct {
	project string
	items   []lateItem
	next    int
	cur     io.ReadCloser
}

type lateItem struct {
	path, blob string
	text       []byte
}

// lateIn is a report on its way in, its files in a folder of their own until the commit.
type lateIn struct {
	begin tunnel.LateBegin
	dir   string
	files []late.InFile
	cur   *os.File
	path  string
}

// late takes one step of the late records: giving a report from the rows set aside here, or taking one for a
// project held here.
func (s *Service) late(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	sd, err := s.running()
	if err != nil {
		return nil, err
	}
	l := &s.lates
	l.mu.Lock()
	defer l.mu.Unlock()
	switch f.Kind {
	case tunnel.KindLateList:
		return s.asides()
	case tunnel.KindLateHeads:
		var h tunnel.LateHeads
		if err := json.Unmarshal(f.Body, &h); err != nil || h.Project == "" {
			return nil, wire.Errf("bad_request", "the take to read does not parse")
		}
		return sd.Late.Heads(ctx, h.Project, h.From)
	case tunnel.KindLateOutBegin:
		return s.lateOutBegin(f.Body)
	case tunnel.KindLateOutNext:
		return s.lateOutNext(string(f.Body))
	case tunnel.KindLateOutEnd, tunnel.KindLateOutAbort:
		project := string(f.Body)
		if l.out != nil && l.out.project == project {
			l.out.close()
			l.out = nil
		}
		if f.Kind == tunnel.KindLateOutAbort {
			return nil, nil
		}
		s.copies.mu.Lock()
		defer s.copies.mu.Unlock()
		store, err := s.copyStore()
		if err != nil {
			return nil, err
		}
		s.log.Info("the rows set aside of a project are reported", "project", project)
		return nil, store.Delete(project + asideSuffix)
	case tunnel.KindLateBegin:
		var b tunnel.LateBegin
		if err := json.Unmarshal(f.Body, &b); err != nil || b.Project == "" || b.From == "" {
			return nil, wire.Errf("bad_request", "the report to take does not parse")
		}
		s.lateInDrop()
		have, err := sd.Late.Have(ctx, late.In{Project: b.Project, From: b.From, FromName: b.FromName, TakenMs: b.TakenMs})
		if err != nil || have {
			return []byte("have"), err
		}
		dir, err := os.MkdirTemp(s.dir, "late-in-")
		if err != nil {
			return nil, err
		}
		l.in = &lateIn{begin: b, dir: dir}
		return nil, nil
	case tunnel.KindLatePiece:
		if l.in == nil {
			return nil, wire.Errf("failed_precondition", "no report is on its way here")
		}
		p := &pb.HostFrame{}
		if err := proto.Unmarshal(f.Body, p); err != nil {
			return nil, wire.Errf("bad_request", "the piece does not parse")
		}
		return nil, l.in.piece(p)
	case tunnel.KindLateCommit:
		in := l.in
		if in == nil || in.begin.Project != string(f.Body) || in.cur != nil {
			return nil, wire.Errf("failed_precondition", "that report is not on its way here")
		}
		defer s.lateInDrop()
		b := in.begin
		_, err := sd.Late.Receive(ctx, late.In{Project: b.Project, From: b.From, FromName: b.FromName, TakenMs: b.TakenMs}, in.files)
		return nil, err
	}
	return nil, wire.Errf("bad_request", "this computer does not know %q", f.Kind)
}

// asides are the projects whose rows are set aside here.
func (s *Service) asides() ([]byte, error) {
	s.copies.mu.Lock()
	defer s.copies.mu.Unlock()
	store, err := s.copyStore()
	if err != nil {
		return nil, err
	}
	names, err := store.Names("")
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, n := range names {
		if p, ok := strings.CutSuffix(n, asideSuffix); ok {
			out = append(out, p)
		}
	}
	return json.Marshal(out)
}

// lateOutBegin reads the rows set aside of a project, keeps those the copy its standby took did not have, and
// makes the report of them. With none there is no report. The caller holds lates.mu.
func (s *Service) lateOutBegin(body []byte) ([]byte, error) {
	var o tunnel.LateOut
	var t late.Took
	if err := json.Unmarshal(body, &o); err != nil || o.Project == "" || json.Unmarshal(o.Took, &t) != nil {
		return nil, wire.Errf("bad_request", "the report to make does not parse")
	}
	l := &s.lates
	if l.out != nil {
		l.out.close()
		l.out = nil
	}
	all := late.Rows{}
	s.copies.mu.Lock()
	store, err := s.copyStore()
	if err == nil {
		err = readRows(store, o.Project, o.Project+asideSuffix, all.Add)
	}
	s.copies.mu.Unlock()
	if errors.Is(err, os.ErrNotExist) {
		return nil, wire.Errf("not_found", "no rows of that project are set aside here")
	}
	if err != nil {
		return nil, err
	}
	rows, err := late.Late(t, all)
	if err != nil {
		return nil, err
	}
	if rows.Empty() {
		return json.Marshal(tunnel.LateSummary{Empty: true})
	}
	r := late.Build(t, o.FromName, all, rows)
	out := &lateOut{project: o.Project, items: []lateItem{{path: late.ReportName, text: r.Text}}}
	s.mu.Lock()
	blobs := s.blobs
	s.mu.Unlock()
	for _, f := range r.Files {
		if f.Body != nil {
			out.items = append(out.items, lateItem{path: late.FilesDir + f.Path, text: f.Body})
			continue
		}
		if blobs == nil || !blobs.Has(f.Blob) {
			s.log.Warn("a late file's bytes are not here", "project", o.Project, "path", f.Path)
			continue
		}
		out.items = append(out.items, lateItem{path: late.FilesDir + f.Path, blob: f.Blob})
	}
	l.out = out
	return json.Marshal(tunnel.LateSummary{Files: len(out.items) - 1})
}

// lateOutNext is the report's next piece, nothing at its end. The caller holds lates.mu.
func (s *Service) lateOutNext(project string) ([]byte, error) {
	o := s.lates.out
	if o == nil || o.project != project {
		return nil, wire.Errf("failed_precondition", "no report of that project is being given")
	}
	if o.next == len(o.items) {
		return nil, nil
	}
	it := o.items[o.next]
	if o.cur == nil {
		if it.blob == "" {
			o.cur = io.NopCloser(bytes.NewReader(it.text))
		} else {
			s.mu.Lock()
			blobs := s.blobs
			s.mu.Unlock()
			o.cur = blobReader(blobs, project, it.blob)
		}
	}
	buf := make([]byte, latePiece)
	n, err := io.ReadFull(o.cur, buf)
	if n > 0 {
		return proto.Marshal(&pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: it.path, Body: buf[:n]})
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	_ = o.cur.Close()
	o.cur = nil
	o.next++
	return proto.Marshal(&pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: it.path})
}

func (o *lateOut) close() {
	if o.cur != nil {
		_ = o.cur.Close()
	}
}

// blobReader reads a blob as it is opened, so a large file is never whole in memory.
func blobReader(blobs *blob.Store, project, name string) io.ReadCloser {
	pr, pw := io.Pipe()
	go func() { _ = pw.CloseWithError(blobs.Get(project, name, pw)) }()
	return pr
}

// piece writes one piece of a report's file into the report's folder.
func (in *lateIn) piece(p *pb.HostFrame) error {
	switch p.Kind {
	case tunnel.KindMoveBlob, tunnel.KindMoveBlobEnd:
	default:
		return wire.Errf("bad_request", "a piece of kind %q in a report", p.Kind)
	}
	if in.cur != nil && in.path != p.Stream {
		return wire.Errf("bad_request", "a piece of %s inside %s", p.Stream, in.path)
	}
	if in.cur == nil {
		f, err := os.CreateTemp(in.dir, "f-")
		if err != nil {
			return err
		}
		in.cur, in.path = f, p.Stream
	}
	if p.Kind == tunnel.KindMoveBlob {
		_, err := in.cur.Write(p.Body)
		return err
	}
	name := in.cur.Name()
	if err := in.cur.Close(); err != nil {
		return err
	}
	in.files = append(in.files, late.InFile{Path: in.path, Open: func() (io.ReadCloser, error) { return os.Open(name) }})
	in.cur, in.path = nil, ""
	return nil
}

// lateInDrop gives up the report on its way in, if one is. The caller holds lates.mu.
func (s *Service) lateInDrop() {
	in := s.lates.in
	if in == nil {
		return
	}
	s.lates.in = nil
	if in.cur != nil {
		_ = in.cur.Close()
	}
	_ = os.RemoveAll(in.dir)
}

// readRows hands each batch of rows in the kept file name of project to add.
func readRows(store *blob.Store, project, name string, add func(table string, rows []byte) error) error {
	r := &rowsReader{add: add}
	if err := store.Get(project, name, r); err != nil {
		return err
	}
	if len(r.buf) != 0 {
		return errors.New("the file ends in the middle of a record")
	}
	return nil
}

// rowsReader reads the records of a kept copy or aside file as they are written to it.
type rowsReader struct {
	buf []byte
	add func(table string, rows []byte) error
}

func (r *rowsReader) Write(b []byte) (int, error) {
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
		if f.Kind == tunnel.KindMoveRows {
			if err := r.add(f.Stream, f.Body); err != nil {
				return 0, err
			}
		}
	}
	return len(b), nil
}
