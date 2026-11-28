package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif" // thumbnails
	"image/jpeg"
	_ "image/png" // thumbnails
	"mime"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// Files in the apps: the folder listing, search, versions, moves, Recently Deleted and conflict copies, uploads from
// the chat composer, downloads with Range and image thumbnails. Every change is a file.changed event on
// files:<project>, so open lists update in place.

const (
	keepDays  = 30 // Recently Deleted and earlier versions
	thumbSide = 132
)

func filesStream(project string) string { return "files:" + project }

func fileMime(p string) string {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".markdown":
		return "text/markdown"
	case "":
		return "application/octet-stream"
	}
	if m := mime.TypeByExtension(path.Ext(p)); m != "" {
		m, _, _ = strings.Cut(m, ";")
		return m
	}
	return "application/octet-stream"
}

// titles caches thread titles for one listing.
type titles struct {
	s *Server
	m map[string]string
}

func (t *titles) of(ctx context.Context, id string) string {
	if id == "" {
		return ""
	}
	if t.m == nil {
		t.m = map[string]string{}
	}
	if v, ok := t.m[id]; ok {
		return v
	}
	th, err := t.s.q.GetThread(ctx, id)
	if err == nil {
		t.m[id] = th.Title
	}
	return t.m[id]
}

func (s *Server) fileEntry(ctx context.Context, f store.ProjectFile, tt *titles) *pb.FileEntry {
	e := &pb.FileEntry{Path: f.Path, Name: path.Base(f.Path), Kind: "file", Size: f.Size, Version: f.Version, Mime: fileMime(f.Path),
		By: &pb.FileBy{Kind: f.Actor, ThreadId: f.ThreadID}, ModifiedMs: ms(f.UpdatedAt), ConflictOf: f.ConflictOf}
	if tt != nil {
		e.By.ThreadTitle = tt.of(ctx, f.ThreadID)
	}
	if strings.HasPrefix(f.Path, trashDir) {
		e.DeletedMs = ms(f.UpdatedAt)
	}
	return e
}

func (s *Server) fileChanged(ctx context.Context, f store.ProjectFile, change, old string) {
	e := s.fileEntry(ctx, f, &titles{s: s})
	s.emit(ctx, filesStream(f.ProjectID), &pb.StreamEvent{Id: "file:" + f.Path, Kind: "file.changed",
		Body: &pb.StreamEvent_FileChanged{FileChanged: &pb.FileChanged{File: e, Change: change, OldPath: old}}})
}

// allEntries: every file of the project as entries, the rendered ones included.
func (s *Server) allEntries(ctx context.Context, project string) ([]*pb.FileEntry, error) {
	stored, err := s.q.ListFiles(ctx, project)
	if err != nil {
		return nil, err
	}
	tt := &titles{s: s}
	var out []*pb.FileEntry
	for _, f := range stored {
		out = append(out, s.fileEntry(ctx, f, tt))
	}
	for p, b := range s.generatedFiles(ctx, project, nil, stored) {
		out = append(out, &pb.FileEntry{Path: p, Name: path.Base(p), Kind: "file", Size: int64(len(b)), Mime: fileMime(p), ReadOnly: true,
			By: &pb.FileBy{Kind: "coordinator"}})
	}
	return out, nil
}

