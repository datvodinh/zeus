package projects

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestRepositoryName(t *testing.T) {
	t.Parallel()
	good := map[string]string{
		"acme/web":       "acme/web",
		"Acme/Web":       "acme/web",
		"  acme/web  ":   "acme/web",
		"acme/web.git":   "acme/web",
		"/acme/web/":     "acme/web",
		"acme/web.js":    "acme/web.js",
		"a-b/c_d.e":      "a-b/c_d.e",
		"acme/web.git  ": "acme/web",
	}
	for in, want := range good {
		if got := RepositoryName(in); got != want {
			t.Errorf("RepositoryName(%q) = %q, want %q", in, got, want)
		}
	}
	bad := []string{
		"", " ", "web", "acme/", "/web", "/", "acme/web/tree", "https://github.com/acme/web", "git@github.com:acme/web.git",
		"acme/we b", "acme/web\nx", "acme\t/web", "github.com/acme/web", ".git", strings.Repeat("/", 1000),
	}
	for _, in := range bad {
		if got := RepositoryName(in); got != "" {
			t.Errorf("RepositoryName(%q) = %q, want it refused", in, got)
		}
	}
}

func TestTakeRepositoryKeepsTheOneAProjectHas(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := New(nil, nil, h)
	old := store.Project{ID: "p1", Name: "Web", Repository: "acme/web"}
	for _, same := range []string{"", "  ", "acme/web", "Acme/Web.git"} {
		if err := s.takeRepository(context.Background(), &old, same); err != nil {
			t.Errorf("takeRepository(%q): %v", same, err)
		}
	}
	err := s.takeRepository(context.Background(), &old, "acme/other")
	wantCode(t, err, "repository_fixed")
	if !strings.Contains(err.Error(), "Web keeps its repository acme/web") {
		t.Errorf("error = %v", err)
	}
	if old.Repository != "acme/web" || len(h.repos) != 0 {
		t.Errorf("a refused change touched the project or the host: %+v, %v", old, h.repos)
	}
}

func TestTakeRepositoryRefusesABadNameForAProjectWithNone(t *testing.T) {
	t.Parallel()
	s := New(nil, nil, &fakeHost{})
	old := store.Project{ID: "p1", Name: "Web"}
	wantCode(t, s.takeRepository(context.Background(), &old, "not a repo"), "bad_request")
}
