package artifacts

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Ref is an artifact's live version as a card under a chat message. The coordinator hears of an artifact from the
// thread that made it, which often gives its title: a title only one of the project's artifacts carries names it too.
func (s *Service) Ref(ctx context.Context, project, name string) (*pb.ArtifactRef, error) {
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		live, lerr := s.q.ListArtifactsLive(ctx, project)
		if lerr != nil {
			return nil, notFound(err, "the project has no artifact "+name)
		}
		known := make([]named, 0, len(live))
		for _, l := range live {
			known = append(known, named{Name: l.Name, Title: l.Title})
		}
		found, ok := byTitle(known, name)
		if !ok {
			return nil, wire.Errf("not_found", "the project has no artifact %s: %s", name, has(known))
		}
		a, err = s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: found})
	}
	if err != nil {
		return nil, notFound(err, "the project has no artifact "+name)
	}
	v, err := s.Version(ctx, project, a.Name, a.Version)
	if err != nil {
		return nil, err
	}
	return &pb.ArtifactRef{Name: v.Name, Version: v.Version, Title: v.Title, Kind: v.Kind}, nil
}

// named is an artifact's name with its live title.
type named struct{ Name, Title string }

// byTitle is the name of the one artifact whose title is want, whatever its case and the space around it.
func byTitle(known []named, want string) (string, bool) {
	want = strings.TrimSpace(want)
	if want == "" {
		return "", false
	}
	var found []string
	for _, k := range known {
		if strings.EqualFold(strings.TrimSpace(k.Title), want) {
			found = append(found, k.Name)
		}
	}
	if len(found) != 1 {
		return "", false
	}
	return found[0], true
}

// hasShown is how many artifacts a refusal names.
const hasShown = 20

// has names the project's artifacts for a refusal, so the next call can name one of them.
func has(known []named) string {
	if len(known) == 0 {
		return "it has none yet"
	}
	var sb strings.Builder
	sb.WriteString("it has ")
	for i, k := range known {
		if i == hasShown {
			sb.WriteString(", and more")
			break
		}
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(k.Name + " (" + k.Title + ")")
	}
	return sb.String()
}
