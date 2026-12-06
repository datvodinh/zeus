package memory

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/secrets"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/project/state"
)

// Memory is files in the project's repository (ADR 0009, D6): one entry a file, .zeus/memory/<kind>/<slug>.md, YAML
// front matter and the text. The entries in the records are their index (D11): the mirror writes an entry's file
// when the entry changes, and the reconcile reads the files back, so one a thread or a person changed in git is what
// the brief and search say. Superseding is git history: an entry that is no longer active has no file.

// Folder is where memory files live.
var Folder = state.File("memory/")

// readBackEvery is how often the upkeep tick reads a project's files back; a brief or a search always does.
const readBackEvery = 2 * time.Minute

type syncs struct {
	mu sync.Mutex
	// read is when each project's files were last read back.
	read map[string]time.Time
	// one is each project's lock: one sync at a time a project, so a file is indexed once.
	one map[string]*sync.Mutex
}

// slug is a file name from a subject: lower case words and dashes, then the tail of the entry's id, so two entries
// on one subject are two files.
func slug(subject, id string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(subject) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 48 {
		s = strings.Trim(s[:48], "-")
	}
	tail := id
	if len(tail) > 6 {
		tail = tail[len(tail)-6:]
	}
	if s == "" {
		return tail
	}
	return s + "-" + tail
}

// filePath is where an entry's file is.
func filePath(e store.MemoryEntry) string {
	return Folder + e.Kind + "/" + slug(e.Subject, e.ID) + ".md"
}

// render is an entry's file.
func render(e store.MemoryEntry) []byte {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\nkind: %s\nsubject: %s\n", e.ID, e.Kind, strconv.Quote(e.Subject))
	if e.Pinned {
		b.WriteString("pinned: true\n")
	}
	if e.Env != "" {
		fmt.Fprintf(&b, "env: %s\n", e.Env)
	}
	if e.ExpiresAt.Valid {
		fmt.Fprintf(&b, "expires: %s\n", e.ExpiresAt.Time.UTC().Format(time.RFC3339))
	}
	if e.DueAt.Valid {
		fmt.Fprintf(&b, "due: %s\n", e.DueAt.Time.UTC().Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "by: %s\n", e.Actor)
	if e.ThreadID != "" {
		fmt.Fprintf(&b, "thread: %s\n", e.ThreadID)
	}
	if e.Cite != "" {
		fmt.Fprintf(&b, "cite: %s\n", strconv.Quote(e.Cite))
	}
	b.WriteString("---\n\n")
	b.WriteString(strings.TrimSpace(e.Body) + "\n")
	return []byte(b.String())
}

// parsed is a memory file as read: its front matter and text.
type parsed struct {
	id, kind, subject, env, text string
	pinned                       bool
	expires, due                 pgtype.Timestamptz
}

// parse reads a memory file. The kind is its folder; a file without front matter is all text, its subject its name.
func parse(p string, body []byte) (parsed, error) {
	out := parsed{kind: path.Base(path.Dir(p)), subject: strings.TrimSuffix(path.Base(p), ".md")}
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	if rest, ok := strings.CutPrefix(text, "---\n"); ok {
		head, after, found := strings.Cut(rest, "\n---\n")
		if !found {
			return out, errors.New("front matter has no closing ---")
		}
		for line := range strings.SplitSeq(head, "\n") {
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			v = strings.TrimSpace(v)
			if u, err := strconv.Unquote(v); err == nil {
				v = u
			}
			switch strings.TrimSpace(k) {
			case "id":
				out.id = v
			case "subject":
				out.subject = v
			case "pinned":
				out.pinned = v == "true"
			case "env":
				out.env = v
			case "expires", "due":
				t, err := time.Parse(time.RFC3339, v)
				if err != nil {
					return out, fmt.Errorf("%s: %w", k, err)
				}
				ts := pgtype.Timestamptz{Time: t, Valid: true}
				if k == "due" {
					out.due = ts
				} else {
					out.expires = ts
				}
			}
		}
		text = after
	}
	out.text = strings.TrimSpace(text)
	if !slices.Contains(memoryKinds, out.kind) {
		return out, fmt.Errorf("%s is not a kind of memory", out.kind)
	}
	if out.text == "" || secrets.Match([]byte(out.text)) {
		return out, errors.New("empty, or holds what looks like a secret")
	}
	return out, nil
}

// Files runs the mirror and the reconcile for every project with a repository, after moving workspace memory into
// each project. The upkeep tick calls it.
func (s *Service) Files(ctx context.Context) {
	if n, err := s.q.CopyWorkspaceMemory(ctx); err == nil && n > 0 {
		_ = s.q.RetireWorkspaceMemory(ctx)
	}
	ps, err := s.q.MemoryProjects(ctx)
	if err != nil {
		return
	}
	for _, p := range ps {
		s.syncAt(ctx, p, false)
	}
}

// Sync brings a project's memory index and files together before a brief or a search, so they say what the
// integration branch says now.
func (s *Service) Sync(ctx context.Context, project string) { s.syncAt(ctx, project, true) }

// syncAt writes what changed in the index to files, then reads the files back when now is set or they were last
// read readBackEvery ago.
func (s *Service) syncAt(ctx context.Context, project string, now bool) {
	if s.files == nil {
		return
	}
	s.syncs.mu.Lock()
	if s.syncs.one == nil {
		s.syncs.one, s.syncs.read = map[string]*sync.Mutex{}, map[string]time.Time{}
	}
	due := now || time.Since(s.syncs.read[project]) >= readBackEvery
	if due {
		s.syncs.read[project] = time.Now()
	}
	one := s.syncs.one[project]
	if one == nil {
		one = &sync.Mutex{}
		s.syncs.one[project] = one
	}
	s.syncs.mu.Unlock()
	one.Lock()
	defer one.Unlock()
	s.mirror(ctx, project)
	if !due {
		return
	}
	if err := s.reconcile(ctx, project); err != nil && !errors.Is(err, state.ErrNoRepository) {
		s.logger().Info("memory files not read; the index stays as it is", "project", project, "err", err)
	}
}

func (s *Service) logger() *slog.Logger {
	if s.slog != nil {
		return s.slog
	}
	return slog.Default()
}

// mirror writes the file of every active entry whose file is not what it says, and removes the files of entries
// that are no longer active. Its first pass is the export of a project's memory to files.
func (s *Service) mirror(ctx context.Context, project string) {
	es, err := s.q.ProjectMemory(ctx, pgval.PText(project))
	if err != nil {
		return
	}
	now := time.Now()
	for _, e := range es {
		live := e.Status == "active" && (!e.ExpiresAt.Valid || e.ExpiresAt.Time.After(now))
		want := ""
		if live {
			want = filePath(e)
		}
		if e.Path != "" && e.Path != want {
			if err := s.files.Delete(ctx, project, e.Path, "Memory: "+e.Subject+" is "+memoryGone(e)); err != nil {
				return
			}
			_ = s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: e.ID})
		}
		if !live {
			continue
		}
		body := render(e)
		if sha := state.BlobSHA(body); e.Path != want || sha != e.Mirrored {
			if err := s.files.Write(ctx, project, want, body, "Memory: "+e.Subject); err != nil {
				s.logger().Info("memory file not written", "entry", e.ID, "err", err)
				return
			}
			_ = s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: e.ID, Path: want, Mirrored: sha})
		}
	}
}

