//go:build apicheck

package apicheck

import (
	"context"
	"io"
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

func TestARequestCutShortByAClientThatLeftIsNotChecked(t *testing.T) {
	ck, report := check(t)
	cut := io.MultiReader(strings.NewReader(`{"name":`), errReader{io.ErrUnexpectedEOF})
	r := httptest.NewRequest(http.MethodPost, "/v1/things", cut)
	r.Header.Set("Content-Type", "application/json")
	ck.wrap(answer(403, "text/plain", "the upload stopped")).ServeHTTP(httptest.NewRecorder(), r)
	if l := report()[0]; l.Error != "" || l.Op != "makeThing" || l.Status != 403 {
		t.Errorf("line = %+v, want the exchange reported with neither side checked", l)
	}
	ck, report = check(t)
	do(ck.wrap(answer(204, "", "")), "POST", "/v1/things", `{"name":`)
	if l := report()[0]; !strings.Contains(l.Error, "request: ") {
		t.Errorf("line = %+v, want a whole body that is wrong refused", l)
	}
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }
