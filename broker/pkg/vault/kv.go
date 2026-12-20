package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
)

// KV is a workspace's part of OpenBao's key-value store (KV v2): each connector one secret, a map of its variables,
// written whole and versioned by OpenBao. The values are only here; Postgres keeps names and hints.
type KV struct {
	// Addr is OpenBao's address, e.g. http://openbao:8200.
	Addr string
	// TokenFile holds the broker's OpenBao token, read on every call.
	TokenFile string
	// Mount is where the KV v2 engine is mounted (secret).
	Mount string
	// Prefix is the workspace's folder in it (workspaces/<id>).
	Prefix string
}

// full is p under the workspace's folder, refused when it would leave it.
func (k *KV) full(p string) (string, error) {
	clean := path.Clean("/" + p)
	if p == "" || strings.HasPrefix(p, "/") || clean != "/"+p {
		return "", fmt.Errorf("openbao: %q is not a path in the workspace", p)
	}
	return strings.Trim(k.Prefix, "/") + clean, nil
}

// Put writes the secret at p whole: a key left out of values is gone from the newest version.
func (k *KV) Put(ctx context.Context, p string, values map[string]string) error {
	full, err := k.full(p)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"data": values})
	if err != nil {
		return err
	}
	_, _, err = k.call(ctx, http.MethodPost, "data/"+full, body)
	return err
}

// ErrChanged is a write refused because the secret is no longer at the version it was read at: someone else wrote it
// between the two.
var ErrChanged = errors.New("openbao: the secret changed since it was read")

// Get reads the newest version of the secret at p; nil and no error when there is none.
func (k *KV) Get(ctx context.Context, p string) (map[string]string, error) {
	m, _, err := k.GetAt(ctx, p)
	return m, err
}

// GetAt reads the newest version of the secret at p and its number, for PutAt; nil and 0 when there is none.
func (k *KV) GetAt(ctx context.Context, p string) (map[string]string, int, error) {
	full, err := k.full(p)
	if err != nil {
		return nil, 0, err
	}
	raw, status, err := k.call(ctx, http.MethodGet, "data/"+full, nil)
	if status == http.StatusNotFound {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var out struct {
		Data struct {
			Data     map[string]string `json:"data"`
			Metadata struct {
				Version int `json:"version"`
			} `json:"metadata"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, 0, errors.New("openbao: the answer is not a key-value secret")
	}
	if out.Data.Data == nil {
		return nil, out.Data.Metadata.Version, nil
	}
	return out.Data.Data, out.Data.Metadata.Version, nil
}

// PutAt writes the secret at p whole, only if it is still at version (0: only if there is none), so two writers that
// read the same version never both write: the second gets ErrChanged.
func (k *KV) PutAt(ctx context.Context, p string, values map[string]string, version int) error {
	full, err := k.full(p)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"data": values, "options": map[string]int{"cas": version}})
	if err != nil {
		return err
	}
	_, status, err := k.call(ctx, http.MethodPost, "data/"+full, body)
	if err != nil && status == http.StatusBadRequest && strings.Contains(err.Error(), "check-and-set") {
		return ErrChanged
	}
	return err
}

// Delete removes the secret at p with every version it had.
func (k *KV) Delete(ctx context.Context, p string) error {
	full, err := k.full(p)
	if err != nil {
		return err
	}
	_, status, err := k.call(ctx, http.MethodDelete, "metadata/"+full, nil)
	if status == http.StatusNotFound {
		return nil
	}
	return err
}

// PatchBroker merges values into the broker's own settings (secret/broker, outside every workspace's folder),
// leaving the other keys as they are. It is how the broker keeps the GitHub App it was just given; the broker's
// policy allows nothing else there but reading.
func (k *KV) PatchBroker(ctx context.Context, values map[string]string) error {
	body, err := json.Marshal(map[string]any{"data": values})
	if err != nil {
		return err
	}
	_, _, err = k.send(ctx, http.MethodPatch, "data/broker", body, "application/merge-patch+json")
	return err
}

// CanPatchBroker says whether the broker's policy lets it patch its own settings, asked of OpenBao before anything
// that cannot be undone, such as sending someone to GitHub to make an App whose key would have nowhere to go.
func (k *KV) CanPatchBroker(ctx context.Context) error {
	mount := strings.Trim(k.Mount, "/")
	path := mount + "/data/broker"
	body, err := json.Marshal(map[string]any{"paths": []string{path}})
	if err != nil {
		return err
	}
	raw, _, err := k.send(ctx, http.MethodPost, "sys/capabilities-self", body, "application/json")
	if err != nil {
		return err
	}
	var out struct {
		Capabilities map[string][]string `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return errors.New("openbao: the answer is not a list of capabilities")
	}
	for _, c := range out.Capabilities[path] {
		if c == "patch" || c == "root" {
			return nil
		}
	}
	return errors.New("openbao: the broker's policy does not let it patch secret/broker")
}

// Check writes and reads a probe, so a wrong address, token or policy stops the broker at start and not at the
// first lease.
func (k *KV) Check(ctx context.Context) error {
	if err := k.Put(ctx, "check", map[string]string{"ok": "ok"}); err != nil {
		return err
	}
	got, err := k.Get(ctx, "check")
	if err != nil {
		return err
	}
	if got["ok"] != "ok" {
		return errors.New("openbao: the key-value store gave back another value than it was given")
	}
	return nil
}

// escaped is p with each part escaped, so a name holding ?, # or % is a secret of its own and not part of another's
// address.
func escaped(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

// call sends one request to the engine. An error never carries the request, which holds values.
func (k *KV) call(ctx context.Context, method, p string, body []byte) ([]byte, int, error) {
	return k.send(ctx, method, p, body, "application/json")
}

func (k *KV) send(ctx context.Context, method, p string, body []byte, contentType string) ([]byte, int, error) {
	token, err := os.ReadFile(k.TokenFile)
	if err != nil {
		return nil, 0, fmt.Errorf("openbao token: %w", err)
	}
	u := strings.TrimRight(k.Addr, "/") + "/v1/" + strings.Trim(k.Mount, "/") + "/" + escaped(p)
	if strings.HasPrefix(p, "sys/") {
		u = strings.TrimRight(k.Addr, "/") + "/v1/" + p
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("X-Vault-Token", strings.TrimSpace(string(token)))
	req.Header.Set("Content-Type", contentType)
	res, err := transitClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("openbao kv: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, res.StatusCode, fmt.Errorf("openbao kv: %w", err)
	}
	if res.StatusCode/100 != 2 {
		var out struct {
			Errors []string `json:"errors"`
		}
		_ = json.Unmarshal(raw, &out)
		return nil, res.StatusCode, fmt.Errorf("openbao kv %s: %s: %s", strings.ToLower(method), res.Status, strings.Join(out.Errors, "; "))
	}
	return raw, res.StatusCode, nil
}
