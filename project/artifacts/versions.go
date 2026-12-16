package artifacts

import (
	"bytes"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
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
