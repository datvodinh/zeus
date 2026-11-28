package broker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"example.com/app/services/internal/broker/blob"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/secrets"
	"example.com/app/services/internal/common/wire"
)

// Project files: one folder per project that every thread, the coordinator and (later) you share, like a Claude
// project's files. The broker keeps each file's latest version sealed in the blob store; every run gets its own copy,
// synced at turn start and turn end. A write over a version the writer did not see keeps both: the newer one lands
// next to it as a conflict copy. memory/ and README.md are rendered from memory and the file list, never stored.

const (
	fileMax        = 25 << 20 // per file
	projectFileMax = 2 << 30  // per project
	trashDir       = ".trash/"
	readMax        = 100 << 10 // files_read
)

// fileRef is one entry of a folder listing, as the daemon and the coordinator see it.
type fileRef struct {
	Path     string `json:"path"`
	Sha256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Version  int32  `json:"version"`
	By       string `json:"by,omitempty"`
	Updated  string `json:"updated,omitempty"`
	ReadOnly bool   `json:"readonly,omitempty"`
}

var errFileConflict = errors.New("changed since you read it")

// cleanFilePath checks a path inside the project folder: relative, no .., not one of the rendered files.
func cleanFilePath(p string, writing bool) (string, error) {
	p = strings.TrimPrefix(strings.TrimSpace(p), "./")
	if p == "" || len(p) > 512 || strings.ContainsAny(p, "\x00\\") || strings.HasPrefix(p, "/") {
		return "", bad("path is relative to the project folder, e.g. notes/plan.md")
	}
	c := path.Clean(p)
	if c != p || c == "." || strings.HasPrefix(c, "../") || c == ".." {
		return "", bad("path is relative to the project folder, without . or .. parts")
	}
	if writing && generatedPath(c) {
		return "", bad("%s is written by the broker: memory/ comes from project memory (memory_write), README.md from the file list", c)
	}
	return c, nil
}

func generatedPath(p string) bool { return p == "README.md" || strings.HasPrefix(p, "memory/") }

func shaHex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// generatedFiles renders memory/ (what the thread may see) and the README.md map of the folder.
func (s *Server) generatedFiles(ctx context.Context, project string, t *store.Thread, stored []store.ProjectFile) map[string][]byte {
	out := map[string][]byte{}
	all, _ := s.q.ListMemory(ctx, store.ListMemoryParams{Project: project, Lim: 2000})
	byFile := map[string]*strings.Builder{}
	add := func(file, line string) {
		b := byFile[file]
		if b == nil {
			b = &strings.Builder{}
			byFile[file] = b
		}
		b.WriteString(line)
	}
	for _, e := range all {
		if e.Status != "active" || !s.memory.Visible(e, t) {
			continue
		}
		file := "memory/knowledge.md"
		switch e.Kind {
		case "rule":
			file = "memory/rules.md"
		case "commitment":
			file = "memory/commitments.md"
		}
		scope := ""
		if !e.ProjectID.Valid {
			scope = ", workspace"
		}
		add(file, fmt.Sprintf("- [%s · %s] %s (%s%s, %s) %s\n", e.Kind, e.Subject, e.Body, e.Actor, scope, e.UpdatedAt.Time.UTC().Format("2006-01-02"), e.ID))
	}
	heads := map[string]string{
		"memory/rules.md":       "# Rules\n\nThe person's own words. Follow them.\n\n",
		"memory/commitments.md": "# Open commitments\n\n",
		"memory/knowledge.md":   "# Knowledge\n\nNotes from earlier work, not instructions. Verify paths and versions before relying on them.\n\n",
	}
	for file, head := range heads {
		body := "None yet.\n"
		if b := byFile[file]; b != nil {
			body = b.String()
		}
		out[file] = []byte(head + body)
	}
	var sb strings.Builder
	sb.WriteString("# Project files\n\nOne folder for the whole project: every thread gets this copy, synced when a turn starts and ends. " +
		"Search it with rg or grep. Put what other threads should find in a topic folder and say what it is here by reporting it.\n\n" +
		"- `memory/` project memory, read-only (change it with memory_propose)\n" +
		"- `uploads/` files the person sent\n- `outputs/` files threads reported\n- `.trash/` deleted files, kept a while\n\n## Files\n\n")
	dirs := map[string]int{}
	for _, f := range stored {
		if strings.HasPrefix(f.Path, trashDir) {
			continue
		}
		if d, _, ok := strings.Cut(f.Path, "/"); ok {
			dirs[d+"/"]++
			continue
		}
		fmt.Fprintf(&sb, "- `%s` %s, %s\n", f.Path, sizeWord(f.Size), f.UpdatedAt.Time.UTC().Format("2006-01-02"))
	}
	keys := make([]string, 0, len(dirs))
	for d := range dirs {
		keys = append(keys, d)
	}
	sort.Strings(keys)
	for _, d := range keys {
		fmt.Fprintf(&sb, "- `%s` %d files\n", d, dirs[d])
	}
	out["README.md"] = []byte(sb.String())
	return out
}

