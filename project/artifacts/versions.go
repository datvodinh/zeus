package artifacts

import (
	"bytes"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// Version is one version of an artifact (0: the live one).
func (s *Service) Version(ctx context.Context, project, name string, version int32) (store.ArtifactVersion, error) {
	if version <= 0 {
		a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name})
		if err != nil {
			return store.ArtifactVersion{}, notFound(err, "the project has no artifact "+name)
		}
		version = a.Version
	}
	v, err := s.q.GetArtifactVersion(ctx, store.GetArtifactVersionParams{ProjectID: project, Name: name, Version: version})
	return v, notFound(err, name+" has no version "+itoa(version))
}

// Versions lists an artifact's versions for the version menu, newest first.
func (s *Service) Versions(ctx context.Context, req *pb.ArtifactVersions) (*pb.ArtifactVersionList, error) {
	if _, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: req.GetProject(), Name: req.GetName()}); err != nil {
		return nil, notFound(err, "the project has no artifact "+req.GetName())
	}
	rows, err := s.q.ListArtifactVersions(ctx, store.ListArtifactVersionsParams{ProjectID: req.GetProject(), Name: req.GetName()})
	if err != nil {
		return nil, err
	}
	titles := map[string]string{}
	out := &pb.ArtifactVersionList{}
	for _, r := range rows {
		if _, ok := titles[r.ThreadID]; !ok && r.ThreadID != "" {
			if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
				titles[r.ThreadID] = t.Title
			}
		}
		out.Versions = append(out.Versions, &pb.ArtifactVersionInfo{
			Version: r.Version, Title: r.Title, Note: r.Note, Thread: r.ThreadID, ThreadTitle: titles[r.ThreadID], CreatedMs: pgval.Ms(r.CreatedAt),
			Kind: r.Kind, Entry: r.Entry,
		})
	}
	return out, nil
}

// Ref is an artifact's live version as a card under a chat message.
func (s *Service) Ref(ctx context.Context, project, name string) (*pb.ArtifactRef, error) {
	v, err := s.Version(ctx, project, name, 0)
	if err != nil {
		return nil, err
	}
	return &pb.ArtifactRef{Name: v.Name, Version: v.Version, Title: v.Title, Kind: v.Kind}, nil
}

func notFound(err error, msg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return wire.Errf("not_found", "%s", msg)
	}
	return err
}

// entryOf is one file of a version as its row lists it, by its path; "" is the version's entry.
func entryOf(v store.ArtifactVersion, p string) (entry, error) {
	if p == "" {
		p = v.Entry
	}
	for _, e := range entries(v.Files) {
		if e.Path == p {
			return e, nil
		}
	}
	return entry{}, wire.Errf("not_found", "%s v%s has no file %s", v.Name, itoa(v.Version), p)
}

// bytesOf is a file's bytes, from the project's blobs.
func (s *Service) bytesOf(project string, e entry) ([]byte, error) {
	var buf bytes.Buffer
	if err := s.blobs.Get(project, artifact.BlobName(project, e.Sha256), &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Files are every file of a version, for a run that works on it.
func (s *Service) Files(project string, v store.ArtifactVersion) ([]artifact.File, error) {
	es := entries(v.Files)
	out := make([]artifact.File, 0, len(es))
	for _, e := range es {
		b, err := s.bytesOf(project, e)
		if err != nil {
			return nil, err
		}
		out = append(out, artifact.File{Path: e.Path, Data: b})
	}
	return out, nil
}