func (s *Server) appFilesList(ctx context.Context, req *pb.FilesList) (*pb.Files, error) {
	if _, err := s.q.GetProject(ctx, req.Project); err != nil {
		return nil, wire.Errf("not_found", "no such project")
	}
	prefix := strings.TrimPrefix(req.Prefix, "/")
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	all, err := s.allEntries(ctx, req.Project)
	if err != nil {
		return nil, err
	}
	inTrash := strings.HasPrefix(prefix, trashDir)
	dirs := map[string]*pb.FileEntry{}
	var out []*pb.FileEntry
	for _, e := range all {
		if !strings.HasPrefix(e.Path, prefix) {
			continue
		}
		if !inTrash && strings.HasPrefix(e.Path, trashDir) {
			// Recently Deleted is one folder at the root.
			if prefix == "" && !req.Recursive {
				d := dirs[".trash"]
				if d == nil {
					d = &pb.FileEntry{Path: ".trash", Name: ".trash", Kind: "dir"}
					dirs[".trash"] = d
				}
				d.ChildCount++
				d.ModifiedMs = max(d.ModifiedMs, e.ModifiedMs)
			}
			continue
		}
		rest := strings.TrimPrefix(e.Path, prefix)
		if req.Recursive {
			out = append(out, e)
			continue
		}
		if name, _, ok := strings.Cut(rest, "/"); ok {
			dp := prefix + name
			d := dirs[dp]
			if d == nil {
				d = &pb.FileEntry{Path: dp, Name: name, Kind: "dir", ReadOnly: dp == "memory"}
				dirs[dp] = d
			}
			d.ChildCount++
			d.Size += e.Size
			d.ModifiedMs = max(d.ModifiedMs, e.ModifiedMs)
			continue
		}
		out = append(out, e)
	}
	for _, d := range dirs {
		out = append(out, d)
	}
	if req.Order == "modified_desc" {
		sort.SliceStable(out, func(i, j int) bool { return out[i].ModifiedMs > out[j].ModifiedMs })
	} else {
		sort.SliceStable(out, func(i, j int) bool {
			if (out[i].Kind == "dir") != (out[j].Kind == "dir") {
				return out[i].Kind == "dir"
			}
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		})
	}
	if req.Limit > 0 && int(req.Limit) < len(out) {
		out = out[:req.Limit]
	}
	return &pb.Files{Files: out}, nil
}

// filesSearch: names holding every word, and up to 3 lines per text file holding every word, with the matches.
func (s *Server) filesSearch(ctx context.Context, req *pb.FilesSearch) (*pb.FileSearchResult, error) {
	words := strings.Fields(strings.ToLower(req.Query))
	if len(words) == 0 {
		return nil, bad("query is empty")
	}
	limit := int(req.Limit)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	projects := []string{req.Project}
	if req.Project == "" {
		ps, err := s.q.ListProjects(ctx)
		if err != nil {
			return nil, err
		}
		projects = nil
		for _, p := range ps {
			projects = append(projects, p.ID)
		}
	}
	has := func(s string) bool {
		low := strings.ToLower(s)
		for _, w := range words {
			if !strings.Contains(low, w) {
				return false
			}
		}
		return true
	}
	out := &pb.FileSearchResult{}
	for _, pid := range projects {
		all, err := s.allEntries(ctx, pid)
		if err != nil {
			continue
		}
		stored, _ := s.q.ListFiles(ctx, pid)
		gen := s.generatedFiles(ctx, pid, nil, stored)
		sort.Slice(all, func(i, j int) bool { return all[i].ModifiedMs > all[j].ModifiedMs })
		for _, e := range all {
			if strings.HasPrefix(e.Path, trashDir) {
				continue
			}
			if req.Project == "" {
				e.Project = pid
			}
			if has(e.Name) && len(out.Names) < limit {
				out.Names = append(out.Names, e)
			}
			if len(out.Lines) >= limit || e.Size > 1<<20 {
				continue
			}
			b, ok := gen[e.Path]
			if !ok {
				var buf bytes.Buffer
				if s.readFile(ctx, pid, nil, e.Path, &buf) != nil {
					continue
				}
				b = buf.Bytes()
			}
			if !utf8.Valid(b) {
				continue
			}
			n := 0
			for i, l := range strings.Split(string(b), "\n") {
				if !has(l) {
					continue
				}
				snip := []rune(strings.TrimSpace(l))
				if len(snip) > 200 {
					snip = snip[:200]
				}
				fl := &pb.FileLine{Project: e.Project, Path: e.Path, Line: int32(i + 1), Snippet: string(snip)}
				low := []rune(strings.ToLower(string(snip)))
				for _, w := range words {
					wr := []rune(w)
					for k := 0; k+len(wr) <= len(low); k++ {
						if string(low[k:k+len(wr)]) == w {
							fl.Ranges = append(fl.Ranges, &pb.FileRange{Start: int32(k), End: int32(k + len(wr))})
							k += len(wr) - 1
						}
					}
				}
				out.Lines = append(out.Lines, fl)
				if n++; n == 3 || len(out.Lines) >= limit {
					break
				}
			}
		}
	}
	return out, nil
}

