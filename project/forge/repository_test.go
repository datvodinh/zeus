package forge

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/seam"
)

func TestRepositoryNeedsAGitHubApp(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(false), fakeLeases{token: "workspace-token"})
	wantCode(t, s.Repository(context.Background(), "acme/app", false), "no_github_app")
}

func TestRepositoryAcceptsOneTheAppCanPushTo(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").canPush = true
	s, _ := bare(gh, fakeLeases{})
	if err := s.Repository(context.Background(), "acme/app", false); err != nil {
		t.Fatal(err)
	}
	if len(gh.made) != 0 {
		t.Errorf("made %v without being asked to", gh.made)
	}
	if got := gh.repo("acme/app").branches; !reflect.DeepEqual(got, []string{stategit.IntegrationBranch}) {
		t.Errorf("branches made = %v, want the integration branch", got)
	}
}

// GitHub leaves `permissions` out of a repository read with an installation token, so `push` reads false there: the
// token minted with contents write and the integration branch written are what show the App may push.
func TestRepositoryIsNotRefusedOnAPermissionsFieldGitHubLeavesOut(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").canPush = false
	gh.repo("acme/app").pushErr = errors.New("no permissions in the answer")
	s, _ := bare(gh, fakeLeases{})
	if err := s.Repository(context.Background(), "acme/app", false); err != nil {
		t.Fatal(err)
	}
}

// A refusal names what GitHub said, so the person sees why and not only that it failed.
func TestRepositoryRefusalSaysWhatGitHubSaid(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").branchErr = errors.New("GitHub: Resource not accessible by integration (403)")
	s, _ := bare(gh, fakeLeases{})
	we := wireErr(t, s.Repository(context.Background(), "acme/app", false), "repository_unreachable")
	if !strings.Contains(we.Message, "Resource not accessible by integration") {
		t.Errorf("message %q does not say what GitHub said", we.Message)
	}
}

func TestRepositoryMakesItFirstWhenAsked(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/new").canPush = true
	s, _ := bare(gh, fakeLeases{})
	if err := s.Repository(context.Background(), "acme/new", true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gh.made, []string{"acme/new"}) {
		t.Errorf("made = %v", gh.made)
	}
}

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

func TestRepositoryDoesNotAskForATokenWhenMakingFails(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.makeErr = seam.ErrRepositoryExists
	s, _ := bare(gh, fakeLeases{})
	_ = s.Repository(context.Background(), "acme/app", true)
	if len(gh.tokens) != 0 {
		t.Errorf("tokens asked for: %v", gh.tokens)
	}
}

func TestRepositoriesIsEmptyWithoutAnApp(t *testing.T) {
	t.Parallel()
	gh := newGitHub(false)
	gh.list = []seam.RepoInfo{{Name: "acme/app"}}
	s, _ := bare(gh, fakeLeases{})
	out, err := s.Repositories(context.Background())
	if err != nil || out.App || len(out.Repositories) != 0 {
		t.Errorf("Repositories = %v, %v", out, err)
	}
}

func TestRepositoriesListsWhatTheAppReaches(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.list, gh.owners = []seam.RepoInfo{{Name: "Acme/App", Private: true}, {Name: "acme/site"}}, []string{"acme"}
	s, _ := bare(gh, fakeLeases{})
	out, err := s.Repositories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !out.App || !reflect.DeepEqual(out.Owners, []string{"acme"}) || len(out.Repositories) != 2 {
		t.Fatalf("Repositories = %v", out)
	}
	if r := out.Repositories[0]; r.Name != "acme/app" || !r.Private {
		t.Errorf("first = %v", r)
	}
	if r := out.Repositories[1]; r.Name != "acme/site" || r.Private {
		t.Errorf("second = %v", r)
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
