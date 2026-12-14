package media

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
)

func call(t *testing.T, h http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestTheAPIAnswersOnlyTheBroker(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, h := range []http.Handler{r.m.Handler("secret"), r.m.Handler("")} {
		for _, token := range []string{"", "other", "secre"} {
			if w := call(t, h, token, http.MethodGet, "/v1/health", ""); w.Code != http.StatusUnauthorized {
				t.Fatalf("token %q: %d, want 401", token, w.Code)
			}
		}
	}
}

func TestTheAPIOpensOffersAndCloses(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	h := r.m.Handler("secret")
	open := `{"machine":"m_1","workspace":"` + r.a.pin + `","codec":"h264"}`
	steps := []struct {
		method, path, body string
		code               int
	}{
		{http.MethodGet, "/v1/health", "", http.StatusNoContent},
		{http.MethodPut, "/v1/sessions/s1", `{"machine":"m_1","workspace":"w","codec":"vp9"}`, http.StatusBadRequest},
		{http.MethodPut, "/v1/sessions/s1", open, http.StatusNoContent},
		{http.MethodPut, "/v1/sessions/s1", open, http.StatusNoContent},
		{http.MethodPut, "/v1/sessions/s1", `{"machine":"m_2","workspace":"w","codec":"h264"}`, http.StatusConflict},
		{http.MethodPut, "/v1/sessions/s1/viewers/v1", `{"turn_username":"u","turn_password":"p"}`, http.StatusOK},
		{http.MethodPut, "/v1/sessions/s1/viewers/v1", `{"turn_username":"u","turn_password":"p"}`, http.StatusConflict},
		{http.MethodPut, "/v1/sessions/s1/viewers/v9/answer", `{"sdp":"x"}`, http.StatusNotFound},
		{http.MethodPut, "/v1/sessions/s1/driver", `{"viewer":"v1"}`, http.StatusNoContent},
		{http.MethodPut, "/v1/sessions/s2/driver", `{"viewer":"v1"}`, http.StatusNotFound},
		{http.MethodPut, "/v1/sessions/s1/driver", `{`, http.StatusBadRequest},
		{http.MethodGet, "/v1/sessions/s1", "", http.StatusOK},
		{http.MethodDelete, "/v1/sessions/s1/viewers/v1", "", http.StatusNoContent},
		{http.MethodDelete, "/v1/sessions/s1", "", http.StatusNoContent},
		{http.MethodGet, "/v1/sessions/s1", "", http.StatusNotFound},
	}
	for _, s := range steps {
		w := call(t, h, "secret", s.method, s.path, s.body)
		if w.Code != s.code {
			t.Fatalf("%s %s: %d %s, want %d", s.method, s.path, w.Code, w.Body, s.code)
		}
		if s.method == http.MethodPut && strings.HasSuffix(s.path, "/viewers/v1") && w.Code == http.StatusOK {
			var b sdpBody
			if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil || !strings.Contains(b.SDP, "m=video") {
				t.Fatalf("the offer is %q (%v)", w.Body, err)
			}
		}
	}
}

// TestTheRoutesAreTheSpec keeps proto/openapi/media.yaml and the handler's routes the same set.
func TestTheRoutesAreTheSpec(t *testing.T) {
	t.Parallel()
	doc, err := openapi3.NewLoader().LoadFromFile("../../../proto/openapi/media.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	spec := map[string]bool{}
	for path, item := range doc.Paths.Map() {
		for method := range item.Operations() {
			spec[method+" "+path] = true
		}
	}
	served := map[string]bool{}
	for _, rt := range (&Server{}).routes() {
		served[rt.pattern] = true
	}
	for p := range spec {
		if !served[p] {
			t.Errorf("%s is in the spec but not served", p)
		}
	}
	for p := range served {
		if !spec[p] {
			t.Errorf("%s is served but not in the spec", p)
		}
	}
}

func TestTheProbeReachesEveryPortAtThePublicAddress(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if p := r.m.Probe(context.Background()); !p.OK() {
		t.Fatalf("probe: %+v", p)
	}
	r.m.mu.Lock()
	n := len(r.m.sessions)
	r.m.mu.Unlock()
	if n != 0 {
		t.Fatalf("the probe left %d sessions", n)
	}
}

func TestTheProbeSaysWhenThePortDoesNotAnswer(t *testing.T) {
	t.Parallel()
	dead := listenUDP(t)
	addr := dead.LocalAddr().String()
	_ = dead.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := probeComputers(ctx, addr); err == nil {
		t.Fatal("a port with nothing on it answered")
	}
}
