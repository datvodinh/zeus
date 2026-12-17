package artifacts

import (
	"context"
	"errors"

	"example.com/app/project/state"
	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/text"
	"example.com/app/shared/db/gen/store"
)

// Retract takes an artifact off every app, on the person's word through the coordinator: its versions, comments and
// proposals go from the records, and so do the blobs no other artifact keeps; its folder is deleted through the
// writer, so git keeps its history; the apps are told it is retracted. Nothing of it is changed first.
func (s *Service) Retract(ctx context.Context, project, name, reason string) (map[string]any, error) {
	reason = text.OneLine(reason, artifact.MaxNote)
	if reason == "" {
		return nil, bad("reason: what the person asked for, kept in the audit")
	}
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name})
	if err != nil {
		return nil, notFound(err, "the project has no artifact "+name)
	}
	live, err := s.Version(ctx, project, name, a.Version)
	if err != nil {
		return nil, err
	}
	shas, err := s.q.ArtifactShas(ctx, store.ArtifactShasParams{ProjectID: project, Name: name})
	if err != nil {
		return nil, err
	}
	others, err := s.q.ArtifactShasElsewhere(ctx, store.ArtifactShasElsewhereParams{ProjectID: project, Name: name})
	if err != nil {
		return nil, err
	}
	if err := s.q.DeleteArtifact(ctx, store.DeleteArtifactParams{ProjectID: project, Name: name}); err != nil {
		return nil, err
	}
	kept := map[string]bool{}
	for _, sha := range others {
		kept[sha] = true
	}
	for _, sha := range shas {
		if !kept[sha] {
			_ = s.blobs.Delete(artifact.BlobName(project, sha))
		}
	}
	s.unmirror(ctx, live)
	out := PB(liveRow(a, live), s.threadTitle(ctx, a.ThreadID))
	out.Retracted = true
	s.announce(ctx, out, true)
	s.host.Audit(ctx, "coordinator", "artifact.retract", map[string]any{"project": project, "name": name, "version": a.Version, "reason": reason})
	return map[string]any{"artifact": name, "status": "retracted"}, nil
}

// unmirror deletes an artifact's folder from the project's repository, file by file.
func (s *Service) unmirror(ctx context.Context, v store.ArtifactVersion) {
	dir := Folder + v.Name + "/"
	msg := "Retract " + v.Title
	err := s.git.Delete(ctx, v.ProjectID, dir+manifest, msg)
	for _, e := range entries(v.Files) {
		if err != nil {
			break
		}
		p := e.Path
		if !e.Git {
			p += refExt
		}
		err = s.git.Delete(ctx, v.ProjectID, dir+p, msg)
	}
	if err != nil && !errors.Is(err, state.ErrNoRepository) {
		s.log.Warn("a retracted artifact's folder not deleted from git", "project", v.ProjectID, "name", v.Name, "err", err)
	}
}
