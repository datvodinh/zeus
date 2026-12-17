package content

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Claim is what a token opens: one version of one artifact of one project of one workspace, until it expires.
type Claim struct {
	Workspace string `json:"w"`
	Project   string `json:"p"`
	Name      string `json:"n"`
	Version   int32  `json:"v"`
	Expires   int64  `json:"e"`
}

// Signer signs and checks the tokens of every workspace of a broker. Its key lives in memory only: a broker that
// restarts makes the apps ask again. Each workspace signs with a key of its own, derived from it.
type Signer struct {
	key []byte
	now func() time.Time
}

func NewSigner() *Signer {
	k := make([]byte, 32)
	_, _ = rand.Read(k)
	return &Signer{key: k, now: time.Now}
}

var errToken = errors.New("no such page")

func (s *Signer) keyOf(workspace string) []byte {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte("artifact-content:" + workspace))
	return m.Sum(nil)
}

func (s *Signer) mac(workspace string, payload []byte) []byte {
	m := hmac.New(sha256.New, s.keyOf(workspace))
	m.Write(payload)
	return m.Sum(nil)
}

var enc = base64.RawURLEncoding

// Sign is the token for c.
func (s *Signer) Sign(c Claim) string {
	payload, _ := json.Marshal(c)
	return enc.EncodeToString(payload) + "." + enc.EncodeToString(s.mac(c.Workspace, payload))
}

// Check is the claim a token makes, when this broker signed it for that workspace and it has not expired.
func (s *Signer) Check(token string) (Claim, error) {
	var c Claim
	p, m, ok := strings.Cut(token, ".")
	if !ok || len(token) > 1024 {
		return c, errToken
	}
	payload, err := enc.DecodeString(p)
	if err != nil || json.Unmarshal(payload, &c) != nil || c.Workspace == "" {
		return c, errToken
	}
	got, err := enc.DecodeString(m)
	if err != nil || !hmac.Equal(got, s.mac(c.Workspace, payload)) {
		return Claim{}, errToken
	}
	if s.now().Unix() >= c.Expires {
		return Claim{}, errToken
	}
	return c, nil
}
