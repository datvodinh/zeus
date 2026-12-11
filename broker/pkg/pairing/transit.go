package pairing

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/app/broker/internal/metrics"
)

// Transit is a workspace's CA key in OpenBao's Transit engine. The key never leaves OpenBao: the broker builds a
// certificate or a relay token and OpenBao signs it, and OpenBao's audit log has every signature.
type Transit struct {
	// Addr is OpenBao's address, e.g. http://openbao:8200.
	Addr string
	// TokenFile holds the broker's OpenBao token. It is read on every call, so a token the OpenBao Agent renews
	// or replaces is picked up without a restart.
	TokenFile string
	// Mount is where the Transit engine is mounted.
	Mount string
	// Key is the workspace's CA key.
	Key string
}

var transitClient = &http.Client{Timeout: 10 * time.Second, Transport: metrics.Calls("openbao", nil)}

// signer returns the signer for the CA whose certificate is cert (nil for a CA not made yet). A key OpenBao does
// not have yet is made there, or, for a CA from before, taken in from keyPath. It signs once, so a wrong
// address, token or policy stops the broker at start and not at the first pairing.
func (t *Transit) signer(ctx context.Context, cert *x509.Certificate, keyPath string) (crypto.Signer, error) {
	var want ed25519.PublicKey
	if cert != nil {
		var ok bool
		if want, ok = cert.PublicKey.(ed25519.PublicKey); !ok {
			return nil, errors.New("ca.pem is not an Ed25519 certificate")
		}
	}
	version, pub, err := t.find(ctx, want)
	if err != nil {
		return nil, err
	}
	if version == 0 {
		if want == nil {
			err = t.post(ctx, "keys/"+url.PathEscape(t.Key), map[string]any{"type": "ed25519"}, nil)
		} else {
			err = t.adopt(ctx, want, keyPath)
		}
		if err != nil {
			return nil, err
		}
		if version, pub, err = t.find(ctx, want); err != nil {
			return nil, err
		}
		if version == 0 {
			return nil, fmt.Errorf("openbao: the key %s is not there after it was made", t.Key)
		}
	}
	k := &transitKey{t: t, version: version, pub: pub}
	const probe = "pairing/check\n"
	sig, err := k.Sign(nil, []byte(probe), crypto.Hash(0))
	if err != nil {
		return nil, err
	}
	if !ed25519.Verify(pub, []byte(probe), sig) {
		return nil, fmt.Errorf("openbao: the key %s signed with another key than it names", t.Key)
	}
	return k, nil
}

// adopt takes the CA key in the file at keyPath into OpenBao. The key crosses sealed for OpenBao's own wrapping
// key, so only OpenBao can open it.
func (t *Transit) adopt(ctx context.Context, want ed25519.PublicKey, keyPath string) error {
	priv, err := readKey(keyPath)
	if err != nil {
		return fmt.Errorf("the CA key is neither in OpenBao (%s) nor in the data folder: %w", t.Key, err)
	}
	if !want.Equal(priv.Public()) {
		return errors.New("ca.key is not the key ca.pem was made with")
	}
	var wk struct {
		PublicKey string `json:"public_key"`
	}
	if err := t.do(ctx, http.MethodGet, "wrapping_key", nil, &wk); err != nil {
		return err
	}
	blk, _ := pem.Decode([]byte(wk.PublicKey))
	if blk == nil {
		return errors.New("openbao: no wrapping key in the answer")
	}
	parsed, err := x509.ParsePKIXPublicKey(blk.Bytes)
	if err != nil {
		return fmt.Errorf("openbao: wrapping key: %w", err)
	}
	wrapping, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return errors.New("openbao: the wrapping key is not RSA")
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return err
	}
	once := make([]byte, 32)
	if _, err := rand.Read(once); err != nil {
		return err
	}
	block, err := aes.NewCipher(once)
	if err != nil {
		return err
	}
	sealedOnce, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, wrapping, once, nil)
	if err != nil {
		return err
	}
	return t.post(ctx, "keys/"+url.PathEscape(t.Key)+"/import", map[string]any{
		"type": "ed25519", "hash_function": "SHA256", "ciphertext": b64(append(sealedOnce, wrapPadded(block, der)...)),
		"exportable": false, "allow_plaintext_backup": false, "allow_rotation": false,
	}, nil)
}

