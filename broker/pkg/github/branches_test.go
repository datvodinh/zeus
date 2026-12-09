package github

import (
	"context"
	"errors"
	"testing"

	"example.com/app/shared/seam"
)

func TestEscapeRefKeepsSlashesAndEscapesEachPart(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"main":           "main",
		"feat/x":         "feat/x",
		"feat/a b":       "feat/a%20b",
		"a#b/c?d":        "a%23b/c%3Fd",
		"docs/100%/é.md": "docs/100%25/%C3%A9.md",
		"":               "",
		"/lead":          "/lead",
		"../up":          "../up",
	}
	for in, want := range cases {
		if got := escapeRef(in); got != want {
			t.Errorf("escapeRef(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDefaultBranch(t *testing.T) {
	t.Parallel()
	h := newHub(t).on("GET /repos/acme/api", 200, `{"default_branch":"trunk"}`)
	got, err := h.repo().DefaultBranch(context.Background())
	if err != nil || got != "trunk" {
		t.Fatalf("DefaultBranch = %q, %v", got, err)
	}
	if got, err := newHub(t).repo().DefaultBranch(context.Background()); err == nil || got != "" {
		t.Fatalf("a missing repository gave %q, %v", got, err)
	}
}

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

func TestBranchIsMadeFromTheHeadOfTheDefaultBranch(t *testing.T) {
	t.Parallel()
	h := newHub(t).
		on("GET /repos/acme/api", 200, `{"default_branch":"main"}`).
		on(mainRef, 200, `{"object":{"sha":"abc123"}}`).
		on(makeRefs, 201, `{}`)
	if err := h.repo().Branch(context.Background(), "feat/a b"); err != nil {
		t.Fatal(err)
	}
	b := h.last(makeRefs).Body
	if b["ref"] != "refs/heads/feat/a b" || b["sha"] != "abc123" {
		t.Fatalf("sent %v", b)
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

func TestAheadCountsCommitsHeadHasOverBase(t *testing.T) {
	t.Parallel()
	route := "GET /repos/acme/api/compare/main...feat/a%20b"
	h := newHub(t).on(route, 200, `{"ahead_by":4,"behind_by":2}`)
	n, err := h.repo().Ahead(context.Background(), "main", "feat/a b")
	if err != nil || n != 4 {
		t.Fatalf("Ahead = %d, %v", n, err)
	}
	if n, err := h.repo().Ahead(context.Background(), "main", "gone"); err == nil || n != 0 {
		t.Fatalf("a missing head gave %d, %v", n, err)
	}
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
