package github

import (
	"context"
	"errors"
	"testing"

	"example.com/app/shared/seam"
)

func TestOnSendsTheTokenAndDefaultsToGitHub(t *testing.T) {
	t.Parallel()
	if r := On("", "acme/api", "t"); r.app.API != "https://api.github.com" {
		t.Fatalf("the default API is %q", r.app.API)
	}
	h := newHub(t).on("GET /repos/acme/api", 200, `{"permissions":{"push":true}}`)
	if _, err := On(h.srv.URL+"///", "acme/api", "ghu_mine").CanPush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := h.last("GET /repos/acme/api").Auth; got != "token ghu_mine" {
		t.Fatalf("authorization is %q", got)
	}
}

func TestCanPush(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body string
		status     int
		want, fail bool
	}{
		{"may push", `{"permissions":{"push":true}}`, 200, true, false},
		{"read only", `{"permissions":{"push":false,"pull":true}}`, 200, false, false},
		{"no permissions in the answer", `{}`, 200, false, false},
		{"not found", `{"message":"Not Found"}`, 404, false, true},
	}
	for _, c := range cases {
		h := newHub(t).on("GET /repos/acme/api", c.status, c.body)
		got, err := h.repo().CanPush(context.Background())
		if got != c.want || (err != nil) != c.fail {
			t.Errorf("%s: CanPush = %v, %v", c.name, got, err)
		}
	}
}

func TestOpenAPullRequest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("into the base given", func(t *testing.T) {
		h := newHub(t).on("POST /repos/acme/api/pulls", 201, `{"number":12,"html_url":"https://git.example.com/acme/api/pull/12"}`)
		got, err := h.repo().Open(ctx, seam.NewPull{Head: "feat", Base: "release", Title: "T", Body: "B", Draft: true})
		if err != nil || got.Number != 12 || got.URL != "https://git.example.com/acme/api/pull/12" {
			t.Fatalf("Open = %+v, %v", got, err)
		}
		b := h.last("POST /repos/acme/api/pulls").Body
		if b["title"] != "T" || b["body"] != "B" || b["head"] != "feat" || b["base"] != "release" || b["draft"] != true {
			t.Fatalf("sent %v", b)
		}
		if h.count("GET /repos/acme/api") != 0 {
			t.Fatal("the default branch was read although a base was given")
		}
	})
	t.Run("into the default branch when no base is given", func(t *testing.T) {
		h := newHub(t).
			on("GET /repos/acme/api", 200, `{"default_branch":"trunk"}`).
			on("POST /repos/acme/api/pulls", 201, `{"number":1}`)
		if _, err := h.repo().Open(ctx, seam.NewPull{Head: "feat"}); err != nil {
			t.Fatal(err)
		}
		if b := h.last("POST /repos/acme/api/pulls").Body; b["base"] != "trunk" || b["draft"] != false {
			t.Fatalf("sent %v", b)
		}
	})
	t.Run("the default branch cannot be read", func(t *testing.T) {
		h := newHub(t)
		if _, err := h.repo().Open(ctx, seam.NewPull{Head: "feat"}); err == nil {
			t.Fatal("no error")
		}
		if h.count("POST /repos/acme/api/pulls") != 0 {
			t.Fatal("a pull request was opened into no base")
		}
	})
	t.Run("github refuses", func(t *testing.T) {
		h := newHub(t).on("POST /repos/acme/api/pulls", 422, `{"message":"A pull request already exists"}`)
		_, err := h.repo().Open(ctx, seam.NewPull{Head: "feat", Base: "main"})
		ge, ok := errors.AsType[*seam.GitHubError](err)
		if !ok || ge.Status != 422 || ge.Message != "A pull request already exists" {
			t.Fatalf("error is %v", err)
		}
	})
}
