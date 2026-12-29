package githubapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/broker/pkg/github"
)

func keyPEM(t *testing.T) string {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
}

// fakeGitHub answers the manifest's code with an App called "acme-app".
func fakeGitHub(t *testing.T, key string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "slug": "acme-app", "pem": key, "client_secret": "cs", "webhook_secret": "ws"})
	}))
	t.Cleanup(srv.Close)
	return srv
}

type app struct {
	cfg       Config
	mux       *http.ServeMux
	mu        sync.Mutex
	kept      map[string]string
	restarted chan []string
	owner     bool
	stepped   bool
}

func newApp(t *testing.T, api string) *app {
	t.Helper()
	a := &app{owner: true, stepped: true, restarted: make(chan []string, 1)}
	a.cfg = Config{
		DataDir: t.TempDir(), PublicURL: "https://broker.example", WebURL: "https://github.test", APIURL: api,
		Who: func(*http.Request) (bool, bool) { return a.owner, a.stepped },
		Info: func(context.Context) (github.Info, error) {
			return github.Info{InstallURL: "https://github.test/apps/acme-app/installations/new", Installations: 2}, nil
		},
		CanKeep: func(context.Context) error { return nil },
		Keep: func(_ context.Context, s map[string]string) error {
			a.mu.Lock()
			defer a.mu.Unlock()
			a.kept = s
			return nil
		},
		Restart: func(env []string) { a.restarted <- env },
	}
	return a
}

func (a *app) serve() {
	a.mux = http.NewServeMux()
	s := New(a.cfg)
	s.Routes(a.mux)
	s.AppRoutes(a.mux, func(h http.Handler) http.Handler { return h })
}

func (a *app) call(method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.mux.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func stateOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct{ URL string }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !strings.HasPrefix(out.URL, "https://broker.example"+NewPath+"?state=") {
		t.Fatalf("begin answered %d %s", rec.Code, rec.Body)
	}
	return strings.TrimPrefix(out.URL, "https://broker.example"+NewPath+"?state=")
}

func TestBeginIsForTheOwnerWhoConfirmedWithAPasskey(t *testing.T) {
	a := newApp(t, "")
	a.serve()
	a.owner = false
	if rec := a.call("POST", BeginPath, "{}"); rec.Code != http.StatusForbidden {
		t.Fatalf("not the owner: %d", rec.Code)
	}
	a.owner, a.stepped = true, false
	if rec := a.call("POST", BeginPath, "{}"); rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("no passkey step-up: %d", rec.Code)
	}
	if _, err := readLink(a.cfg.DataDir); err == nil {
		t.Fatal("a refused request left a link")
	}
	a.stepped = true
	rec := a.call("POST", BeginPath, "")
	if state := stateOf(t, rec); state == "" {
		t.Fatal("no state")
	}
	if l, err := readLink(a.cfg.DataDir); err != nil || !l.Web || l.Name != "broker broker-example" {
		t.Fatalf("the waiting link: %+v %v", l, err)
	}
	if rec := a.call("POST", BeginPath, "{}"); rec.Code != http.StatusConflict {
		t.Fatalf("a second link while one waits: %d", rec.Code)
	}
}

