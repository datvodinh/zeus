package forge

import (
	"context"
	"errors"
	"testing"
)

func TestDefaultBranchIsEmptyWhenGitHubCannotSay(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").baseErr = errors.New("unreachable")
	s, _ := bare(gh, fakeLeases{})
	if got := s.DefaultBranch(context.Background(), "acme/app"); got != "" {
		t.Errorf("DefaultBranch = %q, want empty", got)
	}
	if got := s.DefaultBranch(context.Background(), ""); got != "" {
		t.Errorf("no repository = %q, want empty", got)
	}
}
