package forge

import (
	"context"
	"time"
)

// defaultKeep is how long a repository's default branch is kept before GitHub is asked again; a failed ask is
// kept a tenth as long.
const defaultKeep = 10 * time.Minute

type keptBranch struct {
	name string
	at   time.Time
	ok   bool
}

// DefaultBranch is a repository's default branch, for policy to ask before a push to it. It is empty when the
// repository is empty or GitHub cannot say; policy then still asks before main and master.
func (s *Service) DefaultBranch(ctx context.Context, repo string) string {
	repo = repoName(repo)
	if repo == "" {
		return ""
	}
	s.mu.Lock()
	k, seen := s.defaults[repo]
	s.mu.Unlock()
	keep := defaultKeep
	if !k.ok {
		keep /= 10
	}
	if seen && time.Since(k.at) < keep {
		return k.name
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	k = keptBranch{at: time.Now()}
	if r, err := s.repo(ctx, repo); err == nil {
		if name, err := r.DefaultBranch(ctx); err == nil {
			k.name, k.ok = name, true
		}
	}
	s.mu.Lock()
	s.defaults[repo] = k
	s.mu.Unlock()
	return k.name
}
