package files

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
)

func TestHTTPErrMapsEachRefusalToItsStatus(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		code int
		body string
	}{
		{"file conflict", errFileConflict, http.StatusConflict, "changed since you read it"},
		{"wrapped file conflict", fmt.Errorf("put: %w", errFileConflict), http.StatusConflict, "put: changed since you read it"},
		{"conflict", wire.Errf("conflict", "b already exists"), http.StatusConflict, "b already exists"},
		{"not found", wire.Errf("not_found", "no such file"), http.StatusNotFound, "no such file"},
		{"too big", wire.Errf("too_big", "a file is at most 25.0 MB"), http.StatusRequestEntityTooLarge, "a file is at most 25.0 MB"},
		{"bad request", wire.Errf("bad_request", "path is relative"), http.StatusBadRequest, "path is relative"},
		{"wrapped wire error", fmt.Errorf("x: %w", wire.Errf("not_found", "gone")), http.StatusNotFound, "gone"},
		{"another wire code", wire.Errf("unavailable", "Mini is offline"), http.StatusInternalServerError, "Mini is offline"},
		{"anything else says what failed", errors.New("connection refused"), http.StatusInternalServerError, "connection refused"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			httpErr(w, c.err)
			if w.Code != c.code {
				t.Errorf("status = %d, want %d", w.Code, c.code)
			}
			if got := strings.TrimSpace(w.Body.String()); got != c.body {
				t.Errorf("body = %q, want %q", got, c.body)
			}
		})
	}
}

func TestRunRoutesRefuseARequestWithoutAMachineCertificate(t *testing.T) {
	t.Parallel()
	s, h := bare()
	h.code, h.why = http.StatusUnauthorized, "no client certificate"
	routes := map[string]struct {
		method string
		serve  http.HandlerFunc
	}{
		"list":   {http.MethodGet, s.RunList},
		"get":    {http.MethodGet, s.RunGet},
		"put":    {http.MethodPut, s.RunPut},
		"delete": {http.MethodDelete, s.RunDelete},
	}
	for name, rt := range routes {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(rt.method, "/v1/files/run1/raw?path=a.txt&base=1", strings.NewReader("body"))
			rt.serve(w, r)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", w.Code)
			}
			if got := strings.TrimSpace(w.Body.String()); got != "no client certificate" {
				t.Errorf("body = %q", got)
			}
		})
	}
	if len(h.audits) != 0 {
		t.Errorf("a refused request was audited as done: %v", h.audits)
	}
}