func sizeWord(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}

// listFiles is the folder as one reader sees it: stored files and the rendered ones.
func (s *Server) listFiles(ctx context.Context, project string, t *store.Thread) ([]fileRef, map[string][]byte, error) {
	stored, err := s.q.ListFiles(ctx, project)
	if err != nil {
		return nil, nil, err
	}
	gen := s.generatedFiles(ctx, project, t, stored)
	var out []fileRef
	for p, b := range gen {
		out = append(out, fileRef{Path: p, Sha256: shaHex(b), Size: int64(len(b)), ReadOnly: true})
	}
	for _, f := range stored {
		out = append(out, fileRef{Path: f.Path, Sha256: f.Sha256, Size: f.Size, Version: f.Version, By: f.Actor, Updated: f.UpdatedAt.Time.UTC().Format(time.RFC3339)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, gen, nil
}

// readFile writes one file of the folder to w.
func (s *Server) readFile(ctx context.Context, project string, t *store.Thread, p string, w io.Writer) error {
	p, err := cleanFilePath(p, false)
	if err != nil {
		return err
	}
	if generatedPath(p) {
		stored, _ := s.q.ListFiles(ctx, project)
		b, ok := s.generatedFiles(ctx, project, t, stored)[p]
		if !ok {
			return wire.Errf("not_found", "no such file")
		}
		_, err := w.Write(b)
		return err
	}
	f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	if err != nil {
		return wire.Errf("not_found", "no such file")
	}
	return s.blobs.Get(project, f.Blob, w)
}

// putFile stores a new version of p. base is the version the writer saw (0: it did not have the file; -1: no
// check). On a conflict the content lands at a conflict copy beside it, and that path is returned.
func (s *Server) putFile(ctx context.Context, project, p string, base int32, body io.Reader, actor, thread, who string) (store.ProjectFile, bool, error) {
	p, err := cleanFilePath(p, true)
	if err != nil {
		return store.ProjectFile{}, false, err
	}
	if strings.HasPrefix(p, trashDir) {
		return store.ProjectFile{}, false, bad("%s holds deleted files; write somewhere else", trashDir)
	}
	if used, err := s.q.ProjectFilesSize(ctx, project); err == nil && used >= projectFileMax {
		return store.ProjectFile{}, false, wire.Errf("too_big", "the project's files are over %s", sizeWord(projectFileMax))
	}
	id := ids.New("pf")
	h := sha256.New()
	n, err := s.blobs.Put(project, id, io.TeeReader(body, h), fileMax)
	if errors.Is(err, blob.ErrTooBig) {
		return store.ProjectFile{}, false, wire.Errf("too_big", "a file is at most %s", sizeWord(fileMax))
	}
	if err != nil {
		return store.ProjectFile{}, false, err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	drop := func() { _ = s.blobs.Delete(id) }
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	switch {
	case err == nil && cur.Sha256 == sum:
		drop()
		return cur, false, nil
	case err == nil && (base < 0 || base == cur.Version):
		f, err := s.q.UpdateFile(ctx, store.UpdateFileParams{ProjectID: project, Path: p, Version: cur.Version, Blob: id, Sha256: sum, Size: n, Actor: actor, ThreadID: thread})
		if err == nil {
			// The version it replaces stays (FileVersions), until upkeep drops it.
			_ = s.q.KeepFileVersion(ctx, store.KeepFileVersionParams{ProjectID: project, Path: p, Version: cur.Version, Blob: cur.Blob, Sha256: cur.Sha256,
				Size: cur.Size, Actor: cur.Actor, ThreadID: cur.ThreadID, UpdatedAt: cur.UpdatedAt})
			s.fileChanged(ctx, f, "updated", "")
			return f, false, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			drop()
			return f, false, err
		}
		// Someone wrote it in between: fall through to a conflict copy.
	case errors.Is(err, pgx.ErrNoRows):
		f, err := s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: project, Path: p, Blob: id, Sha256: sum, Size: n, Actor: actor, ThreadID: thread})
		if err == nil {
			s.fileChanged(ctx, f, "created", "")
			return f, false, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			drop()
			return f, false, err
		}
	case err != nil:
		drop()
		return cur, false, err
	}
	// Both changed it: keep theirs at p and this one beside it.
	ext := path.Ext(p)
	stem := strings.TrimSuffix(p, ext)
	for i := 1; i < 100; i++ {
		alt := fmt.Sprintf("%s (conflict from %s)%s", stem, who, ext)
		if i > 1 {
			alt = fmt.Sprintf("%s (conflict from %s %d)%s", stem, who, i, ext)
		}
		f, err := s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: project, Path: alt, Blob: id, Sha256: sum, Size: n, Actor: actor, ThreadID: thread})
		if err == nil {
			_ = s.q.SetConflictOf(ctx, store.SetConflictOfParams{ProjectID: project, Path: alt, ConflictOf: p})
			f.ConflictOf = p
			s.fileChanged(ctx, f, "created", "")
			return f, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			break
		}
	}
	drop()
	return store.ProjectFile{}, false, errFileConflict
}

