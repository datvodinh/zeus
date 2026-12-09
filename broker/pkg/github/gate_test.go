package github

import (
	"context"
	"reflect"
	"testing"
	"time"

	"example.com/app/shared/seam"
)

func ownToken(tok string) func(context.Context) string {
	return func(context.Context) string { return tok }
}

// tokenHub answers the App's token calls for acme/api and acme/web.
func tokenHub(t *testing.T) *fakeHub {
	return newHub(t).
		on("GET /repos/acme/api/installation", 200, `{"id":7}`).
		on("GET /repos/acme/web/installation", 200, `{"id":7}`).
		on(tokenRoute, 201, `{"token":"ghs_app","expires_at":"2999-01-01T00:00:00Z"}`)
}

func TestGateWithoutAnAppRefusesEverything(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, open := range []bool{true, false} {
		g := NewGate(nil, "", open, ownToken("mine"))
		if g.App() != nil {
			t.Fatal("App() is not nil")
		}
		_, err := g.TokenFor(ctx, []string{"acme/api"})
		mustContain(t, err, "no GitHub App")
		_, err = g.ChecksTokenFor(ctx, []string{"acme/api"})
		mustContain(t, err, "no GitHub App")
		_, _, err = g.Repositories(ctx)
		mustContain(t, err, "no GitHub App")
		mustContain(t, g.MakeRepository(ctx, "acme", "x"), "no GitHub App")
	}
}

func TestTheFirstWorkspaceUsesTheAppAsItIs(t *testing.T) {
	t.Parallel()
	h := tokenHub(t)
	own := func(context.Context) string {
		t.Error("the first workspace was asked for its own connection")
		return ""
	}
	g := NewGate(h.app(), h.srv.URL, true, own)
	tok, err := g.TokenFor(context.Background(), []string{"acme/api"})
	if err != nil || tok.Value != "ghs_app" {
		t.Fatalf("TokenFor = %+v, %v", tok, err)
	}
	if h.count("GET /repos/acme/api") != 0 {
		t.Fatal("push access was checked for the first workspace")
	}
}

func TestAnotherWorkspaceGetsATokenOnlyWhereItsOwnConnectionCanPush(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("can push", func(t *testing.T) {
		h := tokenHub(t).on("GET /repos/acme/api", 200, `{"permissions":{"push":true}}`)
		g := NewGate(h.app(), h.srv.URL, false, ownToken("ghu_mine"))
		tok, err := g.TokenFor(ctx, []string{"acme/api"})
		if err != nil || tok.Value != "ghs_app" {
			t.Fatalf("TokenFor = %+v, %v", tok, err)
		}
		if got := h.last("GET /repos/acme/api").Auth; got != "token ghu_mine" {
			t.Fatalf("push access was checked as %q, want the workspace's own token", got)
		}
		if tok, err := g.ChecksTokenFor(ctx, []string{"acme/api"}); err != nil || tok.Value != "ghs_app" {
			t.Fatalf("ChecksTokenFor = %+v, %v", tok, err)
		}
		if n := h.count("GET /repos/acme/api"); n != 1 {
			t.Fatalf("push access was proved %d times within ten minutes, want 1", n)
		}
	})
	refused := []struct{ name, own, repoBody, want string }{
		{"no connection", "", `{"permissions":{"push":true}}`, "connect GitHub in Settings with an account that can push to acme/api"},
		{"read only", "ghu_mine", `{"permissions":{"push":false}}`, "your GitHub connection cannot push to acme/api"},
		{"cannot see the repository", "ghu_mine", "", "your GitHub connection cannot push to acme/api"},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			h := tokenHub(t)
			if c.repoBody != "" {
				h.on("GET /repos/acme/api", 200, c.repoBody)
			}
			g := NewGate(h.app(), h.srv.URL, false, ownToken(c.own))
			tok, err := g.TokenFor(ctx, []string{"acme/api"})
			mustContain(t, err, c.want)
			if tok.Value != "" || h.count(tokenRoute) != 0 {
				t.Fatalf("an App token was made anyway: %+v, %v", tok, h.seen())
			}
			if _, err := g.ChecksTokenFor(ctx, []string{"acme/api"}); err == nil {
				t.Fatal("a checks token was given")
			}
		})
	}
	t.Run("one repository of several it cannot push to", func(t *testing.T) {
		h := tokenHub(t).
			on("GET /repos/acme/api", 200, `{"permissions":{"push":true}}`).
			on("GET /repos/acme/web", 200, `{"permissions":{"push":false}}`)
		g := NewGate(h.app(), h.srv.URL, false, ownToken("ghu_mine"))
		_, err := g.TokenFor(ctx, []string{"acme/api", "acme/web"})
		mustContain(t, err, "cannot push to acme/web")
		if h.count(tokenRoute) != 0 {
			t.Fatal("an App token was made")
		}
	})
}