func memoryGone(e store.MemoryEntry) string {
	if e.Status == "active" {
		return "moved or expired"
	}
	return e.Status
}

// reconcile reads the project's memory files at the integration branch's head into the index: a file changed in git
// changes its entry, a new file is a new entry, and an entry whose file was removed is retired. A rule is the
// person's word, so a rule file the index does not know waits as a proposal, and a rule changed in git is not taken.
func (s *Service) reconcile(ctx context.Context, project string) error {
	// The index first: an entry written after the listing must not look removed.
	es, err := s.q.ProjectMemory(ctx, pgval.PText(project))
	if err != nil {
		return err
	}
	l, err := s.files.List(ctx, project, Folder)
	if err != nil {
		return err
	}
	byPath, byID := map[string]store.MemoryEntry{}, map[string]store.MemoryEntry{}
	for _, e := range es {
		byID[e.ID] = e
		if e.Path != "" {
			byPath[e.Path] = e
		}
	}
	for p, sha := range l.Files {
		e, known := byPath[p]
		if l.Waiting[p] || (known && e.Mirrored == sha) {
			continue
		}
		body, found, err := s.files.Read(ctx, project, p)
		if err != nil || !found {
			continue
		}
		f, err := parse(p, body)
		if err != nil {
			s.logger().Info("memory file left out", "path", p, "err", err)
			continue
		}
		if !known {
			if old, ok := byID[f.id]; ok && old.ProjectID.String == project {
				e, known = old, true
			}
		}
		if known && (e.Kind == "rule" || f.kind == "rule") {
			// Not taken; remembered as read, so it is not read again until it changes.
			_ = s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: e.ID, Path: e.Path, Mirrored: sha})
			continue
		}
		if known {
			_, err = s.q.MemoryFromFile(ctx, store.MemoryFromFileParams{
				ID: e.ID, Body: f.text, Kind: f.kind, Subject: f.subject, Pinned: f.pinned, ExpiresAt: f.expires, DueAt: f.due,
				Status: "active", Path: p, Mirrored: sha,
			})
			if err == nil {
				_ = s.q.InsertMemoryVersion(ctx, store.InsertMemoryVersionParams{EntryID: e.ID, Version: e.Version, Body: e.Body, Actor: e.Actor, UpdatedAt: e.UpdatedAt})
			}
			continue
		}
		id := f.id
		if _, taken := byID[id]; id == "" || taken || !strings.HasPrefix(id, "mem_") {
			id = ids.New("mem")
		}
		status := "active"
		if f.kind == "rule" {
			status = "proposed"
		}
		ne, err := s.q.InsertMemory(ctx, store.InsertMemoryParams{
			ID: id, ProjectID: pgval.PText(project), Env: f.env, Kind: f.kind, Subject: f.subject, Body: f.text,
			Pinned: f.pinned, Status: status, Actor: "repository", Trust: "peer", ExpiresAt: f.expires,
		})
		if err != nil {
			continue
		}
		if f.due.Valid {
			_, _ = s.q.SetMemoryDue(ctx, store.SetMemoryDueParams{ID: ne.ID, DueAt: f.due})
		}
		_ = s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: ne.ID, Path: p, Mirrored: sha})
	}
	for p, e := range byPath {
		if _, there := l.Files[p]; there || l.Waiting[p] || e.Status != "active" || e.Mirrored == "" {
			continue
		}
		// Its file was removed in git: the entry goes too.
		if _, err := s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: e.ID, Status: "retired"}); err == nil {
			_ = s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: e.ID})
		}
	}
	return nil
}
