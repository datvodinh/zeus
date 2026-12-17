package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"example.com/app/shared/common/artifact"
)

// Run is what the tools need of a run: its working folder, the values it was given, and the machine's way to the
// broker (proto/openapi/daemon.yaml, /v1/artifacts/{run}).
type Run struct {
	ID, Dir string
	Known   [][]byte
	Client  *http.Client
	Base    string
}

type publishArgs struct {
	Path     string `json:"path"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Artifact string `json:"artifact"`
	Base     any    `json:"base"`
	Note     string `json:"note"`
}

// baseOf takes a version as an agent writes it: 3, "3" or "v3".
func baseOf(v any) (int, bool) {
	switch b := v.(type) {
	case float64:
		return int(b), b == float64(int(b)) && b >= 1
	case string:
		n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(b), "v"))
		return n, err == nil && n >= 1
	}
	return 0, false
}

func (r Run) url(suffix string, q url.Values) string {
	u := strings.TrimRight(r.Base, "/") + "/v1/artifacts/" + url.PathEscape(r.ID) + suffix
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

// answer is the body of a 200, or an error with the project's words for any other status.
func answer(res *http.Response) ([]byte, error) {
	b, _ := io.ReadAll(io.LimitReader(res.Body, artifact.MaxBundle+1))
	if res.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(b))
		if res.StatusCode == http.StatusNotFound && msg == "404 page not found" {
			msg = "the project's computer does not take artifacts yet: its daemon needs an update"
		}
		return nil, errors.New(msg)
	}
	return b, nil
}

// Publish checks the folder (the publish gate) and sends it as the artifact's next version.
func (r Run) Publish(ctx context.Context, raw json.RawMessage) (string, error) {
	var a publishArgs
	if err := json.Unmarshal(raw, &a); err != nil {
		return "", errors.New("the arguments are not JSON")
	}
	if !artifact.KnownKind(a.Kind) {
		return "", fmt.Errorf("kind is one of %s: doc for Markdown, html for a page that runs, deck, table, chart, diagram or media for their JSON", strings.Join(artifact.Kinds, ", "))
	}
	folder, files, err := Collect(r.Dir, a.Path)
	if err != nil {
		return "", err
	}
	paths := make([]string, 0, len(files))
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	entry, err := artifact.Entry(a.Kind, paths)
	if err != nil {
		return "", err
	}
	if err := artifact.CheckKind(a.Kind, entry, files); err != nil {
		return "", err
	}
	if s := artifact.FindSecret(files, r.Known); s != nil {
		return "", s
	}
	q := url.Values{"kind": {a.Kind}}
	for k, v := range map[string]string{"title": a.Title, "note": a.Note, "folder": folder, "artifact": a.Artifact} {
		if v = strings.TrimSpace(v); v != "" {
			q.Set(k, v)
		}
	}
	if a.Artifact != "" {
		n, ok := baseOf(a.Base)
		if !ok {
			return "", errors.New("base is the version your change was made from: artifact_list shows the live one")
		}
		q.Set("base", strconv.Itoa(n))
	}
	var body bytes.Buffer
	if err := artifact.WriteTar(&body, files); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, r.url("", q), &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-tar")
	res, err := r.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("the project did not answer: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := answer(res)
	return string(b), err
}

// List is the project's artifacts.
func (r Run) List(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url("", nil), nil)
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

// Get writes a version's files into artifacts/<name>/ of the run's folder, to change them and publish the next.
func (r Run) Get(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		Artifact string `json:"artifact"`
		Version  any    `json:"version"`
	}
	if err := json.Unmarshal(raw, &a); err != nil || !artifact.ValidName(a.Artifact) {
		return "", errors.New("artifact is an artifact's name, as artifact_list shows it")
	}
	q := url.Values{"artifact": {a.Artifact}}
	if n, ok := baseOf(a.Version); ok {
		q.Set("version", strconv.Itoa(n))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url("/files", q), nil)
	if err != nil {
		return "", err
	}
	res, err := r.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("the project did not answer: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := answer(res)
	if err != nil {
		return "", err
	}
	var meta struct {
		Artifact string `json:"artifact"`
		Version  int    `json:"version"`
		Kind     string `json:"kind"`
		Title    string `json:"title"`
		Entry    string `json:"entry"`
	}
	_ = json.Unmarshal([]byte(res.Header.Get("X-Artifact")), &meta)
	files, err := artifact.ReadTar(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	folder := "artifacts/" + a.Artifact
	if err := Write(r.Dir, folder, files); err != nil {
		return "", err
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Path)
	}
	out, _ := json.Marshal(map[string]any{
		"artifact": a.Artifact, "version": meta.Version, "kind": meta.Kind, "title": meta.Title, "folder": folder, "files": names,
		"next": fmt.Sprintf("change the files in %s, then artifact_publish with path %q, kind %q, artifact %q and base %d", folder, folder, meta.Kind, a.Artifact, meta.Version),
	})
	return string(out), nil
}
