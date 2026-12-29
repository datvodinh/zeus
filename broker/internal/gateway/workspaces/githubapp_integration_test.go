//go:build integration

package workspaces

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/broker/pkg/githubapp"
)

type printed struct {
	bytes.Buffer
	state chan string
}

func (p *printed) Write(b []byte) (int, error) {
	if _, rest, ok := strings.Cut(string(b), "?state="); ok {
		state, _, _ := strings.Cut(rest, "\n")
		p.state <- state
	}
	return p.Buffer.Write(b)
}

func TestWhoeverMakesTheSignInAppBecomesTheOwnersGitHubAccountOnce(t *testing.T) {
	t.Parallel()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	key := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
	owner := map[string]any{"id": 7, "login": "ada-gh", "type": "User"}
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 9, "slug": "sign-in", "pem": key, "client_id": "Iv23", "client_secret": "s3cret", "owner": owner,
		})
	}))
	t.Cleanup(gh.Close)
	cfg := config(t)
	cfg.GitHubAPIURL = gh.URL
	h := started(t, cfg)
	if err := GitHubSignIn(t.Context(), cfg, "", "", &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "no owner yet") {
		t.Fatalf("a broker nobody claimed: %v", err)
	}
	session(t, h, "u1", h.home, "token-1", true)

	run := func() {
		t.Helper()
		msg := &printed{state: make(chan string, 1)}
		done := make(chan error, 1)
		go func() { done <- GitHubSignIn(t.Context(), cfg, "", "", &bytes.Buffer{}, msg) }()
		select {
		case err := <-done:
			t.Fatal(err)
		case state := <-msg.state:
			if w := get(h.appMux(), http.MethodGet, githubapp.CallbackPath+"?code=c&state="+state, nil); w.Code != http.StatusOK {
				t.Fatalf("callback: %d %s", w.Code, w.Body)
			}
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if u, err := h.q.GetUser(t.Context(), "u1"); err != nil || u.GithubID.String != "7" || u.GithubLogin != "ada-gh" {
			t.Fatalf("owner = %+v, %v", u, err)
		}
	}
	run()
	owner["id"], owner["login"] = 8, "eve-gh"
	run()
}
