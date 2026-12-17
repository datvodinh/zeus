package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// Publish is one version on its way in. Who made it comes from the run that sent it, never from the request.
type Publish struct {
	Project, Thread, ThreadTitle, Run, Actor string
	// Name is the artifact to publish the next version of; empty makes a new one, named from Folder or Title.
	Name, Folder      string
	Kind, Title, Note string
	// Base is the version this one was made from: the live one, or 0 for a new artifact.
	Base  int32
	Files []artifact.File
	// Person made this version in an app: anyone in the project may, and the artifact stays its thread's.
	Person string
	// takes: a later run of the schedule whose run made the artifact publishes it, and takes it on.
	takes bool
}

func itoa(v int32) string { return strconv.Itoa(int(v)) }

// check is the intake's own look at a version: nothing the worker checked is trusted.
func check(p *Publish) (string, error) {
	p.Title = strings.TrimSpace(p.Title)
	p.Note = strings.TrimSpace(p.Note)
	if !artifact.KnownKind(p.Kind) {
		return "", bad("kind is one of %s, not %q", strings.Join(artifact.Kinds, ", "), p.Kind)
	}
	if utf8.RuneCountInString(p.Title) > artifact.MaxTitle || strings.ContainsAny(p.Title, "\n\r") {
		return "", bad("a title is one line of at most %d characters", artifact.MaxTitle)
	}
	if utf8.RuneCountInString(p.Note) > artifact.MaxNote || strings.ContainsAny(p.Note, "\n\r") {
		return "", bad("a note is one line of at most %d characters", artifact.MaxNote)
	}
	if len(p.Files) == 0 || len(p.Files) > artifact.MaxFiles || artifact.Size(p.Files) > artifact.MaxBytes {
		return "", wire.Errf("too_big", "an artifact is 1 to %d files of at most %d MB together", artifact.MaxFiles, artifact.MaxBytes>>20)
	}
	paths := make([]string, 0, len(p.Files))
	for i, f := range p.Files {
		c, err := artifact.CleanPath(f.Path)
		if err != nil {
			return "", bad("%s", err.Error())
		}
		p.Files[i].Path = c
		paths = append(paths, c)
	}
	entryPath, err := artifact.Entry(p.Kind, paths)
	if err != nil {
		return "", bad("%s", err.Error())
	}
	if err := artifact.CheckKind(p.Kind, entryPath, p.Files); err != nil {
		return "", bad("%s", err.Error())
	}
	if s := artifact.FindSecret(p.Files, nil); s != nil {
		return "", wire.Errf("secret", "%s", s.Error())
	}
	return entryPath, nil
}

// Publish keeps a new version: checked again, each file a sealed blob, the version's row, the artifact live on it,
// its source through the writer, and the apps told. A thread publishes only its own artifacts, on the live version.
func (s *Service) Publish(ctx context.Context, p Publish) (*pb.Artifact, error) {
	entryPath, err := check(&p)
	if err != nil {
		return nil, err
	}
	if err := s.room(ctx, p); err != nil {
		return nil, err
	}
	var prev store.ArtifactVersion
	if p.Name != "" {
		a, err := s.owned(ctx, p)
		if err != nil {
			return nil, err
		}
		p.takes = p.Person == "" && a.ThreadID != p.Thread
		if prev, err = s.q.GetArtifactVersion(ctx, store.GetArtifactVersionParams{ProjectID: p.Project, Name: a.Name, Version: a.Version}); err != nil {
			return nil, err
		}
		if p.Title == "" {
			p.Title = a.Title
		}
		n, err := s.q.ArtifactVersionsSince(ctx, store.ArtifactVersionsSinceParams{ProjectID: p.Project, Name: p.Name, CreatedAt: pgval.Tsz(s.now().Add(-time.Hour))})
		if err == nil && n >= hourMax {
			return nil, wire.Errf("too_many", "%s took %d versions in the last hour: wait before the next", p.Name, n)
		}
	} else if p.Title == "" {
		return nil, bad("a new artifact needs a title")
	}
	files, err := s.seal(p.Project, p.Files)
	if err != nil {
		return nil, err
	}
	row, v, err := s.keep(ctx, p, entryPath, files, excerptOf(p.Kind, entryPath, p.Files))
	if err != nil {
		return nil, err
	}
	out := PB(liveRow(row, v), p.ThreadTitle)
	s.mirror(ctx, out, p.Files, entries(prev.Files))
	s.announce(ctx, out, p.Person == "")
	s.host.Audit(ctx, p.Actor, "artifact.publish", map[string]any{"project": p.Project, "name": out.Name, "version": out.Version, "thread": p.Thread, "size": out.Size})
	return out, nil
}

// owned is the artifact a next version is for: there, the thread's own, and live on the version it was made from.
func (s *Service) owned(ctx context.Context, p Publish) (store.Artifact, error) {
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: p.Project, Name: p.Name})
	if errors.Is(err, pgx.ErrNoRows) {
		return a, wire.Errf("not_found", "the project has no artifact %s: leave artifact out to publish a new one, or artifact_list for the names", p.Name)
	}
	if err != nil {
		return a, err
	}
	if p.Person == "" && a.ThreadID != p.Thread && !s.sameSchedule(ctx, a.ThreadID, p.Thread) {
		owner := a.ThreadID
		if t, err := s.q.GetThread(ctx, a.ThreadID); err == nil {
			owner = fmt.Sprintf("%q (%s)", t.Title, t.ID)
		}
		return a, wire.Errf("forbidden", "%s belongs to the thread %s, which alone publishes its versions: publish yours as a new artifact, or tell the coordinator what should change", a.Name, owner)
	}
	if p.Base != a.Version {
		return a, s.stale(ctx, a, p.Base)
	}
	return a, nil
}

