package forge

import (
	"context"
	"slices"
	"time"

	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
)

// Poll keeps the pull requests that can still change up to date: every watched while an app has a stream that names
// one open, every idle otherwise. A chip's mark is at most that old.
func (s *Service) Poll(ctx context.Context, watched, idle time.Duration) {
	for {
		s.mu.Lock()
		if s.pace != nil {
			watched, idle = s.pace.watched, s.pace.idle
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(min(watched, 5*time.Second)):
		}
		rows, err := s.q.DuePullRequests(ctx, store.DuePullRequestsParams{Cutoff: pgval.Tsz(time.Now().Add(-watched)), Lim: 200})
		if err != nil {
			continue
		}
		for _, row := range rows {
			if row.CheckedAt.Valid && time.Since(row.CheckedAt.Time) < idle && !s.watched(ctx, row) {
				continue
			}
			k := key{row.ProjectID, row.Repo, int(row.Number)}
			if _, err := s.refresh(ctx, k); err != nil {
				s.logger.Warn("poll pull request", "repo", k.repo, "number", k.number, "err", err)
				_ = s.q.TouchPullRequest(ctx, store.TouchPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: row.Number})
			}
		}
	}
}

// pace is how often pull requests are asked about: while an app shows one, and otherwise.
type pace struct{ watched, idle time.Duration }

// SetPace changes how often Poll asks from its next round on. A computer that holds projects takes the pace from
// the broker, which is where it is set.
func (s *Service) SetPace(watched, idle time.Duration) {
	if watched <= 0 || idle <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pace = &pace{watched, idle}
}

// watched says an app has a stream that names the pull request open.
func (s *Service) watched(ctx context.Context, row store.PullRequest) bool {
	streams, err := s.q.PullRequestStreams(ctx, store.PullRequestStreamsParams{ProjectID: row.ProjectID, Repo: row.Repo, Number: row.Number})
	if err != nil {
		return false
	}
	return slices.ContainsFunc(streams, s.log.Watched)
}
