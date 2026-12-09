package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// fakeGitHub stands in for github.com and api.github.com on loopback.
type fakeGitHub struct {
	srv *httptest.Server
	mu  sync.Mutex
	// tokens maps an authorization code to the access token it buys; users maps a token to the /user answer.
	tokens map[string]string
	users  map[string]string
	// tokenBody, when set, is sent as the whole token answer.
	tokenBody string
	forms     []url.Values
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	g := &fakeGitHub{tokens: map[string]string{}, users: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		g.mu.Lock()
		defer g.mu.Unlock()
		g.forms = append(g.forms, r.PostForm)
		w.Header().Set("Content-Type", "application/json")
		if g.tokenBody != "" {
			_, _ = w.Write([]byte(g.tokenBody))
			return
		}
		if tok, ok := g.tokens[r.PostForm.Get("code")]; ok && r.Header.Get("Accept") == "application/json" {
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": tok})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "bad_verification_code"})
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		for tok, body := range g.users {
			if r.Header.Get("Authorization") == "Bearer "+tok {
				_, _ = w.Write([]byte(body))
				return
			}
		}
		http.Error(w, "bad credentials", http.StatusUnauthorized)
	})
	g.srv = httptest.NewServer(mux)
	t.Cleanup(g.srv.Close)
	return g
}

// grant makes code buy a token whose /user answer is body.
func (g *fakeGitHub) grant(code, token, body string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tokens[code] = token
	g.users[token] = body
}

func (g *fakeGitHub) config() GitHubConfig {
	return GitHubConfig{ClientID: "gh-client", ClientSecret: "gh-secret", WebURL: g.srv.URL + "/", APIURL: g.srv.URL}
}

func (g *fakeGitHub) lastForm(t *testing.T) url.Values {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.forms) == 0 {
		t.Fatal("the token endpoint was never called")
	}
	return g.forms[len(g.forms)-1]
}

var testRSAKey = sync.OnceValue(func() *rsa.PrivateKey {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return k
})

const appleKid = "apple-key-1"

// fakeApple stands in for appleid.apple.com: a token endpoint and the published keys.
type fakeApple struct {
	srv *httptest.Server
	mu  sync.Mutex
	// idTokens maps an authorization code to the id_token it buys.
	idTokens map[string]string
	// tokenBody and keysBody, when set, replace the whole answer.
	tokenBody string
	keysBody  string
	forms     []url.Values
}

func newFakeApple(t *testing.T) *fakeApple {
	t.Helper()
	f := &fakeApple{idTokens: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.mu.Lock()
		defer f.mu.Unlock()
		f.forms = append(f.forms, r.PostForm)
		if f.tokenBody != "" {
			_, _ = w.Write([]byte(f.tokenBody))
			return
		}
		if tok, ok := f.idTokens[r.PostForm.Get("code")]; ok {
			_ = json.NewEncoder(w).Encode(map[string]string{"id_token": tok})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
	})
	mux.HandleFunc("GET /auth/keys", func(w http.ResponseWriter, _ *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.keysBody != "" {
			_, _ = w.Write([]byte(f.keysBody))
			return
		}
		pub := testRSAKey().PublicKey
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{
			{"kid": "broken", "n": "***", "e": "AQAB"},
			{
				"kid": appleKid, "kty": "RSA", "alg": "RS256",
				"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
			},
		}})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

// config is an Apple setup pointed at the fake, with a fresh .p8 signing key on disk.
func (f *fakeApple) config(t *testing.T) AppleConfig {
	t.Helper()
	path, _ := writeP8(t)
	return AppleConfig{ClientID: "com.example.signin", TeamID: "TEAM123456", KeyID: "KEY1", KeyFile: path, URL: f.srv.URL}
}

// claims are the id_token claims Apple would sign for apple-sub-1 at this broker; edit changes them.
func (f *fakeApple) claims(email string, edit func(jwt.MapClaims)) jwt.MapClaims {
	c := jwt.MapClaims{
		"iss": f.srv.URL, "aud": "com.example.signin", "sub": "apple-sub-1", "email": email,
		"iat": time.Now().Add(-time.Minute).Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
	}
	if edit != nil {
		edit(c)
	}
	return c
}

// grant makes code-1 buy an id_token for apple-sub-1, signed with the published key.
func (f *fakeApple) grant(t *testing.T, email string) {
	t.Helper()
	f.grantToken("code-1", signRS256(t, appleKid, f.claims(email, nil)))
}

func (f *fakeApple) grantToken(code, idToken string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.idTokens[code] = idToken
}

func (f *fakeApple) lastForm(t *testing.T) url.Values {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.forms) == 0 {
		t.Fatal("the token endpoint was never called")
	}
	return f.forms[len(f.forms)-1]
}

func signRS256(t *testing.T, kid string, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(testRSAKey())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// writeP8 writes a P-256 key the way Apple hands it out (PKCS#8, PEM) and returns its path.
func writeP8(t *testing.T) (string, *ecdsa.PrivateKey) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "AuthKey.p8")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, k
}
