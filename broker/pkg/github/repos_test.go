package github

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"example.com/app/shared/seam"
)

const (
	instPage1 = "GET /app/installations?per_page=100&page=1"
	instPage2 = "GET /app/installations?per_page=100&page=2"
	reposPage = "GET /installation/repositories?per_page=100&page=%d"
	twoInsts  = `[{"id":7,"account":{"login":"Acme","type":"Organization"}},{"id":8,"account":{"login":"jo","type":"User"}}]`
)

func instToken(id int) string { return fmt.Sprintf("POST /app/installations/%d/access_tokens", id) }

func TestRepositoriesListsEveryInstallationWithoutArchivedOnes(t *testing.T) {
	t.Parallel()
	h := newHub(t).
		on(instPage1, 200, twoInsts).
		on(instToken(7), 201, `{"token":"t7"}`).
		on(instToken(8), 201, `{"token":"t8"}`).
		on(fmt.Sprintf(reposPage, 1), 200, `{"repositories":[
			{"full_name":"Acme/api","private":true},{"full_name":"Acme/old","archived":true}]}`).
		on(fmt.Sprintf(reposPage, 1), 200, `{"repositories":[{"full_name":"jo/dotfiles"}]}`)
	repos, owners, err := h.app().Repositories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []seam.RepoInfo{{Name: "Acme/api", Private: true}, {Name: "jo/dotfiles"}}
	if !reflect.DeepEqual(repos, want) {
		t.Fatalf("repositories are %+v", repos)
	}
	if !reflect.DeepEqual(owners, []string{"Acme"}) {
		t.Fatalf("a repository may be made under %v, want only the organization", owners)
	}
	if !strings.HasPrefix(h.last(instPage1).Auth, "Bearer ") {
		t.Fatal("installations were not listed as the App")
	}
	perms, _ := h.last(instToken(7)).Body["permissions"].(map[string]any)
	if len(perms) != 1 || perms["metadata"] != "read" {
		t.Fatalf("the listing token asks for %v", perms)
	}
	if _, scoped := h.last(instToken(7)).Body["repositories"]; scoped {
		t.Fatal("the listing token names repositories")
	}
}

func TestRepositoriesReadsEveryPage(t *testing.T) {
	t.Parallel()
	var insts, full []string
	for i := range 100 {
		insts = append(insts, fmt.Sprintf(`{"id":%d,"account":{"login":"u%d","type":"User"}}`, 1000+i, i))
		full = append(full, fmt.Sprintf(`{"full_name":"Acme/r%d"}`, i))
	}
	h := newHub(t).
		on(instPage1, 200, `[{"id":7,"account":{"login":"Acme","type":"Organization"}}]`).
		on(instToken(7), 201, `{"token":"t7"}`).
		on(fmt.Sprintf(reposPage, 1), 200, `{"repositories":[`+strings.Join(full, ",")+`]}`).
		on(fmt.Sprintf(reposPage, 2), 200, `{"repositories":[{"full_name":"Acme/last"}]}`)
	repos, _, err := h.app().Repositories(context.Background())
	if err != nil || len(repos) != 101 || repos[100].Name != "Acme/last" {
		t.Fatalf("%d repositories, %v", len(repos), err)
	}

	h = newHub(t).
		on(instPage1, 200, "["+strings.Join(insts, ",")+"]").
		on(instPage2, 200, `[]`)
	a := h.app()
	got, err := a.installations(context.Background())
	if err != nil || len(got) != 100 || h.count(instPage2) != 1 {
		t.Fatalf("%d installations, %v, second page asked %d times", len(got), err, h.count(instPage2))
	}
}

func TestRepositoriesFailsWholeWhenAnyStepDoes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := newHub(t)
	if repos, owners, err := h.app().Repositories(ctx); err == nil || repos != nil || owners != nil {
		t.Fatalf("installations refused: %v %v %v", repos, owners, err)
	}
	h = newHub(t).on(instPage1, 200, twoInsts).on(instToken(7), 403, `{"message":"suspended"}`)
	if repos, owners, err := h.app().Repositories(ctx); err == nil || repos != nil || owners != nil {
		t.Fatalf("token refused: %v %v %v", repos, owners, err)
	}
	h = newHub(t).on(instPage1, 200, twoInsts).on(instToken(7), 201, `{"token":"t7"}`)
	if repos, owners, err := h.app().Repositories(ctx); err == nil || repos != nil || owners != nil {
		t.Fatalf("listing refused: %v %v %v", repos, owners, err)
	}
	h = newHub(t).on(instPage1, 200, `{"not":"a list"}`)
	if _, _, err := h.app().Repositories(ctx); err == nil {
		t.Fatal("a malformed installation list gave no error")
	}
}