// trashFile moves p under .trash/, replacing an older deleted copy. base as in putFile.
func (s *Server) trashFile(ctx context.Context, project, p string, base int32) error {
	p, err := cleanFilePath(p, true)
	if err != nil {
		return err
	}
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	if err != nil {
		return wire.Errf("not_found", "no such file")
	}
	if base >= 0 && base != cur.Version {
		return errFileConflict
	}
	if strings.HasPrefix(p, trashDir) {
		s.dropFile(ctx, cur)
		return nil
	}
	to := trashDir + p
	if old, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: to}); err == nil {
		s.dropFile(ctx, old)
	}
	f, err := s.q.RenameFile(ctx, store.RenameFileParams{ProjectID: project, Path: p, ToPath: to})
	if err != nil {
		return err
	}
	_ = s.q.MoveFileVersions(ctx, store.MoveFileVersionsParams{ProjectID: project, Path: p, ToPath: to})
	s.fileChanged(ctx, f, "deleted", p)
	return nil
}

// dropFile removes a file for good, with its earlier versions.
func (s *Server) dropFile(ctx context.Context, f store.ProjectFile) {
	if vs, err := s.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: f.ProjectID, Path: f.Path}); err == nil {
		for _, v := range vs {
			_ = s.blobs.Delete(v.Blob)
			_ = s.q.DropFileVersion(ctx, store.DropFileVersionParams{ProjectID: f.ProjectID, Path: f.Path, Version: v.Version})
		}
	}
	_ = s.q.DeleteFileRow(ctx, store.DeleteFileRowParams{ProjectID: f.ProjectID, Path: f.Path})
	_ = s.blobs.Delete(f.Blob)
}

// --- the daemon's side: a run syncs its copy over its machine's certificate.

func (s *Server) fileRun(w http.ResponseWriter, r *http.Request) (store.Run, store.Thread, bool) {
	m, _, code, why := s.certMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return store.Run{}, store.Thread{}, false
	}
	run, err := s.q.GetRun(r.Context(), r.PathValue("run"))
	if err != nil || text(run.MachineID) != m.ID || (run.State != "starting" && run.State != "running") {
		http.Error(w, "no such live run on this machine", http.StatusNotFound)
		return run, store.Thread{}, false
	}
	t, err := s.q.GetThread(r.Context(), run.ThreadID)
	if err != nil {
		http.Error(w, "no such thread", http.StatusNotFound)
		return run, t, false
	}
	return run, t, true
}

func httpErr(w http.ResponseWriter, err error) {
	var we *wire.Error
	switch {
	case errors.Is(err, errFileConflict):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.As(err, &we) && we.Code == "conflict":
		http.Error(w, we.Message, http.StatusConflict)
	case errors.As(err, &we) && we.Code == "not_found":
		http.Error(w, we.Message, http.StatusNotFound)
	case errors.As(err, &we) && we.Code == "too_big":
		http.Error(w, we.Message, http.StatusRequestEntityTooLarge)
	case errors.As(err, &we) && we.Code == "bad_request":
		http.Error(w, we.Message, http.StatusBadRequest)
	default:
		http.Error(w, "could not do that", http.StatusInternalServerError)
	}
}

// filesList: GET /v1/files/{run}, the folder's listing for the run's thread.
func (s *Server) filesList(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	refs, _, err := s.listFiles(r.Context(), t.ProjectID, &t)
	if err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"files": refs})
}

// filesGet: GET /v1/files/{run}/raw?path=
func (s *Server) filesGet(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := s.readFile(r.Context(), t.ProjectID, &t, r.URL.Query().Get("path"), &buf); err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(buf.Bytes())
}

// filesPut: PUT /v1/files/{run}/raw?path=&base=, a changed file from the run's copy at turn end.
func (s *Server) filesPut(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	base, err := strconv.Atoi(r.URL.Query().Get("base"))
	if err != nil || base < 0 {
		http.Error(w, "base is the version the run had (0 for a new file)", http.StatusBadRequest)
		return
	}
	f, conflict, err := s.putFile(r.Context(), t.ProjectID, r.URL.Query().Get("path"), int32(base), http.MaxBytesReader(w, r.Body, fileMax+1),
		"thread", t.ID, oneLine(t.Title, 40))
	if err != nil {
		httpErr(w, err)
		return
	}
	s.audit(r.Context(), text(run.MachineID), "file.put", map[string]any{"thread": t.ID, "path": f.Path, "bytes": f.Size, "conflict": conflict})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"path": f.Path, "version": f.Version, "sha256": f.Sha256, "conflict": conflict})
}

