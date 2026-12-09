package vault

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeBao is OpenBao's Transit engine as far as the vault uses it: encrypt and decrypt on one key, each value
// bound to the associated data it was sealed with.
type fakeBao struct {
	t   *testing.T
	srv *httptest.Server

	mu    sync.Mutex
	token string
	calls []string
	// override answers a request in place of the engine when it returns true.
	override func(w http.ResponseWriter, r *http.Request) bool
}

func newFakeBao(t *testing.T) *fakeBao {
	t.Helper()
	f := &fakeBao{t: t, token: "s.test-token"}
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
	return &Transit{Addr: f.srv.URL + "/", TokenFile: tokenFile, Mount: "/transit/", Key: "broker-ws1"}
}

func (f *fakeBao) set(fn func(f *fakeBao)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

// seen is the operations called so far, in order.
func (f *fakeBao) seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func refuse(w http.ResponseWriter, status int, why string) {
	answer(w, status, map[string]any{"errors": []string{why}})
}

type fakeSealed struct {
	AD    string `json:"ad"`
	Plain string `json:"pt"`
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
	var in map[string]string
	_ = json.NewDecoder(r.Body).Decode(&in)
	switch r.Method + " " + strings.TrimPrefix(r.URL.Path, "/v1/transit/") {
	case "POST encrypt/broker-ws1":
		f.calls = append(f.calls, "encrypt")
		b, _ := json.Marshal(fakeSealed{AD: in["associated_data"], Plain: in["plaintext"]})
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"ciphertext": "vault:v1:" + base64.StdEncoding.EncodeToString(b), "key_version": 1}})
	case "POST decrypt/broker-ws1":
		f.calls = append(f.calls, "decrypt")
		var s fakeSealed
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(in["ciphertext"], "vault:v1:"))
		if err != nil || json.Unmarshal(raw, &s) != nil || s.AD != in["associated_data"] {
			refuse(w, http.StatusBadRequest, "cipher: message authentication failed")
			return
		}
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"plaintext": s.Plain}})
	default:
		refuse(w, http.StatusNotFound, "unsupported path")
	}
}
