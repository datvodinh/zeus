package vault

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"example.com/app/broker/internal/metrics"
)

// Transit is a key in OpenBao's Transit engine. The key never leaves OpenBao: the broker sends a value to be
// sealed or opened, and OpenBao's audit log has every call. The sealed value stays in the broker's database.
type Transit struct {
	// Addr is OpenBao's address, e.g. http://openbao:8200.
	Addr string
	// TokenFile holds the broker's OpenBao token. It is read on every call, so a token the OpenBao Agent renews
	// or replaces is picked up without a restart.
	TokenFile string
	// Mount is where the Transit engine is mounted.
	Mount string
	// Key is the workspace's key. OpenBao makes it on first use.
	Key string
}

// transitPrefix starts every value Transit sealed ("vault:v1:…": OpenBao kept Vault's prefix).
const transitPrefix = "vault:v"

// isTransit says whether a stored value was sealed by Transit and not under the key file.
func isTransit(sealed []byte) bool { return bytes.HasPrefix(sealed, []byte(transitPrefix)) }

var transitClient = &http.Client{Timeout: 10 * time.Second, Transport: metrics.Calls("openbao", nil)}

// Seal seals one value bound to name, for a key file of the broker's that is kept sealed (lease.Sealer).
func (t *Transit) Seal(ctx context.Context, name string, plain []byte) ([]byte, error) {
	return t.seal(ctx, name, plain)
}

// Open opens a value Seal sealed under the same name.
func (t *Transit) Open(ctx context.Context, name string, sealed []byte) ([]byte, error) {
	return t.open(ctx, name, sealed)
}

func (t *Transit) seal(ctx context.Context, name string, plain []byte) ([]byte, error) {
	out, err := t.call(ctx, "encrypt", map[string]string{"plaintext": b64(plain), "associated_data": b64([]byte(name))})
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(out["ciphertext"], transitPrefix) {
		return nil, errors.New("openbao: no ciphertext in the answer")
	}
	return []byte(out["ciphertext"]), nil
}

func (t *Transit) open(ctx context.Context, name string, sealed []byte) ([]byte, error) {
	out, err := t.call(ctx, "decrypt", map[string]string{"ciphertext": string(sealed), "associated_data": b64([]byte(name))})
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(out["plaintext"])
}

// check seals and opens a value, so a wrong address, token or policy stops the broker at start and not at the
// first lease. It also makes the key.
func (t *Transit) check(ctx context.Context) error {
	const name, probe = "vault/check", "ok"
	sealed, err := t.seal(ctx, name, []byte(probe))
	if err != nil {
		return err
	}
	plain, err := t.open(ctx, name, sealed)
	if err != nil {
		return err
	}
	if string(plain) != probe {
		return errors.New("openbao: the key opened another value than it sealed")
	}
	return nil
}

// call posts one Transit operation on the key and returns the strings of the answer's data. An error never
// carries the request, which holds the value.
func (t *Transit) call(ctx context.Context, op string, in map[string]string) (map[string]string, error) {
	token, err := os.ReadFile(t.TokenFile)
	if err != nil {
		return nil, fmt.Errorf("openbao token: %w", err)
	}
	body, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	u := strings.TrimRight(t.Addr, "/") + "/v1/" + strings.Trim(t.Mount, "/") + "/" + op + "/" + url.PathEscape(t.Key)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Vault-Token", strings.TrimSpace(string(token)))
	req.Header.Set("Content-Type", "application/json")
	res, err := transitClient.Do(req)
	if err != nil {
		// A *url.Error names the URL only, never the body.
		return nil, fmt.Errorf("openbao %s: %w", op, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("openbao %s: %w", op, err)
	}
	var out struct {
		Data   map[string]any `json:"data"`
		Errors []string       `json:"errors"`
	}
	_ = json.Unmarshal(raw, &out)
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openbao %s: %s: %s", op, res.Status, strings.Join(out.Errors, "; "))
	}
	data := map[string]string{}
	for k, v := range out.Data {
		if s, ok := v.(string); ok {
			data[k] = s
		}
	}
	return data, nil
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
