package state

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db/gen/store"
)

// ForCoordinator is the approval of a hold the coordinator reviews in place of a person's card.
const ForCoordinator = "coordinator"

// ReviewWait is how long a change waits for the coordinator: a week, as a card waits for a person, then it is put back.
const ReviewWait = 7 * 24 * time.Hour

var (
	// ErrNoHold is a hold that is not the project's, or not the coordinator's to decide.
	ErrNoHold = errors.New("no such held change")
	// ErrDecided is a hold already decided.
	ErrDecided = errors.New("the held change is already decided")
)

// Review hands changes the writer did not make to the coordinator; they wait for its DecideHold.
type Review func(ctx context.Context, project string, holds []store.StateHold) error

// Reviewer has changes to files under prefix reviewed by the coordinator through f, never put to a person; the
// longest prefix that fits a path wins.
func (s *Service) Reviewer(prefix string, f Review) { s.reviews[prefix] = f }

func (s *Service) reviewer(p string) string {
	best := ""
	for prefix := range s.reviews {
		if strings.HasPrefix(p, prefix) && len(prefix) > len(best) {
			best = prefix
		}
	}
	return best
}

// toCoordinator hands each reviewer its holds, and answers the ones left for a person's card.
func (s *Service) toCoordinator(ctx context.Context, project string, fresh []store.StateHold) ([]store.StateHold, error) {
	var person []store.StateHold
	batches := map[string][]store.StateHold{}
	for _, h := range fresh {
		if prefix := s.reviewer(h.Path); prefix != "" {
			batches[prefix] = append(batches[prefix], h)
		} else {
			person = append(person, h)
		}
	}
	for prefix, hs := range batches {
		if err := s.reviews[prefix](ctx, project, hs); err != nil {
			return nil, err
		}
		s.log.Info("changes the writer did not make wait for the coordinator", "project", project, "files", len(hs))
		if err := s.q.SetStateHoldsApproval(ctx, store.SetStateHoldsApprovalParams{ApprovalID: ForCoordinator, Ids: idsOf(hs)}); err != nil {
			return nil, err
		}
	}
	return person, nil
}

func idsOf(hs []store.StateHold) []string {
	out := make([]string, len(hs))
	for i, h := range hs {
		out[i] = h.ID
	}
	return out
}

// CoordinatorHolds are the project's changes waiting for the coordinator, oldest first.
func (s *Service) CoordinatorHolds(ctx context.Context, project string) ([]store.StateHold, error) {
	hs, err := s.q.OpenStateHolds(ctx, project)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(hs, func(h store.StateHold) bool { return h.Status != "open" || h.ApprovalID != ForCoordinator }), nil
}

func (s *Service) coordinatorHold(ctx context.Context, project, id string) (store.StateHold, error) {
	h, err := s.q.StateHold(ctx, store.StateHoldParams{ID: id, ProjectID: project})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && h.ApprovalID != ForCoordinator) {
		return store.StateHold{}, ErrNoHold
	}
	return h, err
}

// Held is one of the coordinator's holds, with the writer's version of its file and the branch's: nil for no file.
func (s *Service) Held(ctx context.Context, project, id string) (store.StateHold, []byte, []byte, error) {
	h, err := s.coordinatorHold(ctx, project, id)
	if err != nil {
		return h, nil, nil, err
	}
	var before, after []byte
	if h.KnownSha != "" {
		if before, err = s.Blob(ctx, project, h.KnownSha); err != nil {
			return h, nil, nil, err
		}
	}
	if h.HeadSha != "" {
		if after, err = s.Blob(ctx, project, h.HeadSha); err != nil {
			return h, nil, nil, err
		}
	}
	return h, before, after, nil
}

// DecideHold is the coordinator's answer to one of its holds: keep takes it into the records, otherwise the writer
// puts back what it had. by is who decided, as the importer gets it.
func (s *Service) DecideHold(ctx context.Context, project, id string, keep bool, by string) (store.StateHold, error) {
	h, err := s.coordinatorHold(ctx, project, id)
	if err != nil {
		return h, err
	}
	status := "put"
	if keep {
		status = "keep"
	}
	d, err := s.q.DecideStateHold(ctx, store.DecideStateHoldParams{ID: h.ID, Status: status, DecidedBy: by})
	if errors.Is(err, pgx.ErrNoRows) {
		return h, ErrDecided
	}
	if err != nil {
		return h, err
	}
	s.Kick()
	return d, nil
}

// expire puts back the coordinator's holds left undecided for ReviewWait, as an unanswered card's are.
func (s *Service) expire(ctx context.Context, project string) {
	hs, err := s.CoordinatorHolds(ctx, project)
	if err != nil {
		return
	}
	for _, h := range hs {
		if time.Since(h.CreatedAt.Time) < ReviewWait {
			continue
		}
		if _, err := s.q.DecideStateHold(ctx, store.DecideStateHoldParams{ID: h.ID, Status: "put"}); err == nil {
			s.log.Info("a change the coordinator left undecided is put back", "project", project, "path", h.Path)
			s.Kick()
		}
	}
}
