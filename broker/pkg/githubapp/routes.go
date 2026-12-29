package githubapp

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"sync"
	"time"

	"example.com/app/broker/pkg/github"
	"example.com/app/shared/common/ids"
)

// Config is what the routes and the command need of the broker's settings.
type Config struct {
	// DataDir holds the waiting link, the code GitHub sent back and the new key.
	DataDir string
	// PublicURL is the broker's address: the App's homepage, and where GitHub sends the browser back.
	PublicURL string
	// WebURL and APIURL are GitHub's (github.com and api.github.com when empty).
	WebURL, APIURL string
	// Configured is set when the broker has a GitHub App already: then nothing here makes another.
	Configured bool

	// Who says what the session of a request is: the broker's owner, and confirmed with its passkey a moment ago.
	// With Who nil the owner's calls are off (the in-app flow) and only the operator's command makes the App.
	Who func(r *http.Request) (owner, stepped bool)
	// Info asks GitHub about the broker's App; nil when it has none.
	Info func(ctx context.Context) (github.Info, error)
	// CanKeep says whether the broker may keep an App's key; it is asked before anyone is sent to GitHub, so an App
	// is never made whose key has nowhere to go.
	CanKeep func(ctx context.Context) error
	// Keep stores the new App's settings (EnvID and EnvKey) where the broker reads its settings; Restart starts the
	// broker over with them, after the answer to the browser is on its way.
	Keep    func(ctx context.Context, settings map[string]string) error
	Restart func(env []string)
}

// Service is the broker's side of the manifest flow. The link's two routes need no sign-in: the link's state, which
// only whoever asked for the link has, is the proof. The owner's calls that ask for it (AppRoutes) do.
type Service struct {
	cfg Config
	now func() time.Time
	// mu makes using a link up one step, for two callbacks at once.
	mu sync.Mutex
}

// New is the flow's routes for a broker.
func New(cfg Config) *Service { return &Service{cfg: cfg, now: time.Now} }

// Routes adds the link and the callback.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+NewPath, s.start)
	mux.HandleFunc("GET "+CallbackPath, s.callback)
}

var startPage = template.Must(template.New("start").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Create the GitHub App</title></head><body>
<form id="go" method="post" action="{{.Action}}"><input type="hidden" name="manifest" value="{{.Manifest}}">
<p>Taking you to GitHub to create this broker's GitHub App{{with .Org}} in {{.}}{{end}}.</p>
<button type="submit">Continue to GitHub</button></form>
<script nonce="{{.Nonce}}">document.getElementById("go").submit()</script>
</body></html>
`))

var donePage = template.Must(template.New("done").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>GitHub App created</title></head><body>
<p>GitHub created the App. {{if .SignIn}}In a minute you can choose Continue with GitHub in every app.{{else}}Go back to the terminal: the command there finishes the setup.{{end}}</p>
</body></html>
`))

// start sends the browser to GitHub with the manifest, for a state the command made.
func (s *Service) start(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	l, ok := s.usable(w, state, "")
	if !ok {
		return
	}
	build := manifest
	if l.SignIn {
		build = signInManifest
	}
	m, err := build(s.cfg.PublicURL, l.Name)
	if err != nil {
		http.Error(w, "could not make the manifest: "+err.Error(), http.StatusInternalServerError)
		return
	}
	act := action(s.cfg.WebURL, l.Org, state)
	nonce := ids.Token(16)
	origin := act
	if u, err := url.Parse(act); err == nil {
		origin = u.Scheme + "://" + u.Host
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; form-action "+origin+"; base-uri 'none'; frame-ancestors 'none'")
	page(w, startPage, map[string]string{"Action": act, "Manifest": string(m), "Org": l.Org, "Nonce": nonce})
}

// callback takes the code GitHub sent back with the state, once, and hands it to the waiting command.
func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	state, code := r.URL.Query().Get("state"), r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "GitHub sent no code", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.usable(w, state, code)
	if !ok {
		return
	}
	if l.Web {
		s.finish(w, r, l.Org)
		return
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	page(w, donePage, l)
}

// usable answers the refusal when the state is not the waiting link's; with a code, it uses the link up.
func (s *Service) usable(w http.ResponseWriter, state, code string) (link, bool) {
	if waits, err := readLink(s.cfg.DataDir); s.cfg.Configured && (err != nil || !waits.SignIn) {
		http.Error(w, "this server has a GitHub App already", http.StatusConflict)
		return link{}, false
	}
	if state == "" {
		http.Error(w, "no state: open the link the command printed", http.StatusBadRequest)
		return link{}, false
	}
	l, err := check(s.cfg.DataDir, state, s.now())
	if err == nil && code != "" {
		err = claim(s.cfg.DataDir, state, code, s.now())
	}
	switch {
	case errors.Is(err, errRefused), errors.Is(err, errExpired):
		http.Error(w, err.Error(), http.StatusForbidden)
		return link{}, false
	case err != nil:
		http.Error(w, "could not keep GitHub's answer: "+err.Error(), http.StatusInternalServerError)
		return link{}, false
	}
	return l, true
}

func page(w http.ResponseWriter, t *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = t.Execute(w, data)
}
