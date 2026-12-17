package github

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/shared/seam"
)

func TestLoadRefusesAMissingOrBrokenKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Load("1", filepath.Join(dir, "none.pem"), "", ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a missing key file gave %v", err)
	}
	good, _ := os.ReadFile(keyFile(t))
	bad := map[string][]byte{
		"empty":     nil,
		"not pem":   []byte("not a key"),
		"truncated": good[:len(good)/2],
		"wrong pem": []byte("-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n"),
	}
	for name, body := range bad {
		p := filepath.Join(dir, strings.ReplaceAll(name, " ", "-"))
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatal(err)
		}
		a, err := Load("1", p, "", "")
		if a != nil || err == nil {
			t.Errorf("%s: Load = %v, %v; want an error", name, a, err)
		}
	}
}

func TestLoadDefaultsToGitHubAndTrimsSlashes(t *testing.T) {
	t.Parallel()
	a, err := Load("1", keyFile(t), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.API != "https://api.github.com" || a.Web != "https://github.com" || a.Host() != "github.com" {
		t.Fatalf("defaults are %q %q %q", a.API, a.Web, a.Host())
	}
	a, err = Load("1", keyFile(t), "http://127.0.0.1:9000/api/", "http://127.0.0.1:9001/")
	if err != nil {
		t.Fatal(err)
	}
	if a.API != "http://127.0.0.1:9000/api" || a.Web != "http://127.0.0.1:9001" || a.Host() != "127.0.0.1:9001" {
		t.Fatalf("got %q %q %q", a.API, a.Web, a.Host())
	}
}

func TestHostOfAnUnparsableWebIsEmpty(t *testing.T) {
	t.Parallel()
	if got := (&App{Web: "http://[::1"}).Host(); got != "" {
		t.Fatalf("Host() = %q", got)
	}
}

const tokenRoute = "POST /app/installations/7/access_tokens"

func hubWithInstall(t *testing.T) *fakeHub {
	return newHub(t).on("GET /repos/acme/api/installation", 200, `{"id":7}`)
}

func TestTokenRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("no repositories", func(t *testing.T) {
		h := newHub(t)
		_, err := h.app().TokenFor(ctx, nil)
		mustContain(t, err, "no repositories")
		if len(h.seen()) != 0 {
			t.Fatalf("GitHub was asked: %v", h.seen())
		}
	})
	t.Run("repositories of two owners", func(t *testing.T) {
		h := newHub(t)
		_, err := h.app().TokenFor(ctx, []string{"acme/api", "other/api"})
		mustContain(t, err, "span owners")
		if len(h.seen()) != 0 {
			t.Fatalf("GitHub was asked: %v", h.seen())
		}
	})
	t.Run("app not installed", func(t *testing.T) {
		h := newHub(t)
		_, err := h.app().TokenFor(ctx, []string{"acme/api"})
		mustContain(t, err, "not installed on acme/api")
	})
	t.Run("installation lookup fails", func(t *testing.T) {
		h := newHub(t).on("GET /repos/acme/api/installation", 500, `{"message":"boom"}`)
		_, err := h.app().TokenFor(ctx, []string{"acme/api"})
		ge, ok := errors.AsType[*seam.GitHubError](err)
		if !ok || ge.Status != 500 || ge.Message != "boom" {
			t.Fatalf("error is %v", err)
		}
	})
	t.Run("token refused", func(t *testing.T) {
		h := hubWithInstall(t).on(tokenRoute, 422, `{"message":"no permission to read checks"}`)
		_, err := h.app().ChecksTokenFor(ctx, []string{"acme/api"})
		ge, ok := errors.AsType[*seam.GitHubError](err)
		if !ok || ge.Status != http.StatusUnprocessableEntity {
			t.Fatalf("error is %v", err)
		}
	})
}

func TestAnswersFromGitHubThatAreNotWhatWasAsked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := []struct {
		name, body string
		status     int
		check      func(t *testing.T, err error)
	}{
		{"malformed json", `{"permissions":`, 200, func(t *testing.T, err error) {
			if err == nil {
				t.Fatal("no error")
			}
		}},
		{"wrong shape", `[1,2,3]`, 200, func(t *testing.T, err error) {
			if err == nil {
				t.Fatal("no error")
			}
		}},
		{"oversized", `{"pad":"` + strings.Repeat("x", 33<<20) + `","permissions":{"push":true}}`, 200, func(t *testing.T, err error) {
			if err == nil {
				t.Fatal("an answer over the limit was taken whole")
			}
		}},
		{"refusal without a json body", `<html>bad gateway</html>`, 502, func(t *testing.T, err error) {
			ge, ok := errors.AsType[*seam.GitHubError](err)
			if !ok || ge.Status != 502 || ge.Message != "502 Bad Gateway" {
				t.Fatalf("error is %v", err)
			}
		}},
		{"refusal with a message", `{"message":"Bad credentials"}`, 401, func(t *testing.T, err error) {
			ge, ok := errors.AsType[*seam.GitHubError](err)
			if !ok || ge.Status != 401 || ge.Message != "Bad credentials" {
				t.Fatalf("error is %v", err)
			}
			if err.Error() != "GitHub: Bad credentials (401)" {
				t.Fatalf("it reads %q", err.Error())
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHub(t).on("GET /repos/acme/api", c.status, c.body)
			ok, err := h.repo().CanPush(ctx)
			if ok {
				t.Fatal("CanPush is true")
			}
			c.check(t, err)
		})
	}
}

func TestAnAppAnswerOverOneMegabyteIsNotTakenWhole(t *testing.T) {
	t.Parallel()
	h := newHub(t).on("GET /repos/acme/api/installation", 200, `{"pad":"`+strings.Repeat("x", 1<<20)+`","id":7}`)
	if _, err := h.app().TokenFor(context.Background(), []string{"acme/api"}); err == nil {
		t.Fatal("an answer over the limit was taken whole")
	}
}

func TestAnUnreachableGitHubIsAnError(t *testing.T) {
	t.Parallel()
	h := newHub(t)
	r := h.repo()
	h.srv.Close()
	if _, err := r.CanPush(context.Background()); err == nil {
		t.Fatal("no error from a closed server")
	}
}