func TestBeginRefusals(t *testing.T) {
	for name, c := range map[string]struct {
		body string
		set  func(*app)
		want int
	}{
		"bad org":       {`{"org":"-x"}`, func(*app) {}, http.StatusBadRequest},
		"bad name":      {`{"name":"<b>"}`, func(*app) {}, http.StatusBadRequest},
		"not json":      {`nope`, func(*app) {}, http.StatusBadRequest},
		"has an app":    {`{}`, func(a *app) { a.cfg.Configured = true }, http.StatusConflict},
		"no key policy": {`{}`, func(a *app) { a.cfg.CanKeep = func(context.Context) error { return errors.New("denied") } }, http.StatusServiceUnavailable},
		"no store":      {`{}`, func(a *app) { a.cfg.Keep = nil }, http.StatusServiceUnavailable},
	} {
		a := newApp(t, "")
		c.set(a)
		a.serve()
		if rec := a.call("POST", BeginPath, c.body); rec.Code != c.want {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
		if _, err := readLink(a.cfg.DataDir); err == nil {
			t.Fatalf("%s: a refused request left a link", name)
		}
	}
}

func TestStatusIsTheOwnersAndNamesTheInstallPage(t *testing.T) {
	a := newApp(t, "")
	a.cfg.Configured = true
	a.serve()
	var out struct {
		Configured    bool   `json:"configured"`
		InstallURL    string `json:"install_url"`
		Installations int    `json:"installations"`
	}
	rec := a.call("GET", StatusPath, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.Configured || out.Installations != 2 || !strings.HasSuffix(out.InstallURL, "/apps/acme-app/installations/new") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	a.owner = false
	if rec := a.call("GET", StatusPath, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("not the owner: %d", rec.Code)
	}
}

func TestTheOwnersLinkMakesTheAppKeepsItsKeyAndGoesToInstall(t *testing.T) {
	key := keyPEM(t)
	a := newApp(t, fakeGitHub(t, key).URL)
	a.serve()
	state := stateOf(t, a.call("POST", BeginPath, `{"org":"acme","name":"acme app"}`))
	if rec := a.call("GET", NewPath+"?state="+state, ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/organizations/acme/settings/apps/new") {
		t.Fatalf("the page to GitHub: %d %s", rec.Code, rec.Body)
	}
	rec := a.call("GET", CallbackPath+"?code=c1&state="+state, "")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "https://github.test/apps/acme-app/installations/new" {
		t.Fatalf("back from GitHub: %d %v", rec.Code, rec.Header())
	}
	if b := rec.Body.String(); strings.Contains(b, "PRIVATE KEY") || strings.Contains(b, "client_secret") || strings.Contains(b, "webhook_secret") {
		t.Fatal("the answer shows a secret")
	}
	pemBytes, err := base64.StdEncoding.DecodeString(a.kept[EnvKey])
	if err != nil || a.kept[EnvID] != "42" || !bytes.Equal(pemBytes, []byte(key)) || len(a.kept) != 2 {
		t.Fatalf("kept %d settings: id %q", len(a.kept), a.kept[EnvID])
	}
	select {
	case env := <-a.restarted:
		if len(env) != 2 || !slices.Contains(env, EnvID+"=42") {
			t.Fatalf("the broker restarts with %d settings", len(env))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the broker did not restart with the App")
	}
	if rec := a.call("GET", CallbackPath+"?code=c2&state="+state, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("the link used twice: %d", rec.Code)
	}
}

func TestAKeyThatCannotBeKeptIsNeverShownAndTheAppIsToBeDeleted(t *testing.T) {
	key := keyPEM(t)
	a := newApp(t, fakeGitHub(t, key).URL)
	a.cfg.Keep = func(context.Context, map[string]string) error { return errors.New("denied") }
	a.serve()
	state := stateOf(t, a.call("POST", BeginPath, `{"org":"acme"}`))
	rec := a.call("GET", CallbackPath+"?code=c1&state="+state, "")
	body := rec.Body.String()
	if rec.Code != http.StatusBadGateway || strings.Contains(body, "PRIVATE KEY") || !strings.Contains(body, "https://github.test/organizations/acme/settings/apps/acme-app/advanced") {
		t.Fatalf("%d %s", rec.Code, body)
	}
	if len(a.restarted) != 0 {
		t.Fatal("the broker restarted without an App")
	}
}

func TestTheCommandsLinkStillHandsTheCodeToTheCommand(t *testing.T) {
	a := newApp(t, "")
	a.serve()
	state, _, err := begin(a.cfg.DataDir, link{Name: "app"}, timeNow())
	if err != nil {
		t.Fatal(err)
	}
	if rec := a.call("GET", CallbackPath+"?code=c1&state="+state, ""); rec.Code != http.StatusOK || take(a.cfg.DataDir) != "c1" || a.kept != nil {
		t.Fatalf("the command's link: %d", rec.Code)
	}
}

func timeNow() time.Time { return time.Now() }