func (s *Server) fileVersions(ctx context.Context, req *pb.FileVersions) (*pb.FileVersionList, error) {
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: req.Path})
	if err != nil {
		return nil, wire.Errf("not_found", "no such file")
	}
	tt := &titles{s: s}
	out := &pb.FileVersionList{Versions: []*pb.FileVersion{{Version: cur.Version, Size: cur.Size, AtMs: ms(cur.UpdatedAt),
		By: &pb.FileBy{Kind: cur.Actor, ThreadId: cur.ThreadID, ThreadTitle: tt.of(ctx, cur.ThreadID)}}}}
	vs, _ := s.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: req.Project, Path: req.Path})
	for _, v := range vs {
		out.Versions = append(out.Versions, &pb.FileVersion{Version: v.Version, Size: v.Size, AtMs: ms(v.UpdatedAt),
			By: &pb.FileBy{Kind: v.Actor, ThreadId: v.ThreadID, ThreadTitle: tt.of(ctx, v.ThreadID)}})
	}
	return out, nil
}

// under returns the stored files at p, or under p/ when p is a folder.
func (s *Server) under(ctx context.Context, project, p string) []store.ProjectFile {
	stored, _ := s.q.ListFiles(ctx, project)
	var out []store.ProjectFile
	for _, f := range stored {
		if f.Path == p || strings.HasPrefix(f.Path, p+"/") {
			out = append(out, f)
		}
	}
	return out
}

func (s *Server) entryAt(ctx context.Context, project, p string) *pb.FileEntry {
	if f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p}); err == nil {
		return s.fileEntry(ctx, f, &titles{s: s})
	}
	return &pb.FileEntry{Path: p, Name: path.Base(p), Kind: "dir", ChildCount: int32(len(s.under(ctx, project, p)))}
}

func (s *Server) renameFile(ctx context.Context, project, from, to, change string) error {
	f, err := s.q.RenameFile(ctx, store.RenameFileParams{ProjectID: project, Path: from, ToPath: to})
	if err != nil {
		return err
	}
	_ = s.q.MoveFileVersions(ctx, store.MoveFileVersionsParams{ProjectID: project, Path: from, ToPath: to})
	s.fileChanged(ctx, f, change, from)
	return nil
}

func (s *Server) fileMove(ctx context.Context, req *pb.FileMove) (*pb.FileEntry, error) {
	from, err := cleanFilePath(req.From, true)
	if err != nil {
		return nil, err
	}
	to, err := cleanFilePath(req.To, true)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(to, trashDir) || strings.HasPrefix(from, trashDir) || to == from || strings.HasPrefix(to, from+"/") {
		return nil, bad("move a file or folder to a new name outside %s and outside itself", trashDir)
	}
	files := s.under(ctx, req.Project, from)
	if len(files) == 0 {
		return nil, wire.Errf("not_found", "no such file or folder")
	}
	for _, f := range files {
		if len(s.under(ctx, req.Project, to+strings.TrimPrefix(f.Path, from))) > 0 {
			return nil, wire.Errf("conflict", "%s already exists", to)
		}
	}
	for _, f := range files {
		if err := s.renameFile(ctx, req.Project, f.Path, to+strings.TrimPrefix(f.Path, from), "moved"); err != nil {
			return nil, err
		}
	}
	return s.entryAt(ctx, req.Project, to), nil
}

func (s *Server) fileDelete(ctx context.Context, req *pb.FileDelete) error {
	p, err := cleanFilePath(req.Path, true)
	if err != nil {
		return err
	}
	files := s.under(ctx, req.Project, p)
	if len(files) == 0 {
		return wire.Errf("not_found", "no such file or folder")
	}
	for _, f := range files {
		if err := s.trashFile(ctx, req.Project, f.Path, -1); err != nil {
			return err
		}
	}
	return nil
}

// freeName is p, or "stem 2.ext", "stem 3.ext" … when p is taken.
func (s *Server) freeName(ctx context.Context, project, p string) string {
	ext := path.Ext(p)
	stem := strings.TrimSuffix(p, ext)
	for i := 1; i < 1000; i++ {
		cand := p
		if i > 1 {
			cand = fmt.Sprintf("%s %d%s", stem, i, ext)
		}
		if len(s.under(ctx, project, cand)) == 0 {
			return cand
		}
	}
	return stem + " " + ids.New("x") + ext
}