func TestARefusalIsNotRemembered(t *testing.T) {
	t.Parallel()
	h := tokenHub(t).
		on("GET /repos/acme/api", 200, `{"permissions":{"push":false}}`).
		on("GET /repos/acme/api", 200, `{"permissions":{"push":true}}`)
	g := NewGate(h.app(), h.srv.URL, false, ownToken("ghu_mine"))
	if _, err := g.TokenFor(context.Background(), []string{"acme/api"}); err == nil {
		t.Fatal("no refusal")
	}
	if _, err := g.TokenFor(context.Background(), []string{"acme/api"}); err != nil {
		t.Fatalf("after access was given: %v", err)
	}
}

func TestAProofLapses(t *testing.T) {
	t.Parallel()
	h := tokenHub(t).
		on("GET /repos/acme/api", 200, `{"permissions":{"push":true}}`).
		on("GET /repos/acme/api", 200, `{"permissions":{"push":false}}`)
	g := NewGate(h.app(), h.srv.URL, false, ownToken("ghu_mine"))
	if _, err := g.TokenFor(context.Background(), []string{"acme/api"}); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	until := g.proved["acme/api"]
	g.proved["acme/api"] = time.Now().Add(-time.Second)
	g.mu.Unlock()
	if d := time.Until(until); d <= 9*time.Minute || d > proofFor {
		t.Fatalf("a proof lasts %v, want about %v", d, proofFor)
	}
	if _, err := g.TokenFor(context.Background(), []string{"acme/api"}); err == nil {
		t.Fatal("access lost on GitHub was not seen after the proof lapsed")
	}
}

func gateReposHub(t *testing.T) *fakeHub {
	return newHub(t).
		on(instPage1, 200, `[{"id":7,"account":{"login":"acme","type":"Organization"}}]`).
		on(instToken(7), 201, `{"token":"t7"}`).
		on("GET /installation/repositories?per_page=100&page=1", 200, `{"repositories":[{"full_name":"acme/api","private":true},{"full_name":"acme/web"},{"full_name":"acme/secret"}]}`)
}

func TestRepositoriesOfTheFirstWorkspaceAreEveryOneTheAppReaches(t *testing.T) {
	t.Parallel()
	h := gateReposHub(t)
	repos, owners, err := NewGate(h.app(), h.srv.URL, true, ownToken("")).Repositories(context.Background())
	if err != nil || len(repos) != 3 || !reflect.DeepEqual(owners, []string{"acme"}) {
		t.Fatalf("Repositories = %v, %v, %v", repos, owners, err)
	}
}

func TestRepositoriesOfAnotherWorkspaceAreThoseItCanPushToAndNoOwners(t *testing.T) {
	t.Parallel()
	h := gateReposHub(t).
		on("GET /repos/acme/api", 200, `{"permissions":{"push":true}}`).
		on("GET /repos/acme/web", 200, `{"permissions":{"push":false}}`)
	repos, owners, err := NewGate(h.app(), h.srv.URL, false, ownToken("ghu_mine")).Repositories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := []seam.RepoInfo{{Name: "acme/api", Private: true}}; !reflect.DeepEqual(repos, want) {
		t.Fatalf("repositories are %+v, want %+v", repos, want)
	}
	if owners != nil {
		t.Fatalf("another workspace may make a repository under %v", owners)
	}

	none, owners, err := NewGate(h.app(), h.srv.URL, false, ownToken("")).Repositories(context.Background())
	if err != nil || len(none) != 0 || owners != nil {
		t.Fatalf("with no connection: %v, %v, %v", none, owners, err)
	}
}

func TestRepositoriesPassesTheAppsFailureOn(t *testing.T) {
	t.Parallel()
	h := newHub(t)
	for _, open := range []bool{true, false} {
		if _, _, err := NewGate(h.app(), h.srv.URL, open, ownToken("x")).Repositories(context.Background()); err == nil {
			t.Fatalf("open=%v: no error", open)
		}
	}
}

func TestOnlyTheFirstWorkspaceMakesARepository(t *testing.T) {
	t.Parallel()
	h := gateReposHub(t).on("POST /orgs/acme/repos", 201, `{}`)
	err := NewGate(h.app(), h.srv.URL, false, ownToken("ghu_mine")).MakeRepository(context.Background(), "acme", "notes")
	mustContain(t, err, "only the broker's first workspace")
	if len(h.seen()) != 0 {
		t.Fatalf("GitHub was asked: %v", h.seen())
	}
	if err := NewGate(h.app(), h.srv.URL, true, ownToken("")).MakeRepository(context.Background(), "acme", "notes"); err != nil {
		t.Fatal(err)
	}
	if h.count("POST /orgs/acme/repos") != 1 {
		t.Fatal("the repository was not made")
	}
}
