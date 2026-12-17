package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func stateRequest(t *testing.T, cookie string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "app_oauth", Value: cookie})
	}
	return req
}

func TestTakeStateRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		cookie   func(id string) string
		param    func(id string) string
		provider string
		expired  bool
	}{
		{name: "no cookie", cookie: func(string) string { return "" }, param: func(id string) string { return id }, provider: "github"},
		{name: "cookie of another sign-in", cookie: func(string) string { return "other" }, param: func(id string) string { return id }, provider: "github"},
		{name: "state the cookie does not name", cookie: func(id string) string { return id }, param: func(string) string { return "forged" }, provider: "github"},
		{name: "unknown state", cookie: func(string) string { return "x" }, param: func(string) string { return "x" }, provider: "github"},
		{name: "empty state", cookie: func(string) string { return "" }, param: func(string) string { return "" }, provider: "github"},
		{name: "another provider", cookie: func(id string) string { return id }, param: func(id string) string { return id }, provider: "apple"},
		{name: "expired", cookie: func(id string) string { return id }, param: func(id string) string { return id }, provider: "github", expired: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := newDownAuth(t, nil)
			id := a.newState(oauthState{provider: "github"})
			if tc.expired {
				a.mu.Lock()
				st := a.oauth[id]
				st.expires = time.Now().Add(-time.Second)
				a.oauth[id] = st
				a.mu.Unlock()
			}
			if st, ok := a.takeState(stateRequest(t, tc.cookie(id)), tc.param(id), tc.provider); ok {
				t.Fatalf("takeState = %+v, true; want a refusal", st)
			}
		})
	}
}

func TestNewStateSweepsExpiredStates(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	old := a.newState(oauthState{provider: "github"})
	a.mu.Lock()
	st := a.oauth[old]
	st.expires = time.Now().Add(-time.Second)
	a.oauth[old] = st
	a.mu.Unlock()
	fresh := a.newState(oauthState{provider: "github"})
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, kept := a.oauth[old]; kept || len(a.oauth) != 1 {
		t.Fatalf("held states = %d, old kept = %v; want only %q", len(a.oauth), kept, fresh)
	}
}
