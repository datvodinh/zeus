// Package openapi holds the end-to-end tests of the OpenAPI specs in proto/openapi. Every e2e broker checks its
// HTTP against them (stack/apicheck.go); these tests show that the check runs and catches what breaks the spec, and
// that the whole suite drives every operation the specs name (docs/engineering/openapi.md).
package openapi

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"example.com/app/e2e/stack"
)

// The broker's own answers keep to the spec, and a request that breaks it is reported, whoever sends it: a body of
// the wrong shape, the wrong content type, a missing required parameter, and a route the spec does not have.
func TestCheckCatchesWhatBreaksTheSpec(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	anon := b.NewBrowser()
	for _, p := range []string{"/v1/health", "/v1/install.sh", "/v1/install.ps1", "/v1/auth/state"} {
		if st, _ := anon.Get(p); st != http.StatusOK {
			t.Fatalf("GET %s: %d", p, st)
		}
	}
	owner := b.NewBrowser()
	if st, _ := owner.Register("Dana", b.SetupToken()); st != http.StatusOK {
		t.Fatalf("sign-up: %d", st)
	}
	owner.Open().Close()
	if st, _ := owner.Post("/v1/auth/logout", nil); st != http.StatusOK {
		t.Fatalf("logout: %d", st)
	}
	if bad := b.TakeAPIViolations(); len(bad) != 0 {
		t.Fatalf("a sign-up broke the spec: %+v", bad)
	}

	// Each of these breaks the spec on the client's side; the broker answers them as it always does.
	anon.Post("/v1/auth/email/start", map[string]any{"email": 5})
	anon.Post("/v1/auth/recover", map[string]any{})
	send(t, anon, b.URL, http.MethodPost, "/v1/auth/email/start", "text/plain", "dana@example.com")
	send(t, anon, b.URL, http.MethodGet, "/v1/auth/native/enter", "", "")
	bad := b.TakeAPIViolations()
	want := []struct{ op, says string }{
		{"emailStart", `"/email": value must be a string`},
		{"recover", `property "code" is missing`},
		{"emailStart", `Content-Type has unexpected value "text/plain"`},
		{"nativeEnter", `parameter "ticket"`},
	}
	if len(bad) != len(want) {
		t.Fatalf("violations: want %d, got %+v", len(want), bad)
	}
	for i, w := range want {
		if bad[i].Op != w.op || !strings.Contains(strings.ToLower(bad[i].Error), strings.ToLower(w.says)) {
			t.Errorf("violation %d: want %s saying %q, got %s: %s", i, w.op, w.says, bad[i].Op, bad[i].Error)
		}
	}

	// A route the broker answers that the spec does not name is reported; an unknown route it refuses is not.
	before := len(b.APILines())
	anon.Get("/v1/no-such-route")
	lines := b.APILines()[before:]
	if len(lines) != 1 || lines[0].Status < 400 || lines[0].Error != "" {
		t.Fatalf("unknown route: %+v", lines)
	}
}

func send(t *testing.T, br *stack.Browser, base, method, path, contentType, body string) {
	t.Helper()
	req, _ := http.NewRequest(method, base+path, bytes.NewBufferString(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := br.HTTP.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	_ = res.Body.Close()
}
