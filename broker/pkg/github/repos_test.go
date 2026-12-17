package github

import (
	"context"
	"errors"
	"fmt"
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
