//go:build !apicheck

package apicheck

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAReleaseBuildChecksNothing(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.jsonl")
	t.Setenv("BROKER_APICHECK_DIR", t.TempDir())
	t.Setenv("BROKER_APICHECK_REPORT", report)
	h := Wrap("app", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = io.WriteString(w, "as it is")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/not-in-any-spec", http.NoBody))
	if w.Code != http.StatusTeapot || w.Body.String() != "as it is" {
		t.Errorf("answer = %d %q, want the handler's own", w.Code, w.Body.String())
	}
	if _, err := os.Stat(report); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a release build wrote a report (%v)", err)
	}
}
