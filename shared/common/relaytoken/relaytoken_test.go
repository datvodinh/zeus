package relaytoken

import (
	"crypto"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

var at = time.UnixMilli(1_800_000_000_000)

func claims(call []byte) Claims {
	return Claims{ID: "t1", User: "u1", Machine: "m1", Project: "p1", Sum: Sum(call), ExpMs: at.Add(Life).UnixMilli()}
}

func key(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestSumIsTheHexSHA256OfTheCall(t *testing.T) {
	t.Parallel()
	if got := Sum(nil); got != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("Sum(nil) = %s", got)
	}
	if Sum([]byte("a")) == Sum([]byte("b")) {
		t.Fatal("two calls have one sum")
	}
}

func TestSignedTokenVerifiesAndCarriesItsClaims(t *testing.T) {
	t.Parallel()
	pub, priv := key(t)
	want := claims([]byte("call"))
	tok, err := Sign(priv, want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(pub, tok)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("claims = %+v, want %+v", got, want)
	}
	if err := got.Check("m1", []byte("call"), at); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

type failing struct{ ed25519.PrivateKey }

func (failing) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	return nil, errors.New("vault is sealed")
}

func TestSignPassesOnTheSignersFailure(t *testing.T) {
	t.Parallel()
	tok, err := Sign(failing{}, claims(nil))
	if err == nil || tok != "" {
		t.Fatalf("Sign = %q, %v", tok, err)
	}
}

func TestVerifyRefusesTokensItDidNotSign(t *testing.T) {
	t.Parallel()
	pub, priv := key(t)
	otherPub, otherPriv := key(t)
	tok, err := Sign(priv, claims([]byte("call")))
	if err != nil {
		t.Fatal(err)
	}
	body, sig, _ := strings.Cut(tok, ".")
	forged, _ := Sign(otherPriv, claims([]byte("call")))
	otherBody := base64.RawURLEncoding.EncodeToString([]byte(`{"id":"t1","user":"root","machine":"m1"}`))
	// A certificate-style signature over the bare claims, without the token's domain, must not pass.
	raw, _ := base64.RawURLEncoding.DecodeString(body)
	bare := base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, raw))
	notJSON := []byte("not json")
	signedJunk := base64.RawURLEncoding.EncodeToString(notJSON) + "." +
		base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, append([]byte("relay-token-v1\n"), notJSON...)))

	cases := []struct {
		name, token string
		pub         ed25519.PublicKey
		want        string
	}{
		{"empty", "", pub, "not a relay token"},
		{"no dot", body, pub, "not a relay token"},
		{"body not base64", "***." + sig, pub, "not a relay token"},
		{"signature not base64", body + ".***", pub, "signature is wrong"},
		{"empty signature", body + ".", pub, "signature is wrong"},
		{"truncated signature", body + "." + sig[:len(sig)-4], pub, "signature is wrong"},
		{"another key's token", forged, pub, "signature is wrong"},
		{"checked with another key", tok, otherPub, "signature is wrong"},
		{"changed claims", otherBody + "." + sig, pub, "signature is wrong"},
		{"signature without the domain", body + "." + bare, pub, "signature is wrong"},
		{"key of the wrong length", tok, pub[:16], "signature is wrong"},
		{"no key", tok, nil, "signature is wrong"},
		{"padded base64", body + "==." + sig, pub, "not a relay token"},
		{"extra part", tok + ".x", pub, "signature is wrong"},
		{"signed bytes that are not claims", signedJunk, pub, "not a relay token"},
		{"oversized", strings.Repeat("A", 1<<20) + "." + sig, pub, "signature is wrong"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := Verify(tc.pub, tc.token)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Verify = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestCheckRefusesClaimsThatDoNotFitTheCall(t *testing.T) {
	t.Parallel()
	call := []byte("call")
	cases := []struct {
		name    string
		edit    func(c *Claims)
		machine string
		call    []byte
		now     time.Time
		want    string
	}{
		{"no id", func(c *Claims) { c.ID = "" }, "m1", call, at, "names no one"},
		{"no user", func(c *Claims) { c.User = "" }, "m1", call, at, "names no one"},
		{"another computer", nil, "m2", call, at, "another computer"},
		{"no computer named", func(c *Claims) { c.Machine = "" }, "m1", call, at, "another computer"},
		{"another call", nil, "m1", []byte("other"), at, "another call"},
		{"one byte more", nil, "m1", []byte("call "), at, "another call"},
		{"ran out a millisecond ago", nil, "m1", call, at.Add(Life + time.Millisecond), "ran out"},
		{"lasts more than twice the life", func(c *Claims) { c.ExpMs = at.Add(2*Life + time.Millisecond).UnixMilli() }, "m1", call, at, "lasts too long"},
		{"no expiry", func(c *Claims) { c.ExpMs = 0 }, "m1", call, at, "ran out"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := claims(call)
			if tc.edit != nil {
				tc.edit(&c)
			}
			err := c.Check(tc.machine, tc.call, tc.now)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Check = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestCheckAllowsTheEdgesOfTheTokensLife(t *testing.T) {
	t.Parallel()
	call := []byte("call")
	c := claims(call)
	if err := c.Check("m1", call, at.Add(Life)); err != nil {
		t.Fatalf("at the moment it runs out: %v", err)
	}
	c.ExpMs = at.Add(2 * Life).UnixMilli()
	if err := c.Check("m1", call, at); err != nil {
		t.Fatalf("lasting exactly twice the life: %v", err)
	}
}
