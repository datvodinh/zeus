package artifacts

import (
	"context"
	"unicode/utf8"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Edit makes your edit of an artifact's entry file in an app its next version: checked like any version, made over
// the version you edited, and named for you. The artifact stays its thread's; a thread working from the version you
// replaced is refused with stale_base and takes yours first.
func (s *Service) Edit(ctx context.Context, person string, req *pb.ArtifactEdit) (*pb.Artifact, error) {
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: req.GetProject(), Name: req.GetName()})
	if err != nil {
		return nil, notFound(err, "the project has no artifact "+req.GetName())
	}
	if req.GetBase() != a.Version {
		return nil, wire.Errf("stale_base", "v%d of %s came in while you edited v%d: open it and make your edit on it", a.Version, a.Name, req.GetBase())
	}
	v, err := s.Version(ctx, a.ProjectID, a.Name, a.Version)
	if err != nil {
		return nil, err
	}
	if v.Kind == "media" {
		return nil, bad("a media artifact's pictures and videos are not edited in the app")
	}
	if !utf8.ValidString(req.GetText()) {
		return nil, bad("the text is not UTF-8")
	}
	files, err := s.Files(a.ProjectID, v)
	if err != nil {
		return nil, err
	}
	changed := false
	for i, f := range files {
		if f.Path == v.Entry {
			changed = string(f.Data) != req.GetText()
			files[i].Data = []byte(req.GetText())
		}
	}
	if !changed {
		return nil, bad("nothing changed")
	}
	if person == "" {
		person = "human"
	}
	return s.Publish(ctx, Publish{
		Project: a.ProjectID, Actor: person, Person: person, Name: a.Name, Kind: v.Kind, Title: v.Title, Base: a.Version,
		Note: "Edited by " + person, Files: files, ThreadTitle: s.threadTitle(ctx, a.ThreadID),
	})
}
