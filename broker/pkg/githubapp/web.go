package githubapp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Paths of the routes the app calls, with the owner's session.
const (
	StatusPath = "/v1/github/app"
	BeginPath  = "/v1/github/app/begin"
)

// AppRoutes adds the owner's two calls, behind the broker's sign-in (require): where the App stands, and the link
// that starts making it. Without Who they are not there.
func (s *Service) AppRoutes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	if s.cfg.Who == nil {
		return
	}
	mux.Handle("GET "+StatusPath, require(http.HandlerFunc(s.status)))
	mux.Handle("POST "+BeginPath, require(http.HandlerFunc(s.begin)))
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// owner answers the refusal when the session is not the broker's owner.
func (s *Service) owner(w http.ResponseWriter, r *http.Request) (stepped, ok bool) {
	owner, stepped := s.cfg.Who(r)
	if !owner {
		http.Error(w, "only the server's owner sets up its GitHub App", http.StatusForbidden)
		return false, false
	}
	return stepped, true
}

// status is where the App stands, for the owner: whether the broker has one, where to install it, and on how many
// accounts it is.
func (s *Service) status(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.owner(w, r); !ok {
		return
	}
	out := struct {
		Configured    bool   `json:"configured"`
		InstallURL    string `json:"install_url"`
		Installations int    `json:"installations"`
	}{Configured: s.cfg.Configured}
	if s.cfg.Configured && s.cfg.Info != nil {
		info, err := s.cfg.Info(r.Context())
		if err != nil {
			http.Error(w, "GitHub did not answer for the App: "+err.Error(), http.StatusBadGateway)
			return
		}
		out.InstallURL, out.Installations = info.InstallURL, info.Installations
	}
	reply(w, out)
}

// begin makes the one-use link the owner's browser follows to GitHub.
func (s *Service) begin(w http.ResponseWriter, r *http.Request) {
	stepped, ok := s.owner(w, r)
	if !ok {
		return
	}
	if !stepped {
		http.Error(w, "confirm with your passkey first", http.StatusPreconditionRequired)
		return
	}
	if s.cfg.Configured {
		http.Error(w, "this server has a GitHub App already", http.StatusConflict)
		return
	}
	var in struct {
		Org  string `json:"org"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "the request is not JSON", http.StatusBadRequest)
		return
	}
	in.Org, in.Name = strings.TrimSpace(in.Org), strings.TrimSpace(in.Name)
	if in.Name == "" {
		in.Name = defaultName(s.cfg.PublicURL)
	}
	if in.Org != "" && !orgRE.MatchString(in.Org) {
		http.Error(w, in.Org+" is not a GitHub organization name", http.StatusBadRequest)
		return
	}
	if !nameRE.MatchString(in.Name) {
		http.Error(w, "an App's name is letters, digits, spaces, dots and dashes, at most 34", http.StatusBadRequest)
		return
	}
	if s.cfg.CanKeep == nil || s.cfg.Keep == nil {
		http.Error(w, "this server cannot keep an App's key; run mise run configure --github-app on the server", http.StatusServiceUnavailable)
		return
	}
	if err := s.cfg.CanKeep(r.Context()); err != nil {
		http.Error(w, "this server may not keep an App's key in OpenBao; run mise run configure --github-app on the server", http.StatusServiceUnavailable)
		return
	}
	s.mu.Lock()
	state, _, err := begin(s.cfg.DataDir, in.Org, in.Name, true, s.now())
	s.mu.Unlock()
	if errors.Is(err, errWaiting) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "could not make the link: "+err.Error(), http.StatusInternalServerError)
		return
	}
	reply(w, map[string]string{"url": strings.TrimRight(s.cfg.PublicURL, "/") + NewPath + "?" + url.Values{"state": {state}}.Encode()})
}

var failPage = template.Must(template.New("fail").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>The GitHub App was not set up</title></head><body>
<p>{{.Why}}</p>{{with .Delete}}<p>GitHub made the App, but this broker could not keep its key. Delete the App <a href="{{.}}">on GitHub</a>, then try again.</p>{{end}}
</body></html>
`))

// finish takes GitHub's code the callback just kept, makes the App of it, keeps its key and sends the browser on to
// install it. Nothing here shows the key, and a failure after GitHub made the App says where to delete it.
func (s *Service) finish(w http.ResponseWriter, r *http.Request, org string) {
	fail := func(status int, why, del string) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.WriteHeader(status)
		page(w, failPage, map[string]string{"Why": why, "Delete": del})
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	app, err := convert(ctx, s.cfg.APIURL, take(s.cfg.DataDir))
	if err != nil {
		fail(http.StatusBadGateway, err.Error(), "")
		return
	}
	settings := map[string]string{EnvID: strconv.FormatInt(app.ID, 10), EnvKey: base64.StdEncoding.EncodeToString(app.PEM)}
	if err := s.cfg.Keep(ctx, settings); err != nil {
		fail(http.StatusBadGateway, "The server could not keep the App's key.", deleteLink(s.cfg.WebURL, org, app.Slug))
		return
	}
	if s.cfg.Restart != nil {
		env := make([]string, 0, len(settings))
		for k, v := range settings {
			env = append(env, k+"="+v)
		}
		go s.cfg.Restart(env)
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, InstallLink(s.cfg.WebURL, app.Slug), http.StatusSeeOther)
}

// deleteLink is GitHub's page where the App's owner deletes it.
func deleteLink(webURL, org, slug string) string {
	web := strings.TrimRight(webURL, "/")
	if web == "" {
		web = "https://github.com"
	}
	if org != "" {
		return web + "/organizations/" + url.PathEscape(org) + "/settings/apps/" + url.PathEscape(slug) + "/advanced"
	}
	return web + "/settings/apps/" + url.PathEscape(slug) + "/advanced"
}