func (s *Server) fileRestore(ctx context.Context, req *pb.FileRestore) (*pb.FileEntry, error) {
	p := strings.TrimSuffix(req.Path, "/")
	if !strings.HasPrefix(p, trashDir) {
		p = trashDir + p
	}
	files := s.under(ctx, req.Project, p)
	if len(files) == 0 {
		return nil, wire.Errf("not_found", "no such file in Recently Deleted")
	}
	orig := s.freeName(ctx, req.Project, strings.TrimPrefix(p, trashDir))
	for _, f := range files {
		if err := s.renameFile(ctx, req.Project, f.Path, orig+strings.TrimPrefix(f.Path, p), "restored"); err != nil {
			return nil, err
		}
	}
	return s.entryAt(ctx, req.Project, orig), nil
}

func (s *Server) conflictResolve(ctx context.Context, req *pb.ConflictResolve) (*pb.FileEntry, error) {
	cp, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: req.CopyPath})
	if err != nil || cp.ConflictOf == "" {
		return nil, wire.Errf("not_found", "no such conflict copy")
	}
	switch req.Keep {
	case "original":
	case "copy":
		var buf bytes.Buffer
		if err := s.blobs.Get(req.Project, cp.Blob, &buf); err != nil {
			return nil, err
		}
		if _, _, err := s.putFile(ctx, req.Project, cp.ConflictOf, -1, &buf, "human", "", "you"); err != nil {
			return nil, err
		}
	default:
		return nil, bad("keep is copy or original")
	}
	if err := s.trashFile(ctx, req.Project, cp.Path, -1); err != nil {
		return nil, err
	}
	return s.entryAt(ctx, req.Project, cp.ConflictOf), nil
}

// fileRefs resolves a message's attachments to files in the project.
func (s *Server) fileRefs(ctx context.Context, project string, atts []*pb.ChatAttachment) ([]*pb.FileRef, error) {
	var out []*pb.FileRef
	for _, a := range atts {
		p := a.GetPath()
		if id := a.GetUploadId(); id != "" {
			u, err := s.q.GetUpload(ctx, id)
			if err != nil || u.ProjectID != project {
				return nil, bad("no such upload %s", id)
			}
			p = u.Path
		}
		ref, err := s.fileRef(ctx, project, p)
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, nil
}

func (s *Server) fileRef(ctx context.Context, project, p string) (*pb.FileRef, error) {
	p, err := cleanFilePath(p, false)
	if err != nil {
		return nil, err
	}
	if generatedPath(p) {
		return &pb.FileRef{Path: p, Mime: fileMime(p)}, nil
	}
	f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	if err != nil {
		return nil, bad("no file %s in the project", p)
	}
	return &pb.FileRef{Path: f.Path, Size: f.Size, Mime: fileMime(f.Path)}, nil
}

func refPaths(refs []*pb.FileRef) string {
	var ps []string
	for _, r := range refs {
		ps = append(ps, r.Path)
	}
	return strings.Join(ps, ", ")
}

// filesUpkeep drops earlier versions past 10 or 30 days, and files deleted more than 30 days ago.
func (s *Server) filesUpkeep(ctx context.Context) {
	if vs, err := s.q.OldFileVersions(ctx); err == nil {
		for _, v := range vs {
			_ = s.blobs.Delete(v.Blob)
			_ = s.q.DropFileVersion(ctx, store.DropFileVersionParams{ProjectID: v.ProjectID, Path: v.Path, Version: v.Version})
		}
	}
	if fs, err := s.q.OldTrash(ctx); err == nil {
		for _, f := range fs {
			s.dropFile(ctx, f)
		}
	}
}

// --- HTTP for the apps (session cookie): upload, download, thumbnail.

func (s *Server) appFileProject(w http.ResponseWriter, r *http.Request) (string, bool) {
	pr, err := s.q.GetProject(r.Context(), r.PathValue("project"))
	if err != nil {
		http.Error(w, "no such project", http.StatusNotFound)
		return "", false
	}
	return pr.ID, true
}

// fileUpload: POST /v1/files/{project}/upload?name=, the body is the file. It lands in uploads/<date>/.
func (s *Server) fileUpload(w http.ResponseWriter, r *http.Request) {
	project, ok := s.appFileProject(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	name := path.Base(strings.ReplaceAll(strings.TrimSpace(r.URL.Query().Get("name")), "\\", "/"))
	if name == "" || name == "." || name == "/" || strings.HasPrefix(name, ".") {
		http.Error(w, "name is the file's name", http.StatusBadRequest)
		return
	}
	if r.ContentLength > fileMax {
		http.Error(w, "Files are up to "+sizeWord(fileMax), http.StatusRequestEntityTooLarge)
		return
	}
	day := time.Now().In(s.workspaceTZ(ctx)).Format("2006-01-02")
	p := s.freeName(ctx, project, "uploads/"+day+"/"+name)
	f, _, err := s.putFile(ctx, project, p, 0, http.MaxBytesReader(w, r.Body, fileMax+1), "human", "", "you")
	if err != nil {
		httpErr(w, err)
		return
	}
	id := ids.New("up")
	if err := s.q.AddUpload(ctx, store.AddUploadParams{ID: id, ProjectID: project, Path: f.Path}); err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"upload_id": id, "path": f.Path, "size": f.Size, "mime": fileMime(f.Path)})
}

