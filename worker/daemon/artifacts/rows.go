package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"example.com/app/shared/common/artifact"
)

// Rows reads a page's data, or changes it (set, delete) when the thread made the page.
func (r Run) Rows(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Artifact string                     `json:"artifact"`
		Set      map[string]json.RawMessage `json:"set,omitempty"`
		Delete   []string                   `json:"delete,omitempty"`
	}
	if err := json.Unmarshal(raw, &a); err != nil || !artifact.ValidName(a.Artifact) {
		return "", errors.New("artifact is an artifact's name, as artifact_list shows it; set is an object of key: value, delete a list of keys")
	}
	var req *http.Request
	var err error
	if len(a.Set) == 0 && len(a.Delete) == 0 {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, r.url("/rows", url.Values{"artifact": {a.Artifact}}), nil)
	} else {
		body, _ := json.Marshal(a)
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, r.url("/rows", nil), bytes.NewReader(body))
		if req != nil {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	if err != nil {
		return "", err
	}
	res, err := r.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("the project did not answer: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := answer(res)
	return string(b), err
}
