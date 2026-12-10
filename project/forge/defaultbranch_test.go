package forge

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultBranchIsTheRepositorysOwn(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").base = "trunk"
	s, _ := bare(gh, fakeLeases{})
	if got := s.DefaultBranch(context.Background(), "acme/app"); got != "trunk" {
		t.Errorf("DefaultBranch = %q, want trunk", got)
	}
}

func TestDefaultBranchIsAskedOnceAndKept(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").base = "trunk"
	s, _ := bare(gh, fakeLeases{})
	ctx := context.Background()
	s.DefaultBranch(ctx, "acme/app")
	gh.repo("acme/app").base = "develop"
	if got := s.DefaultBranch(ctx, "acme/app"); got != "trunk" {
		t.Errorf("second ask = %q, want the kept trunk", got)
	}
	s.mu.Lock()
	k := s.defaults["acme/app"]
	k.at = time.Now().Add(-2 * defaultKeep)
	s.defaults["acme/app"] = k
	s.mu.Unlock()
	if got := s.DefaultBranch(ctx, "acme/app"); got != "develop" {
		t.Errorf("after the keep = %q, want develop", got)
	}
}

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
