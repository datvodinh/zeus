package workspaces

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/broker/internal/gateway/editor"
)

func gated(t *testing.T, editorURL string) http.Handler {
	t.Helper()
	hub, err := editor.New(editor.Config{URL: editorURL, AppURL: "https://app.example"}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("editor: %v", err)
	}
	h := &Host{editors: hub}
	return h.editorGate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "the app") }))
}

func TestEditorGateKeepsTheEditorsOriginApartFromTheApps(t *testing.T) {
	t.Parallel()
	gate := gated(t, "https://editor.example")
	cases := []struct {
		name, method, host, origin, path string
		status                           int
		says                             string
	}{
		{"the app's own page", http.MethodGet, "app.example", "", "/v1/health", http.StatusOK, "the app"},
		{"the app calling itself", http.MethodPost, "app.example", "https://app.example", "/v1/x", http.StatusOK, "the app"},
		{"another site", http.MethodPost, "app.example", "https://other.example", "/v1/x", http.StatusOK, "the app"},
		{"the editor's host gets no API", http.MethodGet, "editor.example", "", "/v1/health", http.StatusNotFound, "no such editor"},
		{"the editor's host gets no sign-in", http.MethodPost, "EDITOR.example", "", "/v1/auth/login/begin", http.StatusNotFound, "no such editor"},
		{"the editor's host gets no web app", http.MethodGet, "editor.example", "", "/", http.StatusNotFound, "no such editor"},
		{"an editor's page calling the app", http.MethodPost, "app.example", "https://editor.example", "/v1/x", http.StatusForbidden, "may not call the app"},
		{"an editor's page reading from the app", http.MethodGet, "app.example", "https://editor.example/", "/v1/health", http.StatusForbidden, "may not call the app"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(c.method, c.path, http.NoBody)
			r.Host = c.host
			if c.origin != "" {
				r.Header.Set("Origin", c.origin)
			}
			rec := httptest.NewRecorder()
			gate.ServeHTTP(rec, r)
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.says) {
				t.Fatalf("answer = %d %q, want %d saying %q", rec.Code, rec.Body.String(), c.status, c.says)
			}
		})
	}
}

func TestEditorGateIsOpenWhenTheBrokerShowsNoEditor(t *testing.T) {
	t.Parallel()
	gate := gated(t, "")
	for _, c := range [][2]string{{"editor.example", ""}, {"app.example", "https://editor.example"}, {"", ""}} {
		r := httptest.NewRequest(http.MethodGet, "/v1/health", http.NoBody)
		r.Host = c[0]
		if c[1] != "" {
			r.Header.Set("Origin", c[1])
		}
		rec := httptest.NewRecorder()
		gate.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK || rec.Body.String() != "the app" {
			t.Errorf("host %q origin %q: %d %q, want the app", c[0], c[1], rec.Code, rec.Body.String())
		}
	}
}

func TestSweepEditorsStopsWithTheBroker(t *testing.T) {
	t.Parallel()
	hub, err := editor.New(editor.Config{}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("editor: %v", err)
	}
	h := &Host{editors: hub}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		h.sweepEditors(ctx)
		close(done)
	}()
	cancel()
	<-done
}
