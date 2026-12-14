package files

import (
	"bytes"
	"context"
	"fmt"
	_ "image/gif" // thumbnails
	_ "image/png" // thumbnails
	"mime"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// Files in the apps: the folder listing, search, versions, moves, Recently Deleted and conflict copies, uploads from
// the chat composer, downloads with Range and image thumbnails. Every change is a file.changed event on
// files:<project>, so open lists update in place.

const thumbSide = 132

func filesStream(project string) string { return "files:" + project }

func Mime(p string) string {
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
	s *Service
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

func (s *Service) fileEntry(ctx context.Context, f store.ProjectFile, tt *titles) *pb.FileEntry {
	e := &pb.FileEntry{
		Path: f.Path, Name: path.Base(f.Path), Kind: "file", Size: f.Size, Version: f.Version, Mime: Mime(f.Path),
		By: &pb.FileBy{Kind: f.Actor, ThreadId: f.ThreadID}, ModifiedMs: pgval.Ms(f.UpdatedAt), ConflictOf: f.ConflictOf,
	}
	if tt != nil {
		e.By.ThreadTitle = tt.of(ctx, f.ThreadID)
	}
	if strings.HasPrefix(f.Path, trashDir) {
		e.DeletedMs = pgval.Ms(f.UpdatedAt)
	}
	return e
}

func (s *Service) fileChanged(ctx context.Context, f store.ProjectFile, change, old string) {
	e := s.fileEntry(ctx, f, &titles{s: s})
	s.host.Emit(ctx, filesStream(f.ProjectID), &pb.StreamEvent{
		Id: "file:" + f.Path, Kind: "file.changed",
		Body: &pb.StreamEvent_FileChanged{FileChanged: &pb.FileChanged{File: e, Change: change, OldPath: old}},
	})
}

// allEntries: every file of the project as entries, the rendered ones included.
func (s *Service) allEntries(ctx context.Context, project string) ([]*pb.FileEntry, error) {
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
		out = append(out, &pb.FileEntry{
			Path: p, Name: path.Base(p), Kind: "file", Size: int64(len(b)), Mime: Mime(p), ReadOnly: true,
			By: &pb.FileBy{Kind: "coordinator"},
		})
	}
	return out, nil
}

func (s *Service) AppList(ctx context.Context, req *pb.FilesList) (*pb.Files, error) {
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
func (s *Service) Search(ctx context.Context, req *pb.FilesSearch) (*pb.FileSearchResult, error) {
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

func (s *Service) Versions(ctx context.Context, req *pb.FileVersions) (*pb.FileVersionList, error) {
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: req.Path})
	if err != nil {
		return nil, wire.Errf("not_found", "no such file")
	}
	tt := &titles{s: s}
	out := &pb.FileVersionList{Versions: []*pb.FileVersion{{
		Version: cur.Version, Size: cur.Size, AtMs: pgval.Ms(cur.UpdatedAt),
		By: &pb.FileBy{Kind: cur.Actor, ThreadId: cur.ThreadID, ThreadTitle: tt.of(ctx, cur.ThreadID)},
	}}}
	vs, _ := s.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: req.Project, Path: req.Path})
	for _, v := range vs {
		out.Versions = append(out.Versions, &pb.FileVersion{
			Version: v.Version, Size: v.Size, AtMs: pgval.Ms(v.UpdatedAt),
			By: &pb.FileBy{Kind: v.Actor, ThreadId: v.ThreadID, ThreadTitle: tt.of(ctx, v.ThreadID)},
		})
	}
	return out, nil
}

// under returns the stored files at p, or under p/ when p is a folder.
func (s *Service) under(ctx context.Context, project, p string) []store.ProjectFile {
	stored, _ := s.q.ListFiles(ctx, project)
	var out []store.ProjectFile
	for _, f := range stored {
		if f.Path == p || strings.HasPrefix(f.Path, p+"/") {
			out = append(out, f)
		}
	}
	return out
}

