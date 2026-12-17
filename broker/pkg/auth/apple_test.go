package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAppleConfigDefaultsToAppleItself(t *testing.T) {
	t.Parallel()
	if got := (AppleConfig{}).base(); got != "https://appleid.apple.com" {
		t.Fatalf("default = %q", got)
	}
	if got := (AppleConfig{URL: "http://127.0.0.1:9//"}).base(); got != "http://127.0.0.1:9" {
		t.Fatalf("override = %q, want the trailing slashes dropped", got)
	}
}

func TestAppleStartIsMissingWhenAppleIsNotSetUp(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	rec := call(t, h, http.MethodGet, "/v1/auth/apple/start", nil)
	wantRefusal(t, rec, http.StatusNotFound, "Sign in with Apple is not set up on this broker")
}

// startApple runs /v1/auth/apple/start and returns the authorize URL and the state cookie.
func startApple(t *testing.T, h http.Handler, query string, cookies ...*http.Cookie) *http.Cookie {
	t.Helper()
	rec := call(t, h, http.MethodGet, "/v1/auth/apple/start"+query, nil, cookies...)
	wantStatus(t, rec, http.StatusFound)
	c := setCookie(t, rec, "app_oauth")
	if c == nil || c.Value == "" {
		t.Fatal("no state cookie")
	}
	return c
}

func TestAppleClientSecretRefusesAKeyFileItCannotUse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := writeP8(t)
	pemBytes, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rsaDER, err := x509.MarshalPKCS8PrivateKey(rsaKey)
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(pemBytes)
	cases := []struct{ name, path, want string }{
		{"missing file", filepath.Join(dir, "nope.p8"), "the Apple key file can't be read"},
		{"no path", "", "the Apple key file can't be read"},
		{"a folder", dir, "the Apple key file can't be read"},
		{"empty file", write("empty.p8", nil), "the Apple key is not PEM"},
		{"not PEM", write("text.p8", []byte("this is not a key")), "the Apple key is not PEM"},
		{"truncated PEM", write("cut.p8", pemBytes[:len(pemBytes)/2]), "the Apple key is not PEM"},
		{"PEM around junk", write("junk.p8", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("junk")})), ""},
		{"truncated DER", write("der.p8", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: blk.Bytes[:len(blk.Bytes)-5]})), ""},
		{"an RSA key", write("rsa.p8", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rsaDER})), "the Apple key is not an EC key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := newDownAuth(t, func(c *Config) { c.Apple = AppleConfig{ClientID: "x", KeyFile: tc.path} })
			secret, err := a.appleClientSecret()
			if err == nil || secret != "" {
				t.Fatalf("appleClientSecret = %q, %v; want an error", secret, err)
			}
			if tc.want != "" && err.Error() != tc.want {
				t.Fatalf("error = %q, want %q", err, tc.want)
			}
		})
	}
}