// find returns the version of the key whose public half is want, or the latest version when want is nil.
// Version 0 means OpenBao has no such key yet.
func (t *Transit) find(ctx context.Context, want ed25519.PublicKey) (int, ed25519.PublicKey, error) {
	var out struct {
		Type          string `json:"type"`
		LatestVersion int    `json:"latest_version"`
		Keys          map[string]struct {
			PublicKey string `json:"public_key"`
		} `json:"keys"`
	}
	err := t.do(ctx, http.MethodGet, "keys/"+url.PathEscape(t.Key), nil, &out)
	if errors.Is(err, errNotFound) {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	if out.Type != "ed25519" {
		return 0, nil, fmt.Errorf("openbao: the key %s is %s, not ed25519", t.Key, out.Type)
	}
	for v := out.LatestVersion; v >= 1; v-- {
		pub, err := base64.StdEncoding.DecodeString(out.Keys[strconv.Itoa(v)].PublicKey)
		if err != nil || len(pub) != ed25519.PublicKeySize {
			continue
		}
		if want == nil || want.Equal(ed25519.PublicKey(pub)) {
			return v, pub, nil
		}
	}
	return 0, nil, fmt.Errorf("openbao: the key %s is not the one ca.pem was made with", t.Key)
}

func (t *Transit) post(ctx context.Context, path string, in map[string]any, out any) error {
	return t.do(ctx, http.MethodPost, path, in, out)
}

var errNotFound = errors.New("openbao: not found")

// do makes one call under the Transit mount and reads the answer's data into out. An error never carries the
// request, which may hold a key.
func (t *Transit) do(ctx context.Context, method, path string, in map[string]any, out any) error {
	token, err := os.ReadFile(t.TokenFile)
	if err != nil {
		return fmt.Errorf("openbao token: %w", err)
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	what, _, _ := strings.Cut(path, "/")
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(t.Addr, "/")+"/v1/"+strings.Trim(t.Mount, "/")+"/"+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Vault-Token", strings.TrimSpace(string(token)))
	req.Header.Set("Content-Type", "application/json")
	res, err := transitClient.Do(req)
	if err != nil {
		// A *url.Error names the URL only, never the body.
		return fmt.Errorf("openbao %s: %w", what, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("openbao %s: %w", what, err)
	}
	var ans struct {
		Data   json.RawMessage `json:"data"`
		Errors []string        `json:"errors"`
	}
	_ = json.Unmarshal(raw, &ans)
	switch {
	case res.StatusCode == http.StatusNotFound:
		return errNotFound
	case res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNoContent:
		return fmt.Errorf("openbao %s: %s: %s", what, res.Status, strings.Join(ans.Errors, "; "))
	}
	if out != nil && len(ans.Data) > 0 {
		return json.Unmarshal(ans.Data, out)
	}
	return nil
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// transitKey is the CA key as a signer: each signature is a call to OpenBao, with the version of the key the CA
// certificate names.
type transitKey struct {
	t       *Transit
	version int
	pub     ed25519.PublicKey
}

func (k *transitKey) Public() crypto.PublicKey { return k.pub }

// Sign signs the message itself, as Ed25519 does (opts must not ask for a hash).
func (k *transitKey) Sign(_ io.Reader, msg []byte, opts crypto.SignerOpts) ([]byte, error) {
	if opts != nil && opts.HashFunc() != crypto.Hash(0) {
		return nil, errors.New("the CA key signs messages, not hashes")
	}
	var out struct {
		Signature string `json:"signature"`
	}
	err := k.t.post(context.Background(), "sign/"+url.PathEscape(k.t.Key), map[string]any{"input": b64(msg), "key_version": k.version}, &out)
	if err != nil {
		return nil, err
	}
	// "vault:v<version>:<base64>": OpenBao kept Vault's prefix.
	parts := strings.SplitN(out.Signature, ":", 3)
	if len(parts) != 3 {
		return nil, errors.New("openbao: no signature in the answer")
	}
	sig, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, errors.New("openbao: the answer is not an Ed25519 signature")
	}
	return sig, nil
}
