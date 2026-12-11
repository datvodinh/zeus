package stack

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/fxamacker/cbor/v2"
)

// Passkey is a software authenticator holding one discoverable credential, like a browser's virtual authenticator.
type Passkey struct {
	key    *ecdsa.PrivateKey
	id     []byte
	user   []byte
	rpID   string
	origin string
	count  uint32
}

// NewPasskey makes an empty authenticator for an origin.
func NewPasskey(rpID, origin string) *Passkey {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &Passkey{key: k, id: id, rpID: rpID, origin: origin}
}

var b64 = base64.RawURLEncoding

func unb64(s string) []byte {
	if b, err := b64.DecodeString(s); err == nil {
		return b
	}
	b, _ := base64.StdEncoding.DecodeString(s)
	return b
}

func (p *Passkey) clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": p.origin, "crossOrigin": false})
	return b
}

func (p *Passkey) authData(attested bool) []byte {
	var buf bytes.Buffer
	h := sha256.Sum256([]byte(p.rpID))
	buf.Write(h[:])
	flags := byte(0x01 | 0x04) // user present, user verified
	if attested {
		flags |= 0x40
	}
	buf.WriteByte(flags)
	p.count++
	_ = binary.Write(&buf, binary.BigEndian, p.count)
	if attested {
		buf.Write(make([]byte, 16)) // aaguid
		_ = binary.Write(&buf, binary.BigEndian, uint16(len(p.id)))
		buf.Write(p.id)
		x := p.key.X.FillBytes(make([]byte, 32))
		y := p.key.Y.FillBytes(make([]byte, 32))
		cose, _ := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
		buf.Write(cose)
	}
	return buf.Bytes()
}

// Create answers navigator.credentials.create options (JSON from register/begin).
func (p *Passkey) Create(options []byte) ([]byte, error) {
	var o struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
			User      struct {
				ID string `json:"id"`
			} `json:"user"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(options, &o); err != nil {
		return nil, err
	}
	p.user = unb64(o.PublicKey.User.ID)
	cd := p.clientData("webauthn.create", o.PublicKey.Challenge)
	att, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": p.authData(true)})
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{
		"id": b64.EncodeToString(p.id), "rawId": b64.EncodeToString(p.id), "type": "public-key",
		"response":                map[string]any{"clientDataJSON": b64.EncodeToString(cd), "attestationObject": b64.EncodeToString(att), "transports": []string{"internal"}},
		"authenticatorAttachment": "platform", "clientExtensionResults": map[string]any{},
	})
}

// Get answers navigator.credentials.get options (JSON from login/begin).
func (p *Passkey) Get(options []byte) ([]byte, error) {
	var o struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(options, &o); err != nil {
		return nil, err
	}
	if p.user == nil {
		return nil, errors.New("no credential")
	}
	cd := p.clientData("webauthn.get", o.PublicKey.Challenge)
	ad := p.authData(false)
	ch := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte(nil), ad...), ch[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, digest[:])
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{
		"id": b64.EncodeToString(p.id), "rawId": b64.EncodeToString(p.id), "type": "public-key",
		"response":                map[string]any{"clientDataJSON": b64.EncodeToString(cd), "authenticatorData": b64.EncodeToString(ad), "signature": b64.EncodeToString(sig), "userHandle": b64.EncodeToString(p.user)},
		"authenticatorAttachment": "platform", "clientExtensionResults": map[string]any{},
	})
}

// StepUp confirms with the browser's passkey on its session, good for two minutes.
func (br *Browser) StepUp() {
	br.t.Helper()
	if br.b != nil && br.b.StepUpBy != nil {
		br.b.StepUpBy()
		return
	}
	if err := br.TryStepUp(); err != nil {
		br.t.Fatal(err)
	}
}

// TryStepUp is StepUp that returns its error. A browser whose passkey was never created has nothing to confirm
// with, and a person with no passkey needs no step-up, so it does nothing.
func (br *Browser) TryStepUp() error {
	if !br.Passkey.Created() {
		return nil
	}
	st, body := br.Post("/v1/auth/stepup/begin", nil)
	if st != 200 {
		return fmt.Errorf("step-up begin %d %s", st, body)
	}
	cred, err := br.Passkey.Get(body)
	if err != nil {
		return err
	}
	if st, body := br.Post("/v1/auth/stepup/finish", json.RawMessage(cred)); st != 200 {
		return fmt.Errorf("step-up finish %d %s", st, body)
	}
	return nil
}

// Created says the authenticator holds a credential: a passkey was registered with it.
func (p *Passkey) Created() bool { return p != nil && p.user != nil }

// Forged is another key that claims this credential and its person, as a copied credential id would.
func (p *Passkey) Forged() *Passkey {
	f := NewPasskey(p.rpID, p.origin)
	f.id, f.user = p.id, p.user
	return f
}
