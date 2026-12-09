package github

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"example.com/app/shared/seam"
)

func TestLoadWithoutAnAppConfiguredIsNil(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{{"", ""}, {"1", ""}, {"", "/some/key.pem"}} {
		a, err := Load(c[0], c[1], "", "")
		if a != nil || err != nil {
			t.Errorf("Load(%q, %q) = %v, %v; want nil, nil", c[0], c[1], a, err)
		}
	}
}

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

func TestTokenForAsksAsTheAppForTheNamedRepositoriesOnly(t *testing.T) {
	t.Parallel()
	h := hubWithInstall(t).on(tokenRoute, 201, `{"token":"ghs_one","expires_at":"2999-01-01T00:00:00Z"}`)
	a := h.app()
	tok, err := a.TokenFor(context.Background(), []string{"acme/web", "acme/api"})
	if err != nil {
		t.Fatal(err)
	}
	if tok.Value != "ghs_one" || !tok.Expires.Equal(time.Date(2999, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("token is %+v", tok)
	}
	c := h.last(tokenRoute)
	names, _ := c.Body["repositories"].([]any)
	if !slices.Equal(names, []any{"api", "web"}) {
		t.Fatalf("asked for repositories %v", c.Body["repositories"])
	}
	perms, _ := c.Body["permissions"].(map[string]any)
	if len(perms) != 2 || perms["contents"] != "write" || perms["pull_requests"] != "write" {
		t.Fatalf("asked for permissions %v", perms)
	}
	if c.Header.Get("Accept") != "application/vnd.github+json" || c.Header.Get("X-Github-Api-Version") != "2022-11-28" || c.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("headers are %v", c.Header)
	}

	raw, ok := strings.CutPrefix(c.Auth, "Bearer ")
	if !ok {
		t.Fatalf("authorization is %q", c.Auth)
	}
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return &a.key.PublicKey, nil }, jwt.WithValidMethods([]string{"RS256"})); err != nil {
		t.Fatalf("the app's JWT does not verify with its key: %v", err)
	}
	if claims["iss"] != "4242" {
		t.Fatalf("issuer is %v", claims["iss"])
	}
	exp, _ := claims.GetExpirationTime()
	if d := time.Until(exp.Time); d <= 0 || d > 10*time.Minute {
		t.Fatalf("the JWT lasts %v; GitHub takes at most 10 minutes", d)
	}
}

func TestChecksTokenReadsChecksAndStatusesOnly(t *testing.T) {
	t.Parallel()
	h := hubWithInstall(t).on(tokenRoute, 201, `{"token":"ghs_checks","expires_at":"2999-01-01T00:00:00Z"}`)
	if _, err := h.app().ChecksTokenFor(context.Background(), []string{"acme/api"}); err != nil {
		t.Fatal(err)
	}
	perms, _ := h.last(tokenRoute).Body["permissions"].(map[string]any)
	if len(perms) != 2 || perms["checks"] != "read" || perms["statuses"] != "read" {
		t.Fatalf("asked for permissions %v", perms)
	}
}

func TestTokenIsReusedUntilFiveMinutesBeforeItExpires(t *testing.T) {
	t.Parallel()
	soon := time.Now().Add(4 * time.Minute).UTC().Format(time.RFC3339)
	h := hubWithInstall(t).
		on(tokenRoute, 201, `{"token":"first","expires_at":"2999-01-01T00:00:00Z"}`).
		on(tokenRoute, 201, `{"token":"checks","expires_at":"`+soon+`"}`).
		on(tokenRoute, 201, `{"token":"checks-again","expires_at":"2999-01-01T00:00:00Z"}`)
	a := h.app()
	ctx := context.Background()
	one, _ := a.TokenFor(ctx, []string{"acme/api", "acme/web"})
	two, err := a.TokenFor(ctx, []string{"acme/web", "acme/api"})
	if err != nil || one.Value != "first" || two.Value != "first" {
		t.Fatalf("got %q then %q (%v), want the first token twice", one.Value, two.Value, err)
	}
	if n := h.count(tokenRoute); n != 1 {
		t.Fatalf("%d token requests for the same repositories, want 1", n)
	}
	if n := h.count("GET /repos/acme/api/installation"); n != 1 {
		t.Fatalf("the installation was looked up %d times, want 1", n)
	}
	c1, _ := a.ChecksTokenFor(ctx, []string{"acme/api", "acme/web"})
	if c1.Value != "checks" {
		t.Fatalf("a checks token reused a write token: %q", c1.Value)
	}
	c2, _ := a.ChecksTokenFor(ctx, []string{"acme/api", "acme/web"})
	if c2.Value != "checks-again" {
		t.Fatalf("a token four minutes from its end was reused: %q", c2.Value)
	}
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

func TestARefusedTokenIsNotKept(t *testing.T) {
	t.Parallel()
	h := hubWithInstall(t).
		on(tokenRoute, 422, `{"message":"nope"}`).
		on(tokenRoute, 201, `{"token":"later","expires_at":"2999-01-01T00:00:00Z"}`)
	a := h.app()
	if _, err := a.TokenFor(context.Background(), []string{"acme/api"}); err == nil {
		t.Fatal("the refusal was not passed on")
	}
	tok, err := a.TokenFor(context.Background(), []string{"acme/api"})
	if err != nil || tok.Value != "later" {
		t.Fatalf("after a refusal: %q, %v", tok.Value, err)
	}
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

func TestACallStopsWithItsContext(t *testing.T) {
	t.Parallel()
	h := newHub(t).on("GET /repos/acme/api", 200, `{}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := h.repo().CanPush(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error is %v", err)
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
