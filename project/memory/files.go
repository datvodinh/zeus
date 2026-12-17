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

	"example.com/app/project/state"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/secrets"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// Memory is files in the repository (.zeus/memory/<kind>/<slug>.md, YAML front matter and text) following the records:
// the mirror writes a file when its entry changes, and a file changed on the branch reaches its entry only when a
// person keeps the change (Import). An entry no longer active has no file; git keeps its history.

// Folder is where memory files live.
var Folder = state.File("memory/")

type syncs struct {
	mu sync.Mutex
	// one is each project's lock: one mirror at a time a project, so a file is written once.
	one map[string]*sync.Mutex
}

// slug is a file name from a subject, then the tail of the entry's id, so two entries on one subject are two files.
func slug(subject, id string) string {
	tail := id
	if len(tail) > 6 {
		tail = tail[len(tail)-6:]
	}
	if s := state.Slug(subject); s != "" {
		return s + "-" + tail
	}
	return tail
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
	id, kind, subject, text string
	pinned                  bool
	expires, due            pgtype.Timestamptz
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

// Files runs the mirror for every project with a repository, after moving workspace memory into each project. The
// upkeep tick calls it.
func (s *Service) Files(ctx context.Context) {
	if n, err := s.q.CopyWorkspaceMemory(ctx); err == nil && n > 0 {
		_ = s.q.RetireWorkspaceMemory(ctx)
	}
	ps, err := s.q.MemoryProjects(ctx)
	if err != nil {
		return
	}
	for _, p := range ps {
		s.Sync(ctx, p)
	}
}

// Sync writes what changed in a project's index to its files, before a brief or a search and every upkeep tick.
func (s *Service) Sync(ctx context.Context, project string) {
	if s.files == nil {
		return
	}
	s.syncs.mu.Lock()
	if s.syncs.one == nil {
		s.syncs.one = map[string]*sync.Mutex{}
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

// Import takes a memory file kept on the branch into the index: a changed file changes its entry, a new file is a
// new entry, and a removed file retires its entry. An entry the coordinator kept is its own; a rule is always the
// person's, as the coordinator keeps one only with their words.
func (s *Service) Import(ctx context.Context, project, p string, body []byte, found bool, by string) error {
	es, err := s.q.ProjectMemory(ctx, pgval.PText(project))
	if err != nil {
		return err
	}
	var cur *store.MemoryEntry
	for i := range es {
		if es[i].Path == p {
			cur = &es[i]
			break
		}
	}
	if !found {
		if cur == nil || cur.Status != "active" {
			return nil
		}
		if _, err := s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: cur.ID, Status: "retired"}); err != nil {
			return err
		}
		return s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: cur.ID})
	}
	f, err := parse(p, body)
	if err != nil {
		return err
	}
	taken := false
	for i := range es {
		if es[i].ID == f.id {
			taken = true
			if cur == nil {
				cur = &es[i]
			}
		}
	}
	sha := state.BlobSHA(body)
	actor, trust := "human", "principal"
	if strings.HasPrefix(by, "coordinator") && f.kind != "rule" {
		actor, trust = "coordinator", "coordinator"
	}
	if cur != nil {
		_, err := s.q.MemoryFromFile(ctx, store.MemoryFromFileParams{
			ID: cur.ID, Body: f.text, Kind: f.kind, Subject: f.subject, Pinned: f.pinned, ExpiresAt: f.expires, DueAt: f.due,
			Status: "active", Path: p, Mirrored: sha, Actor: actor, Trust: trust,
		})
		if err == nil {
			_ = s.q.InsertMemoryVersion(ctx, store.InsertMemoryVersionParams{EntryID: cur.ID, Version: cur.Version, Body: cur.Body, Actor: cur.Actor, UpdatedAt: cur.UpdatedAt})
		}
		return err
	}
	id := f.id
	if id == "" || taken || !strings.HasPrefix(id, "mem_") {
		id = ids.New("mem")
	}
	ne, err := s.q.InsertMemory(ctx, store.InsertMemoryParams{
		ID: id, ProjectID: pgval.PText(project), Kind: f.kind, Subject: f.subject, Body: f.text, Pinned: f.pinned,
		Status: "active", Actor: actor, Trust: trust, ExpiresAt: f.expires, Cite: "kept from the repository by " + by,
	})
	if err != nil {
		return err
	}
	if f.due.Valid {
		_, _ = s.q.SetMemoryDue(ctx, store.SetMemoryDueParams{ID: ne.ID, DueAt: f.due})
	}
	return s.q.SetMemoryFile(ctx, store.SetMemoryFileParams{ID: ne.ID, Path: p, Mirrored: sha})
}
