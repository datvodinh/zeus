//go:build apicheck

package apicheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnAnswerCutShortByAClientThatLeftIsNotChecked(t *testing.T) {
	ck, report := check(t)
	ctx, cancel := context.WithCancel(context.Background())
	cut := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		cancel()
	})
	r := httptest.NewRequestWithContext(ctx, "GET", "/v1/things?limit=1", http.NoBody)
	ck.wrap(cut).ServeHTTP(httptest.NewRecorder(), r)
	if l := report()[0]; l.Error != "" || l.Op != "listThings" || l.Status != 200 {
		t.Errorf("line = %+v, want the exchange reported without a response check", l)
	}
	ck, report = check(t)
	do(ck.wrap(answer(200, "application/json", "")), "GET", "/v1/things?limit=1", "")
	if l := report()[0]; !strings.Contains(l.Error, "response: ") {
		t.Errorf("line = %+v, want an empty answer a client did get refused", l)
	}
}