// fileBytes reads path at version v (0: the current one).
func (s *Server) fileBytes(ctx context.Context, project, p string, v int) ([]byte, time.Time, error) {
	var buf bytes.Buffer
	if v > 0 {
		if cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p}); err == nil && int(cur.Version) != v {
			old, err := s.q.GetFileVersion(ctx, store.GetFileVersionParams{ProjectID: project, Path: p, Version: int32(v)})
			if err != nil {
				return nil, time.Time{}, wire.Errf("not_found", "no such version")
			}
			err = s.blobs.Get(project, old.Blob, &buf)
			return buf.Bytes(), old.UpdatedAt.Time, err
		}
	}
	if err := s.readFile(ctx, project, nil, p, &buf); err != nil {
		return nil, time.Time{}, err
	}
	mod := time.Now()
	if f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p}); err == nil {
		mod = f.UpdatedAt.Time
	}
	return buf.Bytes(), mod, nil
}

// fileDownload: GET /v1/files/{project}/raw?path=&v=, with Range.
func (s *Server) fileDownload(w http.ResponseWriter, r *http.Request) {
	project, ok := s.appFileProject(w, r)
	if !ok {
		return
	}
	p := r.URL.Query().Get("path")
	v, _ := strconv.Atoi(r.URL.Query().Get("v"))
	b, mod, err := s.fileBytes(r.Context(), project, p, v)
	if err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", fileMime(p))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// A page or SVG someone wrote opens in a sandbox with no origin: it never runs as the app, with your session.
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": path.Base(p)}))
	http.ServeContent(w, r, path.Base(p), mod, bytes.NewReader(b))
}

// fileThumb: GET /v1/files/{project}/thumb?path=&v=, a JPEG that fits 132 px, for images.
func (s *Server) fileThumb(w http.ResponseWriter, r *http.Request) {
	project, ok := s.appFileProject(w, r)
	if !ok {
		return
	}
	p := r.URL.Query().Get("path")
	if !strings.HasPrefix(fileMime(p), "image/") {
		http.Error(w, "no thumbnail for this kind of file", http.StatusNotFound)
		return
	}
	v, _ := strconv.Atoi(r.URL.Query().Get("v"))
	b, _, err := s.fileBytes(r.Context(), project, p, v)
	if err != nil {
		httpErr(w, err)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		http.Error(w, "not an image this broker can read", http.StatusUnsupportedMediaType)
		return
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, shrink(img, thumbSide), &jpeg.Options{Quality: 80}); err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(out.Bytes())
}

// shrink scales img to fit side×side by averaging the pixels each output pixel covers.
func shrink(img image.Image, side int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return img
	}
	scale := float64(side) / float64(max(w, h))
	if scale > 1 {
		scale = 1
	}
	ow, oh := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := 0; y < oh; y++ {
		y0, y1 := b.Min.Y+y*h/oh, b.Min.Y+max((y+1)*h/oh, y*h/oh+1)
		for x := 0; x < ow; x++ {
			x0, x1 := b.Min.X+x*w/ow, b.Min.X+max((x+1)*w/ow, x*w/ow+1)
			var r, g, bl, a, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, ca := img.At(xx, yy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = uint8(r/n>>8), uint8(g/n>>8), uint8(bl/n>>8), uint8(a/n>>8)
		}
	}
	return out
}
