package stack

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"html"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
)

// FakeGitHub stands in for github.com and api.github.com: authorize answers at once with a code for User.
type FakeGitHub struct {
	URL   string
	mu    sync.Mutex
	User  GitHubUser
	Token string
	// Scopes records the scope of every authorize request.
	Scopes []string
	// Host is the GitHub App's side of the same GitHub: every path sign-in does not use goes to it, since a broker
	// has one GitHub address for both.
	Host *codehost.Host
}

// GitHubUser is what /user returns.
type GitHubUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// StartFakeGitHub runs the fake until the test ends.
func StartFakeGitHub(t testing.TB, u GitHubUser) *FakeGitHub {
	g := &FakeGitHub{User: u, Token: "gho_fake" + strconv.FormatInt(u.ID, 10)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login/oauth/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		g.mu.Lock()
		g.Scopes = append(g.Scopes, q.Get("scope"))
		g.mu.Unlock()
		back, _ := url.Parse(q.Get("redirect_uri"))
		bq := back.Query()
		bq.Set("code", "code-"+q.Get("state"))
		bq.Set("state", q.Get("state"))
		back.RawQuery = bq.Encode()
		http.Redirect(w, r, back.String(), http.StatusFound)
	})
	mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": g.Token, "token_type": "bearer", "scope": "repo"})
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+g.Token && r.Header.Get("Authorization") != "token "+g.Token {
			http.Error(w, "bad token", http.StatusUnauthorized)
			return
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(g.User)
	})
	g.Host = codehost.Start(t, RepoOwner, "web")
	app, _ := url.Parse(g.Host.Srv.URL)
	mux.Handle("/", httputil.NewSingleHostReverseProxy(app))
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	g.URL = s.URL
	return g
}

// Env is the broker configuration that points GitHub sign-in at the fake.
func (g *FakeGitHub) Env() []string {
	env := []string{"BROKER_GITHUB_CLIENT_ID=fake-client", "BROKER_GITHUB_CLIENT_SECRET=fake-secret", "BROKER_GITHUB_WEB_URL=" + g.URL, "BROKER_GITHUB_API_URL=" + g.URL}
	for _, e := range g.Host.Env() {
		if strings.HasPrefix(e, "BROKER_GITHUB_APP_") {
			env = append(env, e)
		}
	}
	return env
}

// FakeApple stands in for appleid.apple.com: authorize posts a code back (form_post), token returns an RS256 id_token.
type FakeApple struct {
	URL      string
	Sub      string
	Email    string
	First    string
	key      *rsa.PrivateKey
	KeyFile  string // a .p8 (ES256) key for the broker's client secret
	ClientID string
}

// StartFakeApple runs the fake until the test ends.
func StartFakeApple(t testing.TB, sub, email, first string) *FakeApple {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	a := &FakeApple{Sub: sub, Email: email, First: first, key: k, ClientID: "io.example.app.web"}
	ec, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(ec)
	a.KeyFile = filepath.Join(t.TempDir(), "AuthKey_FAKE.p8")
	if err := os.WriteFile(a.KeyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		user := fmt.Sprintf(`{"name":{"firstName":%q},"email":%q}`, a.First, a.Email)
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, `<!doctype html><form method="post" action="%s"><input type="hidden" name="code" value="code-%s"><input type="hidden" name="state" value="%s"><input type="hidden" name="user" value="%s"></form><script>document.forms[0].submit()</script>`,
			html.EscapeString(q.Get("redirect_uri")), html.EscapeString(q.Get("state")), html.EscapeString(q.Get("state")), html.EscapeString(user))
	})
	mux.HandleFunc("POST /auth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("client_secret") == "" {
			http.Error(w, "no client secret", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": a.idToken(), "token_type": "Bearer"})
	})
	mux.HandleFunc("GET /auth/keys", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "fake", "use": "sig", "alg": "RS256",
			"n": enc64(a.key.N.Bytes()), "e": enc64(big.NewInt(int64(a.key.E)).Bytes()),
		}}})
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	a.URL = s.URL
	return a
}

func enc64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (a *FakeApple) idToken() string {
	h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "fake", "typ": "JWT"})
	c, _ := json.Marshal(map[string]any{"iss": a.URL, "aud": a.ClientID, "sub": a.Sub, "email": a.Email, "iat": time.Now().Unix(), "exp": time.Now().Add(10 * time.Minute).Unix()})
	in := enc64(h) + "." + enc64(c)
	sum := sha256.Sum256([]byte(in))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, a.key, crypto.SHA256, sum[:])
	return in + "." + enc64(sig)
}

// Env is the broker configuration that points Sign in with Apple at the fake.
func (a *FakeApple) Env() []string {
	return []string{"BROKER_APPLE_CLIENT_ID=" + a.ClientID, "BROKER_APPLE_TEAM_ID=FAKETEAM", "BROKER_APPLE_KEY_ID=FAKEKEY", "BROKER_APPLE_KEY_FILE=" + a.KeyFile, "BROKER_APPLE_URL=" + a.URL}
}