// sameSchedule: two threads that runs of one schedule started, so a later run publishes what an earlier one made.
func (s *Service) sameSchedule(ctx context.Context, a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ra, err := s.q.ScheduleRunByThread(ctx, pgval.PText(a))
	if err != nil {
		return false
	}
	rb, err := s.q.ScheduleRunByThread(ctx, pgval.PText(b))
	return err == nil && ra.ScheduleID == rb.ScheduleID
}

// stale refuses a version made from base, naming the live one and its note.
func (s *Service) stale(ctx context.Context, a store.Artifact, base int32) error {
	note := ""
	if v, err := s.q.GetArtifactVersion(ctx, store.GetArtifactVersionParams{ProjectID: a.ProjectID, Name: a.Name, Version: a.Version}); err == nil && v.Note != "" {
		note = " (" + v.Note + ")"
	}
	return wire.Errf("stale_base", "stale_base: live is %d%s, not %d. Get it with artifact_get, make your change on it, and publish with base %d", a.Version, note, base, a.Version)
}

// room refuses a version the project's artifacts have no room left for.
func (s *Service) room(ctx context.Context, p Publish) error {
	used, err := s.q.ArtifactsSize(ctx, p.Project)
	if err != nil {
		return err
	}
	if used+artifact.Size(p.Files) > projectMax {
		return wire.Errf("too_big", "the project's artifacts are at their %d GB", projectMax>>30)
	}
	return nil
}

// excerptOf is a doc's first lines for its card; the other kinds draw their card from the entry.
func excerptOf(kind, entryPath string, files []artifact.File) string {
	if kind != "doc" {
		return ""
	}
	for _, f := range files {
		if f.Path == entryPath {
			return artifact.Excerpt(f.Data, excerptMax)
		}
	}
	return ""
}

// seal keeps each file's bytes as the project's blob, once for the same bytes.
func (s *Service) seal(project string, files []artifact.File) ([]entry, error) {
	out := make([]entry, 0, len(files))
	for _, f := range files {
		sha := shaHex(f.Data)
		name := artifact.BlobName(project, sha)
		if !s.blobs.Has(name) {
			if _, err := s.blobs.Put(project, name, bytes.NewReader(f.Data), artifact.MaxBytes); err != nil {
				return nil, err
			}
		}
		out = append(out, entry{Path: f.Path, Sha256: sha, Size: int64(len(f.Data)), Mime: artifact.Mime(f.Path), Git: inGit(f.Data)})
	}
	return out, nil
}

// keep writes the version's row and puts the artifact live on it, all or nothing; a new artifact takes the first
// free name from its folder or title.
func (s *Service) keep(ctx context.Context, p Publish, entryPath string, files []entry, excerpt string) (store.Artifact, store.ArtifactVersion, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return store.Artifact{}, store.ArtifactVersion{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	name := p.Name
	if name == "" {
		if name, err = s.newName(ctx, q, p); err != nil {
			return store.Artifact{}, store.ArtifactVersion{}, err
		}
	}
	raw, _ := json.Marshal(files)
	v := store.InsertArtifactVersionParams{
		ProjectID: p.Project, Name: name, Version: p.Base + 1, Kind: p.Kind, Title: p.Title, Note: p.Note, Entry: entryPath,
		Files: raw, Size: artifact.Size(p.Files), Excerpt: excerpt, ThreadID: p.Thread, RunID: p.Run, Actor: p.Actor,
	}
	if err := q.InsertArtifactVersion(ctx, v); err != nil {
		return store.Artifact{}, store.ArtifactVersion{}, wire.Errf("stale_base", "stale_base: another version of %s was published at the same time: artifact_get it and publish again", name)
	}
	owner := ""
	if p.takes {
		owner = p.Thread
	}
	a, err := q.SetArtifactLive(ctx, store.SetArtifactLiveParams{ProjectID: p.Project, Name: name, Version: v.Version, Kind: p.Kind, Title: p.Title, ThreadID: owner})
	if err != nil {
		return store.Artifact{}, store.ArtifactVersion{}, wire.Errf("stale_base", "stale_base: %s moved on while this version came in: artifact_get it and publish again", name)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.Artifact{}, store.ArtifactVersion{}, err
	}
	row, err := s.q.GetArtifactVersion(ctx, store.GetArtifactVersionParams{ProjectID: p.Project, Name: name, Version: v.Version})
	return a, row, err
}

// newName makes the artifact's row under its folder's or title's name, or that name with -2, -3 and so on.
func (s *Service) newName(ctx context.Context, q *store.Queries, p Publish) (string, error) {
	base := artifact.NameFrom(p.Folder, p.Title)
	if base == "" {
		base = "artifact"
	}
	for i := 1; i <= 50; i++ {
		name := base
		if i > 1 {
			suffix := "-" + strconv.Itoa(i)
			name = strings.TrimRight(base[:min(len(base), 48-len(suffix))], "-") + suffix
		}
		_, err := q.InsertArtifact(ctx, store.InsertArtifactParams{ProjectID: p.Project, Name: name, Kind: p.Kind, Title: p.Title, ThreadID: p.Thread})
		if err == nil {
			return name, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	return "", wire.Errf("conflict", "the project already has artifacts named %s to %s-50: give this one another title", base, base)
}
