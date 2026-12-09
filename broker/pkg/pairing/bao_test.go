package pairing

import (
	"crypto/aes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// wrappingKey is the RSA key every fake OpenBao wraps imports for; making one is slow, so they share it.
var wrappingKey = sync.OnceValue(func() *rsa.PrivateKey {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return k
})

// fakeBao is OpenBao's Transit engine as far as the CA uses it: one named Ed25519 key with versions.
type fakeBao struct {
	t     *testing.T
	srv   *httptest.Server
	token string

	mu       sync.Mutex
	versions []ed25519.PrivateKey
	keyType  string
	created  int
	imported int
	signed   []int
	// override answers a request in place of the engine when it returns true.
	override func(w http.ResponseWriter, r *http.Request) bool
}

func newFakeBao(t *testing.T) *fakeBao {
	t.Helper()
	f := &fakeBao{t: t, token: "s.test-token", keyType: "ed25519"}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

// transit is the client's view of the fake, with its token in a file under the test's folder.
func (f *fakeBao) transit() *Transit {
	f.t.Helper()
	tokenFile := filepath.Join(f.t.TempDir(), "token")
	if err := os.WriteFile(tokenFile, []byte(f.token+"\n"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	return &Transit{Addr: f.srv.URL + "/", TokenFile: tokenFile, Mount: "/transit/", Key: "ca-ws1"}
}

func (f *fakeBao) addVersion() {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		f.t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.versions = append(f.versions, priv)
}

func (f *fakeBao) counts() (created, imported int, signed []int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.created, f.imported, append([]int(nil), f.signed...)
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func refuse(w http.ResponseWriter, status int, why string) {
	answer(w, status, map[string]any{"errors": []string{why}})
}

func (f *fakeBao) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.override != nil && f.override(w, r) {
		return
	}
	if r.Header.Get("X-Vault-Token") != f.token {
		refuse(w, http.StatusForbidden, "permission denied")
		return
	}
	var in map[string]any
	if r.Method == http.MethodPost {
		_ = json.NewDecoder(r.Body).Decode(&in)
	}
	switch path := strings.TrimPrefix(r.URL.Path, "/v1/transit/"); {
	case path == "keys/ca-ws1" && r.Method == http.MethodGet:
		f.describe(w)
	case path == "keys/ca-ws1" && r.Method == http.MethodPost:
		_, priv, _ := ed25519.GenerateKey(rand.Reader)
		f.versions = append(f.versions, priv)
		f.created++
		w.WriteHeader(http.StatusNoContent)
	case path == "wrapping_key" && r.Method == http.MethodGet:
		der, _ := x509.MarshalPKIXPublicKey(&wrappingKey().PublicKey)
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"public_key": string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))}})
	case path == "keys/ca-ws1/import" && r.Method == http.MethodPost:
		f.takeIn(w, in)
	case path == "sign/ca-ws1" && r.Method == http.MethodPost:
		f.sign(w, in)
	default:
		refuse(w, http.StatusNotFound, "unsupported path")
	}
}

func (f *fakeBao) describe(w http.ResponseWriter) {
	if len(f.versions) == 0 {
		refuse(w, http.StatusNotFound, "no such key")
		return
	}
	keys := map[string]any{}
	for i, k := range f.versions {
		keys[strconv.Itoa(i+1)] = map[string]any{"public_key": base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey))}
	}
	answer(w, http.StatusOK, map[string]any{"data": map[string]any{"type": f.keyType, "latest_version": len(f.versions), "keys": keys}})
}

// takeIn opens an imported key as OpenBao does: the one-time AES key under RSA-OAEP, the key under AES-KWP.
func (f *fakeBao) takeIn(w http.ResponseWriter, in map[string]any) {
	if in["type"] != "ed25519" || in["hash_function"] != "SHA256" || in["exportable"] != false || in["allow_plaintext_backup"] != false {
		refuse(w, http.StatusBadRequest, "import must be a non-exportable ed25519 key wrapped with SHA256")
		return
	}
	ct, _ := in["ciphertext"].(string)
	raw, err := base64.StdEncoding.DecodeString(ct)
	size := wrappingKey().Size()
	if err != nil || len(raw) <= size {
		refuse(w, http.StatusBadRequest, "ciphertext too short")
		return
	}
	once, err := rsa.DecryptOAEP(sha256.New(), nil, wrappingKey(), raw[:size], nil)
	if err != nil {
		refuse(w, http.StatusBadRequest, "cannot open the one-time key")
		return
	}
	block, err := aes.NewCipher(once)
	if err != nil {
		refuse(w, http.StatusBadRequest, "one-time key is not an AES key")
		return
	}
	der, err := unwrapPadded(block, raw[size:])
	if err != nil {
		refuse(w, http.StatusBadRequest, err.Error())
		return
	}
	k, err := x509.ParsePKCS8PrivateKey(der)
	priv, ok := k.(ed25519.PrivateKey)
	if err != nil || !ok {
		refuse(w, http.StatusBadRequest, "not an ed25519 key in PKCS#8")
		return
	}
	f.versions = append(f.versions, priv)
	f.imported++
	w.WriteHeader(http.StatusNoContent)
}

func (f *fakeBao) sign(w http.ResponseWriter, in map[string]any) {
	v, _ := in["key_version"].(float64)
	input, _ := in["input"].(string)
	msg, err := base64.StdEncoding.DecodeString(input)
	if err != nil || int(v) < 1 || int(v) > len(f.versions) {
		refuse(w, http.StatusBadRequest, "bad sign request")
		return
	}
	f.signed = append(f.signed, int(v))
	sig := ed25519.Sign(f.versions[int(v)-1], msg)
	answer(w, http.StatusOK, map[string]any{"data": map[string]any{"signature": "vault:v" + strconv.Itoa(int(v)) + ":" + base64.StdEncoding.EncodeToString(sig)}})
}
