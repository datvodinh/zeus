// Package relaytoken is the token the broker signs for one relayed call: who asks, which computer may
// answer, for which project and for which exact call bytes. A computer checks it with the broker CA's public key it
// pinned at pairing, so a call that reaches it over the relay carries proof that a signed-in owner made it.
package relaytoken

import (
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Life is how long a token is good for. The clocks of the broker and the computer may differ by less than this.
const Life = 2 * time.Minute

// domain keeps a token's signature apart from everything else the CA key signs (certificates).
const domain = "relay-token-v1\n"

// Claims are what a token says.
type Claims struct {
	// ID names this token; a computer answers each one once.
	ID string `json:"id"`
	// User is who asked.
	User string `json:"user"`
	// Machine is the only computer that may answer.
	Machine string `json:"machine"`
	Project string `json:"project"`
	// Sum is the SHA-256 of the call's bytes, in hex.
	Sum string `json:"sum"`
	// ExpMs is when the token runs out, in Unix milliseconds.
	ExpMs int64 `json:"exp_ms"`
	// Stepped says the person confirmed with their passkey a moment ago, as the broker saw when it signed. The
	// computer holds no sessions, so this is how it knows.
	Stepped bool `json:"stepped,omitempty"`
}

// Sum is the SHA-256 of a call's bytes, in hex.
func Sum(call []byte) string {
	h := sha256.Sum256(call)
	return hex.EncodeToString(h[:])
}

// Sign makes the token for the claims: the claims and their signature, each in base64url, joined by a dot. The
// key is an Ed25519 signer: the CA key itself, or the one that asks OpenBao to sign with it.
func Sign(key crypto.Signer, c Claims) (string, error) {
	body, _ := json.Marshal(c)
	sig, err := key.Sign(nil, append([]byte(domain), body...), crypto.Hash(0))
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// Verify checks the signature and returns the claims. It does not check what they say: Check does.
func Verify(pub ed25519.PublicKey, token string) (Claims, error) {
	var c Claims
	b, s, ok := strings.Cut(token, ".")
	if !ok {
		return c, errors.New("not a relay token")
	}
	body, err := base64.RawURLEncoding.DecodeString(b)
	if err != nil {
		return c, errors.New("not a relay token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, append([]byte(domain), body...), sig) {
		return c, errors.New("the relay token's signature is wrong")
	}
	if err := json.Unmarshal(body, &c); err != nil {
		return c, errors.New("not a relay token")
	}
	return c, nil
}

// Check says whether the claims allow this computer to answer this call now.
func (c Claims) Check(machine string, call []byte, now time.Time) error {
	switch {
	case c.ID == "" || c.User == "":
		return errors.New("the relay token names no one")
	case c.Machine != machine:
		return errors.New("the relay token is for another computer")
	case c.Sum != Sum(call):
		return errors.New("the relay token is for another call")
	case now.UnixMilli() > c.ExpMs:
		return errors.New("the relay token ran out")
	case c.ExpMs-now.UnixMilli() > 2*Life.Milliseconds():
		return errors.New("the relay token lasts too long")
	}
	return nil
}
