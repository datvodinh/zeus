// Package baotest is OpenBao's key-value store (KV v2) as far as the broker uses it, for tests: write a secret
// whole, read its newest version, delete it with every version.
package baotest

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Token is the one token the fake takes.
const Token = "s.test-token"

// KV is a fake KV v2 engine mounted at secret/.
type KV struct {
	URL       string
	TokenFile string

	mu      sync.Mutex
	secrets map[string]map[string]string
	// versions is each path's newest version, as KV v2 counts them: 0 for none, back to 0 when deleted.
	versions map[string]int
	// afterRead runs once, after the next read of its path has been answered: another writer in between.
	afterRead map[string]func()
	noPatch   bool
	writes    int
	// Down makes every call fail as an unreachable store would.
	down bool
}

// New starts a fake and writes its token to a file under the test's folder.
func New(t testing.TB) *KV {
	t.Helper()
	k := &KV{secrets: map[string]map[string]string{}, versions: map[string]int{}, afterRead: map[string]func(){}}
	srv := httptest.NewServer(http.HandlerFunc(k.serve))
	t.Cleanup(srv.Close)
	k.URL = srv.URL
	k.TokenFile = filepath.Join(t.TempDir(), "bao-token")
	if err := os.WriteFile(k.TokenFile, []byte(Token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return k
}

// Secret is what the store holds at path (under secret/), nil when nothing.
func (k *KV) Secret(path string) map[string]string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.secrets[path]
}

// Paths is every path that holds a secret.
func (k *KV) Paths() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := make([]string, 0, len(k.secrets))
	for p := range k.secrets {
		out = append(out, p)
	}
	return out
}

// Writes is how many secrets were written.
func (k *KV) Writes() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.writes
}

// Write puts a secret at path (under secret/) as another client would, a new version.
func (k *KV) Write(path string, values map[string]string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.secrets[path] = values
	k.versions[path]++
	k.writes++
}

// AfterNextRead runs f once, right after the next read of path is answered and before its reader goes on.
func (k *KV) AfterNextRead(path string, f func()) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.afterRead[path] = f
}

// SetReadOnlyBroker makes the policy the broker's own, which lets it read secret/broker but not patch it.
func (k *KV) SetReadOnlyBroker(on bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.noPatch = on
}

// SetDown makes the store refuse every call, or answer again.
func (k *KV) SetDown(down bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.down = down
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (k *KV) serve(w http.ResponseWriter, r *http.Request) {
	var after func()
	defer func() {
		if after != nil {
			after()
		}
	}()
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.down {
		answer(w, http.StatusServiceUnavailable, map[string]any{"errors": []string{"Vault is sealed"}})
		return
	}
	if r.Header.Get("X-Vault-Token") != Token {
		answer(w, http.StatusForbidden, map[string]any{"errors": []string{"permission denied"}})
		return
	}
	if r.URL.Path == "/v1/sys/capabilities-self" {
		var in struct {
			Paths []string `json:"paths"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		caps := []string{"read"}
		if !k.noPatch {
			caps = append(caps, "patch")
		}
		data := map[string]any{}
		for _, p := range in.Paths {
			data[p] = caps
		}
		answer(w, http.StatusOK, map[string]any{"data": data})
		return
	}
	if path, ok := strings.CutPrefix(r.URL.Path, "/v1/secret/metadata/"); ok && r.Method == http.MethodDelete {
		delete(k.secrets, path)
		delete(k.versions, path)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	path, ok := strings.CutPrefix(r.URL.Path, "/v1/secret/data/")
	if !ok {
		answer(w, http.StatusNotFound, map[string]any{"errors": []string{"no handler for route"}})
		return
	}
	switch r.Method {
	case http.MethodGet:
		s, ok := k.secrets[path]
		if !ok {
			answer(w, http.StatusNotFound, map[string]any{"errors": []string{}})
			return
		}
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"data": s, "metadata": map[string]any{"version": k.versions[path]}}})
		after = k.afterRead[path]
		delete(k.afterRead, path)
	case http.MethodPost, http.MethodPut:
		var in struct {
			Data    map[string]string `json:"data"`
			Options struct {
				CAS *int `json:"cas"`
			} `json:"options"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			answer(w, http.StatusBadRequest, map[string]any{"errors": []string{err.Error()}})
			return
		}
		if in.Options.CAS != nil && *in.Options.CAS != k.versions[path] {
			answer(w, http.StatusBadRequest, map[string]any{"errors": []string{"check-and-set parameter did not match the current version"}})
			return
		}
		k.secrets[path] = in.Data
		k.versions[path]++
		k.writes++
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"version": k.versions[path]}})
	case http.MethodPatch:
		if k.noPatch {
			answer(w, http.StatusForbidden, map[string]any{"errors": []string{"permission denied"}})
			return
		}
		var in struct {
			Data map[string]string `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || r.Header.Get("Content-Type") != "application/merge-patch+json" {
			answer(w, http.StatusBadRequest, map[string]any{"errors": []string{"not a merge patch"}})
			return
		}
		merged := map[string]string{}
		maps.Copy(merged, k.secrets[path])
		maps.Copy(merged, in.Data)
		k.secrets[path] = merged
		k.versions[path]++
		k.writes++
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"version": k.versions[path]}})
	default:
		answer(w, http.StatusMethodNotAllowed, map[string]any{"errors": []string{"unsupported operation"}})
	}
}