func TestAppleKeysFailures(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"not json":   "<html>",
		"truncated":  `{"keys":[{"kid":"a","n":"AQ`,
		"wrong type": `{"keys":"none"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			apple := newFakeApple(t)
			apple.keysBody = body
			if keys, err := appleKeys(t.Context(), apple.srv.URL+"/auth/keys"); err == nil {
				t.Fatalf("appleKeys = %v, want an error", keys)
			}
		})
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	if _, err := appleKeys(t.Context(), srv.URL); err == nil {
		t.Fatal("no error from a closed server")
	}
}

func TestAppleVerifyRefusesATokenAppleDidNotIssueForThisBroker(t *testing.T) {
	t.Parallel()
	apple := newFakeApple(t)
	sign := func(kid string, edit func(jwt.MapClaims)) string {
		return signRS256(t, kid, apple.claims("ada@example.com", edit))
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	forged := jwt.NewWithClaims(jwt.SigningMethodRS256, apple.claims("", nil))
	forged.Header["kid"] = appleKid
	forgedToken, err := forged.SignedString(otherKey)
	if err != nil {
		t.Fatal(err)
	}
	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, apple.claims("", nil))
	hs.Header["kid"] = appleKid
	hsToken, err := hs.SignedString(testRSAKey().N.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	unsigned := jwt.NewWithClaims(jwt.SigningMethodNone, apple.claims("", nil))
	unsigned.Header["kid"] = appleKid
	noneToken, err := unsigned.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	good := sign(appleKid, nil)
	cases := map[string]string{
		"for another app":        sign(appleKid, func(c jwt.MapClaims) { c["aud"] = "com.other.app" }),
		"from another issuer":    sign(appleKid, func(c jwt.MapClaims) { c["iss"] = "https://evil.example" }),
		"expired":                sign(appleKid, func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() }),
		"no expiry":              sign(appleKid, func(c jwt.MapClaims) { delete(c, "exp") }),
		"no subject":             sign(appleKid, func(c jwt.MapClaims) { delete(c, "sub") }),
		"subject of wrong type":  sign(appleKid, func(c jwt.MapClaims) { c["sub"] = 42 }),
		"key apple never listed": sign("unknown-kid", nil),
		"no key id":              sign("", nil),
		"signed by another key":  forgedToken,
		"HMAC with the modulus":  hsToken,
		"alg none":               noneToken,
		"payload tampered":       good[:strings.LastIndex(good, ".")-2] + "AA" + good[strings.LastIndex(good, "."):],
		"truncated":              good[:len(good)/2],
		"not a token":            "not.a.jwt",
		"oversized junk":         strings.Repeat("A", 1<<20),
	}
	a, _ := newDownAuth(t, func(c *Config) { c.Apple = apple.config(t) })
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			code := "code " + name
			apple.grantToken(code, token)
			if sub, email, err := a.appleVerify(t.Context(), code); err == nil || sub != "" || email != "" {
				t.Fatalf("appleVerify = %q, %q, %v; want a refusal", sub, email, err)
			}
		})
	}
}

func TestAppleVerifyFailsWithoutAnIDToken(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"apple's error": "",
		"empty object":  `{}`,
		"malformed":     `{"id_token":"abc`,
		"wrong type":    `{"id_token":7}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			apple := newFakeApple(t)
			apple.tokenBody = body
			a, _ := newDownAuth(t, func(c *Config) { c.Apple = apple.config(t) })
			if _, _, err := a.appleVerify(t.Context(), "wrong-code"); err == nil || err.Error() != "no id_token" {
				t.Fatalf("appleVerify = %v, want no id_token", err)
			}
		})
	}
}

func TestAppleVerifyFailsBeforeCallingAppleWhenTheKeyFileIsUnusable(t *testing.T) {
	t.Parallel()
	apple := newFakeApple(t)
	apple.grant(t, "")
	cfg := apple.config(t)
	cfg.KeyFile = filepath.Join(t.TempDir(), "missing.p8")
	a, _ := newDownAuth(t, func(c *Config) { c.Apple = cfg })
	if _, _, err := a.appleVerify(t.Context(), "code-1"); err == nil {
		t.Fatal("appleVerify succeeded without a signing key")
	}
	apple.mu.Lock()
	defer apple.mu.Unlock()
	if len(apple.forms) != 0 {
		t.Fatal("Apple was called although no client secret could be signed")
	}
}

func TestAppleVerifyFailsWhenTheKeysCannotBeFetched(t *testing.T) {
	t.Parallel()
	apple := newFakeApple(t)
	apple.grant(t, "")
	apple.keysBody = "<html>"
	a, _ := newDownAuth(t, func(c *Config) { c.Apple = apple.config(t) })
	if _, _, err := a.appleVerify(t.Context(), "code-1"); err == nil {
		t.Fatal("appleVerify accepted a token it had no keys to check")
	}
}

func TestAppleCallbackRefusals(t *testing.T) {
	t.Parallel()
	apple := newFakeApple(t)
	apple.grant(t, "ada@example.com")
	a, h := newDownAuth(t, func(c *Config) { c.Apple = apple.config(t) })
	c := startApple(t, h, "")
	github := &http.Cookie{Name: "app_oauth", Value: a.newState(oauthState{provider: "github"})}

	t.Run("a state it did not issue", func(t *testing.T) {
		for name, tc := range map[string]struct {
			form   url.Values
			cookie *http.Cookie
		}{
			"no state":                           {url.Values{"code": {"code-1"}}, c},
			"forged state":                       {url.Values{"code": {"code-1"}, "state": {"forged"}}, c},
			"github's state":                     {url.Values{"code": {"code-1"}, "state": {github.Value}}, github},
			"state in the address, not the form": {url.Values{"code": {"code-1"}}, c},
		} {
			target := "/v1/auth/apple/callback"
			if name == "state in the address, not the form" {
				target += "?state=" + c.Value
			}
			rec := postForm(t, h, target, tc.form, tc.cookie)
			if got := authResult(t, rec); got != "error:start again" {
				t.Fatalf("%s: result = %q", name, got)
			}
		}
	})
	t.Run("no cookie", func(t *testing.T) {
		rec := postForm(t, h, "/v1/auth/apple/callback", url.Values{"code": {"code-1"}, "state": {c.Value}})
		if got := authResult(t, rec); got != "error:start again" {
			t.Fatalf("result = %q", got)
		}
	})
	t.Run("a body that is not a form", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/apple/callback", strings.NewReader("state=%zz"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(c)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := authResult(t, rec); got != "error:start again" {
			t.Fatalf("result = %q", got)
		}
	})
	t.Run("a code apple refuses", func(t *testing.T) {
		rec := postForm(t, h, "/v1/auth/apple/callback", url.Values{"code": {"wrong"}, "state": {c.Value}}, c)
		if got := authResult(t, rec); got != "error:Apple didn't sign you in" {
			t.Fatalf("result = %q", got)
		}
		again := postForm(t, h, "/v1/auth/apple/callback", url.Values{"code": {"code-1"}, "state": {c.Value}}, c)
		if got := authResult(t, again); got != "error:start again" {
			t.Fatalf("replayed state: result = %q", got)
		}
	})
	t.Run("nobody to sign in and nothing to claim", func(t *testing.T) {
		c := startApple(t, h, "?setup=wrong&native="+testScheme)
		rec := postForm(t, h, "/v1/auth/apple/callback", url.Values{"code": {"code-1"}, "state": {c.Value}}, c)
		q := nativeResult(t, rec)
		if q.Get("result") != "error:open the setup link the broker printed to claim this workspace" || q.Has("redeem") {
			t.Fatalf("query = %v", q)
		}
	})
}
