package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"example.com/app/shared/common/artifact"
)

// Comments are the comments people left on one of the project's artifacts, each with its answers.
func (r Run) Comments(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Artifact string `json:"artifact"`
	}
	if err := json.Unmarshal(raw, &a); err != nil || !artifact.ValidName(a.Artifact) {
		return "", errors.New("artifact is an artifact's name, as artifact_list shows it")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url("/comments", url.Values{"artifact": {a.Artifact}}), nil)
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

// Reply answers a comment on one of the thread's own artifacts.
func (r Run) Reply(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Comment string `json:"comment"`
		Text    string `json:"text"`
	}
	if err := json.Unmarshal(raw, &a); err != nil || strings.TrimSpace(a.Comment) == "" || strings.TrimSpace(a.Text) == "" {
		return "", errors.New("comment is the comment's id, as artifact_comments shows it, and text your answer")
	}
	body, _ := json.Marshal(a)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url("/comments", nil), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := r.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("the project did not answer: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := answer(res)
	return string(b), err
}