func (s *Service) entryAt(ctx context.Context, project, p string) *pb.FileEntry {
	if f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p}); err == nil {
		return s.fileEntry(ctx, f, &titles{s: s})
	}
	return &pb.FileEntry{Path: p, Name: path.Base(p), Kind: "dir", ChildCount: int32(len(s.under(ctx, project, p)))}
}

func (s *Service) renameFile(ctx context.Context, project, from, to, change string) error {
	var moved []byte
	if cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: from}); err == nil && inGit(cur.Blob) {
		if moved, err = s.bytesOf(ctx, cur); err != nil {
			return err
		}
	}
	f, err := s.q.RenameFile(ctx, store.RenameFileParams{ProjectID: project, Path: from, ToPath: to})
	if err != nil {
		return err
	}
	if moved != nil {
		_ = s.git.Write(ctx, project, GitFolder+to, moved, "Move "+from+" to "+to)
		_ = s.git.Delete(ctx, project, GitFolder+from, "Move "+from+" to "+to)
	}
	_ = s.q.MoveFileVersions(ctx, store.MoveFileVersionsParams{ProjectID: project, Path: from, ToPath: to})
	s.fileChanged(ctx, f, change, from)
	return nil
}

func (s *Service) Move(ctx context.Context, req *pb.FileMove) (*pb.FileEntry, error) {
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

func (s *Service) Delete(ctx context.Context, req *pb.FileDelete) error {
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
func (s *Service) freeName(ctx context.Context, project, p string) string {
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

func (s *Service) Restore(ctx context.Context, req *pb.FileRestore) (*pb.FileEntry, error) {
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
		to := orig + strings.TrimPrefix(f.Path, p)
		if err := s.renameFile(ctx, req.Project, f.Path, to, "restored"); err != nil {
			return nil, err
		}
		if back, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: to}); err == nil {
			s.toGit(ctx, back)
		}
	}
	return s.entryAt(ctx, req.Project, orig), nil
}

func (s *Service) ConflictResolve(ctx context.Context, req *pb.ConflictResolve) (*pb.FileEntry, error) {
	cp, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: req.CopyPath})
	if err != nil || cp.ConflictOf == "" {
		return nil, wire.Errf("not_found", "no such conflict copy")
	}
	switch req.Keep {
	case "original":
	case "copy":
		b, err := s.bytesOf(ctx, cp)
		if err != nil {
			return nil, err
		}
		if _, _, err := s.putFile(ctx, req.Project, cp.ConflictOf, -1, bytes.NewReader(b), "human", "", "you"); err != nil {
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
func (s *Service) Refs(ctx context.Context, project string, atts []*pb.ChatAttachment) ([]*pb.FileRef, error) {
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
		ref, err := s.Ref(ctx, project, p)
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, nil
}

func (s *Service) Ref(ctx context.Context, project, p string) (*pb.FileRef, error) {
	p, err := cleanFilePath(p, false)
	if err != nil {
		return nil, err
	}
	if generatedPath(p) {
		return &pb.FileRef{Path: p, Mime: Mime(p)}, nil
	}
	f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	if err != nil {
		return nil, bad("no file %s in the project", p)
	}
	return &pb.FileRef{Path: f.Path, Size: f.Size, Mime: Mime(f.Path)}, nil
}

func RefPaths(refs []*pb.FileRef) string {
	var ps []string
	for _, r := range refs {
		ps = append(ps, r.Path)
	}
	return strings.Join(ps, ", ")
}

// filesUpkeep drops earlier versions past 10 or 30 days, and files deleted more than 30 days ago.
func (s *Service) Upkeep(ctx context.Context) {
	if vs, err := s.q.OldFileVersions(ctx); err == nil {
		for _, v := range vs {
			s.dropBytes(v.Blob)
			_ = s.q.DropFileVersion(ctx, store.DropFileVersionParams{ProjectID: v.ProjectID, Path: v.Path, Version: v.Version})
		}
	}
	if fs, err := s.q.OldTrash(ctx); err == nil {
		for _, f := range fs {
			s.dropFile(ctx, f)
		}
	}
}
