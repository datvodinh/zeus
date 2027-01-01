package forge

import (
	"context"
	"errors"
	"testing"

	"example.com/app/shared/seam"
)

func TestRepositoryRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		makeIt bool
		set    func(*fakeGitHub)
		code   string
	}{
		{"the name is taken", true, func(g *fakeGitHub) { g.makeErr = seam.ErrRepositoryExists }, "repository_exists"},
		{"making it fails", true, func(g *fakeGitHub) { g.makeErr = errors.New("no such owner") }, "repository_unreachable"},
		{"the App is not installed on it", false, func(g *fakeGitHub) { g.tokenErr = errors.New("not installed") }, "repository_unreachable"},
		{"the App may only read", false, func(g *fakeGitHub) {
			g.tokenErr = errors.New("GitHub: The permissions requested are not granted to this installation. (422)")
		}, "repository_unreachable"},
		{"a write is refused", false, func(g *fakeGitHub) {
			g.repo("acme/app").branchErr = errors.New("GitHub: Resource not accessible by integration (403)")
		}, "repository_unreachable"},
		{"the integration branch cannot be made", false, func(g *fakeGitHub) {
			g.repo("acme/app").canPush, g.repo("acme/app").branchErr = true, errors.New("empty repository")
		}, "repository_unreachable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			gh := newGitHub(true)
			c.set(gh)
			s, _ := bare(gh, fakeLeases{})
			wantCode(t, s.Repository(context.Background(), "acme/app", c.makeIt), c.code)
		})
	}
}

func TestRepositoriesPassesOnAFailureToList(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.listErr = errors.New("GitHub is down")
	s, _ := bare(gh, fakeLeases{})
	if out, err := s.Repositories(context.Background()); !errors.Is(err, gh.listErr) || out != nil {
		t.Errorf("Repositories = %v, %v", out, err)
	}
}

func TestReadableNeedsAnAppThatReadsTheRepository(t *testing.T) {
	t.Parallel()
	none, _ := bare(newGitHub(false), fakeLeases{})
	wantCode(t, none.Readable(context.Background(), "acme/lib"), "no_github_app")
	gh := newGitHub(true)
	s, _ := bare(gh, fakeLeases{})
	if err := s.Readable(context.Background(), "acme/lib"); err != nil || len(gh.tokens) != 0 {
		t.Errorf("Readable = %v, write tokens %v", err, gh.tokens)
	}
	gh.tokenErr = errors.New("not installed")
	wantCode(t, s.Readable(context.Background(), "acme/lib"), "repository_unreachable")
}