func TestListingInstallationsSavesTheLookupForAToken(t *testing.T) {
	t.Parallel()
	h := newHub(t).
		on(instPage1, 200, `[{"id":7,"account":{"login":"Acme","type":"Organization"}}]`).
		on(instToken(7), 201, `{"token":"ghs","expires_at":"2999-01-01T00:00:00Z"}`)
	a := h.app()
	if _, err := a.installations(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, repo := range []string{"Acme/api", "acme/api"} {
		if _, err := a.TokenFor(context.Background(), []string{repo}); err != nil {
			t.Fatalf("%s: %v", repo, err)
		}
	}
	for _, s := range h.seen() {
		if strings.HasSuffix(s, "/installation") {
			t.Fatalf("the installation was looked up again: %v", h.seen())
		}
	}
}

func TestMakeRepositoryMakesAPrivateOneInAnOrganization(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(instPage1, 200, twoInsts).on(instToken(7), 201, `{"token":"t7"}`).on("POST /orgs/Acme/repos", 201, `{}`)
	if err := h.app().MakeRepository(context.Background(), "acme", "notes"); err != nil {
		t.Fatal(err)
	}
	c := h.last("POST /orgs/Acme/repos")
	if c.Auth != "token t7" || c.Body["name"] != "notes" || c.Body["private"] != true || c.Body["auto_init"] != true {
		t.Fatalf("sent %v as %q", c.Body, c.Auth)
	}
	perms, _ := h.last(instToken(7)).Body["permissions"].(map[string]any)
	if len(perms) != 2 || perms["administration"] != "write" || perms["contents"] != "write" {
		t.Fatalf("the token asks for %v", perms)
	}
}

func TestMakeRepositoryRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("a person's account", func(t *testing.T) {
		h := newHub(t).on(instPage1, 200, twoInsts)
		mustContain(t, h.app().MakeRepository(ctx, "jo", "notes"), "only in an organization")
		if h.count(instToken(8)) != 0 {
			t.Fatal("a token was asked for")
		}
	})
	t.Run("an owner the app is not installed on", func(t *testing.T) {
		h := newHub(t).on(instPage1, 200, twoInsts)
		mustContain(t, h.app().MakeRepository(ctx, "stranger", "notes"), "not installed on stranger")
	})
	t.Run("the name is taken", func(t *testing.T) {
		h := newHub(t).on(instPage1, 200, twoInsts).on(instToken(7), 201, `{"token":"t7"}`).
			on("POST /orgs/Acme/repos", 422, `{"message":"name already exists on this account"}`)
		if err := h.app().MakeRepository(ctx, "Acme", "notes"); !errors.Is(err, seam.ErrRepositoryExists) {
			t.Fatalf("error is %v", err)
		}
	})
	t.Run("github refuses otherwise", func(t *testing.T) {
		h := newHub(t).on(instPage1, 200, twoInsts).on(instToken(7), 201, `{"token":"t7"}`).
			on("POST /orgs/Acme/repos", 403, `{"message":"no administration permission"}`)
		err := h.app().MakeRepository(ctx, "Acme", "notes")
		if errors.Is(err, seam.ErrRepositoryExists) {
			t.Fatal("a refusal read as a taken name")
		}
		mustContain(t, err, "no administration permission (403)")
	})
	t.Run("the token is refused", func(t *testing.T) {
		h := newHub(t).on(instPage1, 200, twoInsts).on(instToken(7), 500, `{}`)
		if err := h.app().MakeRepository(ctx, "Acme", "notes"); err == nil {
			t.Fatal("no error")
		}
	})
	t.Run("installations cannot be listed", func(t *testing.T) {
		if err := newHub(t).app().MakeRepository(ctx, "Acme", "notes"); err == nil {
			t.Fatal("no error")
		}
	})
}
