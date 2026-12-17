package artifacts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/app/project/state"
	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/secrets"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Folder is where a project's artifacts are in its repository, one folder each.
var Folder = stategit.Folder + "/artifacts/"

const (
	gitMax   = 5 << 20
	manifest = "artifact.yaml"
	refExt   = ".ref.yaml"
)

// inGit says whether a file's bytes go in git as they are: text, under 5 MB, nothing shaped like a secret. Any other
// file is a reference naming its blob.
func inGit(b []byte) bool {
	return len(b) < gitMax && utf8.Valid(b) && !bytes.ContainsRune(b, 0) && !secrets.Match(b)
}

func gitPath(f artifact.File) string {
	if inGit(f.Data) {
		return f.Path
	}
	return f.Path + refExt
}

func manifestYAML(a *pb.Artifact) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "kind: %s@1\ntitle: %q\nversion: %d\nentry: %s\n", a.Kind, a.Title, a.Version, a.Entry)
	if a.Thread != "" {
		fmt.Fprintf(&b, "thread: %s\n", a.Thread)
	}
	if a.Note != "" {
		fmt.Fprintf(&b, "note: %q\n", a.Note)
	}
	return []byte(b.String())
}

func refYAML(f artifact.File) []byte {
	return fmt.Appendf(nil, "sha256: %s\nsize: %d\nmime: %s\n", shaHex(f.Data), len(f.Data), artifact.Mime(f.Path))
}

// mirror keeps the version's source in .zeus/artifacts/<name>/ through the writer: what changed since the version
// before, what it no longer has removed. A project with no repository keeps its records only.
func (s *Service) mirror(ctx context.Context, a *pb.Artifact, files []artifact.File, prev []entry) {
	dir := Folder + a.Name + "/"
	msg := fmt.Sprintf("Publish %s v%d", a.Title, a.Version)
	before := map[string]string{}
	for _, e := range prev {
		p := e.Path
		if !e.Git {
			p += refExt
		}
		before[p] = e.Sha256
	}
	err := s.git.Write(ctx, a.Project, dir+manifest, manifestYAML(a), msg)
	for _, f := range files {
		if err != nil {
			break
		}
		p := gitPath(f)
		sha := shaHex(f.Data)
		if old, ok := before[p]; ok && old == sha {
			delete(before, p)
			continue
		}
		delete(before, p)
		body := f.Data
		if strings.HasSuffix(p, refExt) {
			body = refYAML(f)
		}
		err = s.git.Write(ctx, a.Project, dir+p, body, msg)
	}
	for p := range before {
		if err != nil {
			break
		}
		err = s.git.Delete(ctx, a.Project, dir+p, msg)
	}
	if err != nil && !errors.Is(err, state.ErrNoRepository) {
		s.log.Warn("an artifact's source not kept in git", "project", a.Project, "name", a.Name, "version", a.Version, "err", err)
	}
}

// Import takes a change to an artifact's folder that a person kept on the branch as the artifact's next version,
// made by that person. Only threads make artifacts: a folder the project has no artifact for stays a file in git.
func (s *Service) Import(ctx context.Context, project, full string, body []byte, found bool, by string) error {
	name, rel, ok := strings.Cut(strings.TrimPrefix(full, Folder), "/")
	if !ok || !artifact.ValidName(name) || rel == manifest || strings.HasSuffix(rel, refExt) {
		return nil
	}
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name})
	if err != nil {
		return nil //nolint:nilerr // no such artifact: the folder is a person's, not one a thread published
	}
	v, err := s.Version(ctx, project, name, a.Version)
	if err != nil {
		return err
	}
	files, err := s.Files(project, v)
	if err != nil {
		return err
	}
	kept := files[:0]
	for _, f := range files {
		if f.Path != rel {
			kept = append(kept, f)
		}
	}
	if found {
		kept = append(kept, artifact.File{Path: rel, Data: body})
	}
	if by == "" {
		by = "human"
	}
	_, err = s.Publish(ctx, Publish{
		Project: project, Thread: a.ThreadID, Actor: by, Name: name, Kind: v.Kind, Title: v.Title, Base: a.Version,
		Note: "Edited on the branch: " + rel, Files: kept, ThreadTitle: s.threadTitle(ctx, a.ThreadID),
	})
	return err
}

func (s *Service) threadTitle(ctx context.Context, id string) string {
	if t, err := s.q.GetThread(ctx, id); err == nil {
		return t.Title
	}
	return ""
}