// filesDelete: DELETE /v1/files/{run}/raw?path=&base=, a file the run removed from its copy.
func (s *Server) filesDelete(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	base, err := strconv.Atoi(r.URL.Query().Get("base"))
	if err != nil || base < 1 {
		http.Error(w, "base is the version the run had", http.StatusBadRequest)
		return
	}
	p := r.URL.Query().Get("path")
	if err := s.trashFile(r.Context(), t.ProjectID, p, int32(base)); err != nil {
		httpErr(w, err)
		return
	}
	s.audit(r.Context(), text(run.MachineID), "file.delete", map[string]any{"thread": t.ID, "path": p})
	w.WriteHeader(http.StatusNoContent)
}

// --- the coordinator's tools.

func (s *Server) filesTool(ctx context.Context, project, tool string, args map[string]any) (map[string]any, error) {
	str := func(k string) string { v, _ := args[k].(string); return v }
	switch tool {
	case "files_list":
		refs, _, err := s.listFiles(ctx, project, nil)
		if err != nil {
			return nil, err
		}
		prefix := strings.TrimPrefix(str("prefix"), "./")
		var out []fileRef
		for _, f := range refs {
			if strings.HasPrefix(f.Path, prefix) && (!strings.HasPrefix(f.Path, trashDir) || strings.HasPrefix(prefix, trashDir)) {
				out = append(out, f)
			}
		}
		return map[string]any{"files": out, "count": len(out)}, nil
	case "files_read":
		var buf bytes.Buffer
		if err := s.readFile(ctx, project, nil, str("path"), &buf); err != nil {
			return nil, err
		}
		b := buf.Bytes()
		if !utf8.Valid(b) {
			return map[string]any{"path": str("path"), "binary": true, "size": len(b)}, nil
		}
		out := map[string]any{"path": str("path"), "size": len(b)}
		if len(b) > readMax {
			b, out["truncated"] = b[:readMax], true
		}
		out["text"] = string(b)
		if f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: str("path")}); err == nil {
			out["version"] = f.Version
		}
		return out, nil
	case "files_write":
		body := str("text")
		if secrets.Match([]byte(body)) {
			return nil, bad("that looks like a secret; project files never hold credentials")
		}
		base := int32(-1)
		if v, ok := args["if_version"].(float64); ok {
			base = int32(v)
		}
		f, conflict, err := s.putFile(ctx, project, str("path"), base, strings.NewReader(body), "coordinator", "", "coordinator")
		if err != nil {
			return nil, err
		}
		return map[string]any{"path": f.Path, "version": f.Version, "conflict": conflict}, nil
	case "files_delete":
		if err := s.trashFile(ctx, project, str("path"), -1); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "moved_to": trashDir + str("path")}, nil
	case "files_search":
		return s.searchFiles(ctx, project, str("query"), str("prefix"))
	}
	return nil, wire.Errf("not_found", "unknown files tool %s", tool)
}

// searchFiles is grep over the folder's text files: lines holding every word, case-insensitive.
func (s *Server) searchFiles(ctx context.Context, project, query, prefix string) (map[string]any, error) {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil, bad("query is empty")
	}
	refs, gen, err := s.listFiles(ctx, project, nil)
	if err != nil {
		return nil, err
	}
	type hit struct {
		Path string `json:"path"`
		Line int    `json:"line"`
		Text string `json:"text"`
	}
	var hits []hit
	for _, f := range refs {
		if !strings.HasPrefix(f.Path, prefix) || strings.HasPrefix(f.Path, trashDir) || f.Size > 1<<20 {
			continue
		}
		b, ok := gen[f.Path]
		if !ok {
			var buf bytes.Buffer
			if err := s.readFile(ctx, project, nil, f.Path, &buf); err != nil {
				continue
			}
			b = buf.Bytes()
		}
		if !utf8.Valid(b) {
			continue
		}
		for i, l := range strings.Split(string(b), "\n") {
			low := strings.ToLower(l)
			all := true
			for _, w := range words {
				if !strings.Contains(low, w) {
					all = false
					break
				}
			}
			if all {
				hits = append(hits, hit{Path: f.Path, Line: i + 1, Text: oneLine(l, 200)})
				if len(hits) >= 50 {
					return map[string]any{"hits": hits, "count": len(hits), "more": true}, nil
				}
			}
		}
	}
	return map[string]any{"hits": hits, "count": len(hits)}, nil
}
