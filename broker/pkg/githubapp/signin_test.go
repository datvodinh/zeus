package githubapp

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func signInApp(t *testing.T) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"id": 9, "slug": "sign-in-app", "pem": keyPEM(t), "client_id": "Iv23abc", "client_secret": "s3cret",
		"owner": map[string]any{"id": 7, "login": "Ada", "type": "User"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

type signInRun struct {
	acct     Account
	err      error
	out, msg string
}

// runSignIn runs the command against a GitHub that answers body, and opens the link the way a person does.
func runSignIn(t *testing.T, dir, login, body string) signInRun {
	t.Helper()
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(gh.Close)
	cfg := Config{DataDir: dir, PublicURL: "https://broker.test", APIURL: gh.URL}
	var out bytes.Buffer
	msg := &linkSeen{state: make(chan string, 1)}
	done := make(chan signInRun, 1)
	go func() {
		acct, err := RunSignIn(t.Context(), cfg, login, "", &out, msg)
		done <- signInRun{acct: acct, err: err, out: out.String(), msg: msg.all.String()}
	}()
	var state string
	select {
	case state = <-msg.state:
	case r := <-done:
		return r
	}
	serving := cfg
	serving.Configured = true
	mux := serve(t, serving)
	page := get(mux, NewPath+"?state="+state)
	if page.Code != http.StatusOK {
		t.Fatalf("the link: %d %s", page.Code, page.Body)
	}
	m := regexp.MustCompile(`name="manifest" value="([^"]*)"`).FindStringSubmatch(page.Body.String())
	var manifest struct {
		Callbacks   []string          `json:"callback_urls"`
		Public      bool              `json:"public"`
		Permissions map[string]string `json:"default_permissions"`
	}
	if len(m) != 2 || json.Unmarshal([]byte(html.UnescapeString(m[1])), &manifest) != nil {
		t.Fatalf("no manifest in %s", page.Body)
	}
	if len(manifest.Callbacks) != 1 || manifest.Callbacks[0] != "https://broker.test/v1/auth/github/callback" || manifest.Public || len(manifest.Permissions) != 0 {
		t.Fatalf("manifest %+v", manifest)
	}
	if rec := get(mux, CallbackPath+"?code=c1&state="+state); rec.Code != http.StatusOK {
		t.Fatalf("callback: %d %s", rec.Code, rec.Body)
	}
	return <-done
}

// linkSeen gives the state of the link once the command printed it.
type linkSeen struct {
	all   bytes.Buffer
	state chan string
}

func (l *linkSeen) Write(b []byte) (int, error) {
	if _, rest, ok := strings.Cut(string(b), "?state="); ok {
		state, _, _ := strings.Cut(rest, "\n")
		l.state <- state
	}
	return l.all.Write(b)
}

func TestSignInMakesAnAppBesideTheRepositoriesAndKeepsItsSecretInAFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, KeyFile), []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := runSignIn(t, dir, "ada", signInApp(t))
	if r.err != nil || r.acct.ID != 7 || r.acct.Login != "Ada" || r.out != "client_id=Iv23abc\n" {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(r.out+r.msg, "s3cret") {
		t.Fatal("the command printed the secret")
	}
	path := filepath.Join(dir, SecretFile)
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", info, err)
	}
	if raw, _ := os.ReadFile(path); string(raw) != "s3cret" {
		t.Fatalf("secret %q", raw)
	}
}

func TestSignInRefusals(t *testing.T) {
	app := signInApp(t)
	for name, c := range map[string]struct{ login, body, want string }{
		"another account":  {"grace", app, "not grace"},
		"no secret":        {"", strings.Replace(app, "s3cret", "", 1), "no secret"},
		"no client id":     {"", strings.Replace(app, "Iv23abc", "", 1), "no client id"},
		"an organization":  {"", strings.Replace(app, `"User"`, `"Organization"`, 1), "no person"},
		"a name of no one": {"../x", app, "not a GitHub account name"},
	} {
		dir := t.TempDir()
		r := runSignIn(t, dir, c.login, c.body)
		if r.err == nil || !strings.Contains(r.err.Error(), c.want) || strings.Contains(r.err.Error(), "s3cret") || r.out != "" {
			t.Fatalf("%s: %+v", name, r)
		}
		if _, err := os.Stat(filepath.Join(dir, SecretFile)); err == nil {
			t.Fatalf("%s: a secret was written", name)
		}
	}
	if _, err := RunSignIn(context.Background(), Config{DataDir: t.TempDir(), Configured: true}, "", "", &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("a broker with GitHub sign-in made another App")
	}
}

func TestARepositoryAppsLinkIsStillRefusedOnceThereIsOne(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, link{Name: "app"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if rec := get(serve(t, Config{DataDir: dir, Configured: true}), NewPath+"?state="+state); rec.Code != http.StatusConflict {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
