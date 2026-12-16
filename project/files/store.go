package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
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
func (s *Service) generatedFiles(ctx context.Context, project string, _ *store.Thread, stored []store.ProjectFile) map[string][]byte {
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
		if e.Status != "active" {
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
		"Search it with rg or grep. What a thread changes here, or offers from its worktree with file_propose, is a proposal: the " +
		"coordinator accepts or rejects it, and until then only that thread sees it. A project with a repository keeps text files " +
		"under .zeus/files/ on its integration branch.\n\n" +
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

// listFiles is the folder as one reader sees it: stored files and the rendered ones, and a thread's own open
// proposals over them.
func (s *Service) listFiles(ctx context.Context, project string, t *store.Thread) ([]fileRef, map[string][]byte, error) {
	stored, err := s.q.ListFiles(ctx, project)
	if err != nil {
		return nil, nil, err
	}
	gen := s.generatedFiles(ctx, project, t, stored)
	var out []fileRef
	for p, b := range gen {
		out = append(out, fileRef{Path: p, Sha256: shaHex(b), Size: int64(len(b)), ReadOnly: true})
	}
	var props map[string]store.FileProposal
	if t != nil {
		props = s.threadProposals(ctx, project, t.ID)
	}
	for _, f := range stored {
		if _, ok := props[f.Path]; ok {
			continue
		}
		out = append(out, fileRef{Path: f.Path, Sha256: f.Sha256, Size: f.Size, Version: f.Version, By: f.Actor, Updated: f.UpdatedAt.Time.UTC().Format(time.RFC3339)})
	}
	for _, fp := range props {
		if !fp.Deleted {
			out = append(out, proposedRef(fp))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, gen, nil
}

// readFile writes one file of the folder to w.
func (s *Service) readFile(ctx context.Context, project string, t *store.Thread, p string, w io.Writer) error {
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
	if t != nil {
		if fp, err := s.q.OpenFileProposal(ctx, store.OpenFileProposalParams{ProjectID: project, ThreadID: t.ID, Path: p}); err == nil {
			if fp.Deleted {
				return wire.Errf("not_found", "no such file")
			}
			if inStaging(fp.Blob) {
				return wire.Errf("not_found", "%s waits in the staging folder of the computer that made it", p)
			}
			return s.blobs.Get(project, fp.Blob, w)
		}
	}
	f, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	if err != nil {
		return wire.Errf("not_found", "no such file")
	}
	b, err := s.bytesOf(ctx, f)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// putFile stores a new version of p. base is the version the writer saw (0: it did not have the file; -1: no
// check). On a conflict the content lands at a conflict copy beside it, and that path is returned.
func (s *Service) putFile(ctx context.Context, project, p string, base int32, body io.Reader, actor, thread, who string) (store.ProjectFile, bool, error) {
	return s.writeFile(ctx, project, p, base, false, body, actor, thread, who)
}

// writeFile is putFile; exact checks base in a project with a repository too, and is errStale instead of a conflict
// copy, before any byte is placed: an accepted proposal lands only on the version it was made from.
func (s *Service) writeFile(ctx context.Context, project, p string, base int32, exact bool, body io.Reader, actor, thread, who string) (store.ProjectFile, bool, error) {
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
	raw, err := io.ReadAll(io.LimitReader(body, fileMax+1))
	if err != nil {
		return store.ProjectFile{}, false, err
	}
	if len(raw) > fileMax {
		return store.ProjectFile{}, false, wire.Errf("too_big", "a file is at most %s", sizeWord(fileMax))
	}
	repo := s.hasRepository(ctx, project)
	if repo && !exact {
		// Git is where a project with a repository merges: the last write wins, with no conflict copy.
		base = -1
	}
	if exact && !s.onBase(ctx, project, p, base, shaHex(raw)) {
		return store.ProjectFile{}, false, errStale
	}
	toGit := ForGit(raw) && repo
	toAsset := !toGit && repo && s.assets != nil
	id := gitID(raw)
	switch {
	case toAsset:
		// The object first, as a sealed blob is: the row names bytes that are there.
		id = assetBlob + shaHex(raw)
		if err := s.assets.Put(ctx, project, p, bytes.NewReader(raw), int64(len(raw)), Mime(p)); err != nil {
			return store.ProjectFile{}, false, err
		}
	case !toGit:
		id = ids.New("pf")
		if _, err := s.blobs.Put(project, id, bytes.NewReader(raw), fileMax); err != nil {
			return store.ProjectFile{}, false, err
		}
	}
	sum, n := shaHex(raw), int64(len(raw))
	drop := func() { s.dropBytes(id) }
	// commit puts the bytes in git or the bucket folder once the row says they are there.
	commit := func(f store.ProjectFile, verb string) {
		var err error
		switch {
		case toGit:
			err = s.git.Write(ctx, project, GitFolder+f.Path, raw, verb+" "+f.Path)
		case toAsset:
			err = s.writeRef(ctx, project, f.Path, sum, n, verb)
		}
		if err != nil {
			s.host.Audit(ctx, actor, "file.git_failed", map[string]any{"path": f.Path, "error": err.Error()})
		}
	}
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	switch {
	case err == nil && cur.Sha256 == sum:
		drop()
		return cur, false, nil
	case err == nil && (base < 0 || base == cur.Version):
		f, err := s.q.UpdateFile(ctx, store.UpdateFileParams{ProjectID: project, Path: p, Version: cur.Version, Blob: id, Sha256: sum, Size: n, Actor: actor, ThreadID: thread})
		if err == nil {
			commit(f, "Update")
			switch {
			case inGit(cur.Blob):
				// Git keeps the version it replaces; a file that left git for the bucket leaves the branch too.
				if !toGit {
					_ = s.git.Delete(ctx, project, GitFolder+p, "Move "+p+" to the bucket")
				}
			case inAssets(cur.Blob):
				if !toAsset {
					s.dropAsset(ctx, project, p, "Move "+p+" to git")
				}
			case repo:
				// Git keeps the history of a project with a repository; the sealed bytes before it are not kept.
				s.dropBytes(cur.Blob)
			default:
				// The version it replaces stays (FileVersions), until upkeep drops it.
				_ = s.q.KeepFileVersion(ctx, store.KeepFileVersionParams{
					ProjectID: project, Path: p, Version: cur.Version, Blob: cur.Blob, Sha256: cur.Sha256,
					Size: cur.Size, Actor: cur.Actor, ThreadID: cur.ThreadID, UpdatedAt: cur.UpdatedAt,
				})
			}
			s.fileChanged(ctx, f, "updated", "")
			return f, false, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			drop()
			return f, false, err
		}
		// Someone wrote it in between: fall through to a conflict copy.
	case errors.Is(err, pgx.ErrNoRows) && exact && base > 0:
	case errors.Is(err, pgx.ErrNoRows):
		f, err := s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: project, Path: p, Blob: id, Sha256: sum, Size: n, Actor: actor, ThreadID: thread})
		if err == nil {
			commit(f, "Add")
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
	if exact {
		drop()
		return store.ProjectFile{}, false, errStale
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
			commit(f, "Add")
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

// onBase says p is still at version base (0: no file), or already holds these bytes.
func (s *Service) onBase(ctx context.Context, project, p string, base int32, sum string) bool {
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: project, Path: p})
	if err != nil {
		return base == 0 && errors.Is(err, pgx.ErrNoRows)
	}
	return cur.Version == base || cur.Sha256 == sum
}

// trashFile moves p under .trash/, replacing an older deleted copy. base as in putFile.
func (s *Service) trashFile(ctx context.Context, project, p string, base int32) error {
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
	if s.hasRepository(ctx, project) {
		// Git's history is a project's Recently Deleted when it has a repository.
		switch {
		case inGit(cur.Blob):
			_ = s.git.Delete(ctx, project, GitFolder+p, "Delete "+p)
		case inAssets(cur.Blob):
			if s.assets != nil {
				s.dropAsset(ctx, project, p, "Delete "+p)
			}
		}
		s.dropFile(ctx, cur)
		s.fileChanged(ctx, cur, "deleted", p)
		return nil
	}
	if inGit(cur.Blob) {
		// Recently Deleted is the bucket's: the bytes go there for its 30 days, and the file leaves the branch.
		b, err := s.bytesOf(ctx, cur)
		if err != nil {
			return err
		}
		id := ids.New("pf")
		if _, err := s.blobs.Put(project, id, bytes.NewReader(b), fileMax); err != nil {
			return err
		}
		if err := s.q.MoveFileBytes(ctx, store.MoveFileBytesParams{ProjectID: project, Path: p, Blob: cur.Blob, ToBlob: id}); err != nil {
			s.dropBytes(id)
			return err
		}
		_ = s.git.Delete(ctx, project, GitFolder+p, "Delete "+p)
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
func (s *Service) dropFile(ctx context.Context, f store.ProjectFile) {
	if vs, err := s.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: f.ProjectID, Path: f.Path}); err == nil {
		for _, v := range vs {
			s.dropBytes(v.Blob)
			_ = s.q.DropFileVersion(ctx, store.DropFileVersionParams{ProjectID: f.ProjectID, Path: f.Path, Version: v.Version})
		}
	}
	_ = s.q.DeleteFileRow(ctx, store.DeleteFileRowParams{ProjectID: f.ProjectID, Path: f.Path})
	s.dropBytes(f.Blob)
}
