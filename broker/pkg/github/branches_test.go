package github

import (
	"context"
	"errors"
	"testing"

	"example.com/app/shared/seam"
)

const (
	featRef  = "GET /repos/acme/api/git/ref/heads/feat/a%20b"
	mainRef  = "GET /repos/acme/api/git/ref/heads/main"
	makeRefs = "POST /repos/acme/api/git/refs"
)

func TestBranchThatExistsIsLeftAlone(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(featRef, 200, `{"object":{"sha":"f00"}}`)
	if err := h.repo().Branch(context.Background(), "feat/a b"); err != nil {
		t.Fatal(err)
	}
	if h.count(makeRefs) != 0 {
		t.Fatal("an existing branch was made again")
	}
}

func TestBranchMadeBySomeoneElseMeanwhileIsNoError(t *testing.T) {
	t.Parallel()
	h := newHub(t).
		on("GET /repos/acme/api", 200, `{"default_branch":"main"}`).
		on(mainRef, 200, `{"object":{"sha":"abc123"}}`).
		on(makeRefs, 422, `{"message":"Reference already exists"}`)
	if err := h.repo().Branch(context.Background(), "feat/a b"); err != nil {
		t.Fatal(err)
	}
}

func TestBranchRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	status := func(err error) int {
		if ge, ok := errors.AsType[*seam.GitHubError](err); ok {
			return ge.Status
		}
		return 0
	}
	t.Run("reading the branch is refused", func(t *testing.T) {
		h := newHub(t).on(featRef, 403, `{"message":"forbidden"}`)
		if err := h.repo().Branch(ctx, "feat/a b"); status(err) != 403 {
			t.Fatalf("error is %v", err)
		}
		if h.count("GET /repos/acme/api") != 0 || h.count(makeRefs) != 0 {
			t.Fatalf("it went on after a refusal: %v", h.seen())
		}
	})
	t.Run("the default branch cannot be read", func(t *testing.T) {
		h := newHub(t).on("GET /repos/acme/api", 500, `{"message":"boom"}`)
		if err := h.repo().Branch(ctx, "feat/a b"); status(err) != 500 {
			t.Fatalf("error is %v", err)
		}
	})
	t.Run("the default branch has no head", func(t *testing.T) {
		h := newHub(t).on("GET /repos/acme/api", 200, `{"default_branch":"main"}`)
		if err := h.repo().Branch(ctx, "feat/a b"); status(err) != 404 {
			t.Fatalf("error is %v", err)
		}
		if h.count(makeRefs) != 0 {
			t.Fatal("a branch was made from nothing")
		}
	})
	t.Run("making it is refused", func(t *testing.T) {
		h := newHub(t).
			on("GET /repos/acme/api", 200, `{"default_branch":"main"}`).
			on(mainRef, 200, `{"object":{"sha":"abc123"}}`).
			on(makeRefs, 403, `{"message":"protected"}`)
		if err := h.repo().Branch(ctx, "feat/a b"); status(err) != 403 {
			t.Fatalf("error is %v", err)
		}
	})
}

func TestOpenPullFindsTheOpenPullRequestFromHeadIntoBase(t *testing.T) {
	t.Parallel()
	route := "GET /repos/acme/api/pulls?base=main&head=acme%3Afeat%2Fx&state=open"
	h := newHub(t).on(route, 200, `[{"number":31},{"number":32}]`)
	n, err := h.repo().OpenPull(context.Background(), "feat/x", "main")
	if err != nil || n != 31 {
		t.Fatalf("OpenPull = %d, %v", n, err)
	}
	h = newHub(t).on(route, 200, `[]`)
	if n, err := h.repo().OpenPull(context.Background(), "feat/x", "main"); err != nil || n != 0 {
		t.Fatalf("with none open: %d, %v", n, err)
	}
	h = newHub(t).on(route, 500, `{}`)
	if n, err := h.repo().OpenPull(context.Background(), "feat/x", "main"); err == nil || n != 0 {
		t.Fatalf("on a refusal: %d, %v", n, err)
	}
}
