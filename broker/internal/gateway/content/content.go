// Package content is the content host: the only place an artifact's html page runs, at an address that opens one
// version's files and nothing else, with headers no page can change (docs/product/artifacts.md). The bytes stay on
// the project's computer; the broker signs, checks and passes.
package content

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/app/shared/common/artifact"
)

// life is how long an address the app asked for opens its version.
const life = time.Hour

// Homes are the computers that hold projects' records.
type Homes interface {
	Owner(ctx context.Context, kind, id string) string
	Settled(ctx context.Context, kind, id string) bool
	Pass(w http.ResponseWriter, r *http.Request, home, machine string)
}

// Values are every connector value of the workspace, for the intake check.
type Values func(ctx context.Context) ([][]byte, error)

type Config struct {
	Workspace string
	// PublicURL is the app's address; ContentURL the content host's, the app's own when empty.
	PublicURL, ContentURL string
}

type Service struct {
	cfg    Config
	signer *Signer
	homes  Homes
	values Values
	now    func() time.Time
}

func New(cfg Config, signer *Signer, homes Homes, values Values) *Service {
	return &Service{cfg: cfg, signer: signer, homes: homes, values: values, now: time.Now}
}

func (s *Service) base() string {
	if s.cfg.ContentURL != "" {
		return strings.TrimRight(s.cfg.ContentURL, "/")
	}
	return strings.TrimRight(s.cfg.PublicURL, "/")
}

func origin(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Host == "" {
		return "'none'"
	}
	return p.Scheme + "://" + p.Host
}

// Open: GET /v1/artifacts/{project}/{name}/open?version=, a signed address of one version's files, for a signed-in
// app that shows the page.
func (s *Service) Open(w http.ResponseWriter, r *http.Request) {
	project, name := r.PathValue("project"), r.PathValue("name")
	v, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil || v < 1 || v > 1<<30 || !artifact.ValidName(name) {
		http.Error(w, "version is the version to show, from 1", http.StatusBadRequest)
		return
	}
	if s.homes.Owner(r.Context(), "project", project) == "" {
		http.Error(w, "no such project", http.StatusNotFound)
		return
	}
	exp := s.now().Add(life)
	tok := s.signer.Sign(Claim{Workspace: s.cfg.Workspace, Project: project, Name: name, Version: int32(v), Expires: exp.Unix()})
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"url": s.base() + "/c/" + tok + "/", "expires_ms": exp.UnixMilli()})
}

// Serve answers one file of the version a checked claim opens (the entry when p is empty), passed from the
// project's computer under the content host's own headers.
func (s *Service) Serve(w http.ResponseWriter, r *http.Request, c Claim, token, p string) {
	if c.Workspace != s.cfg.Workspace || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	if p != "" {
		if _, err := artifact.CleanPath(p); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	if !s.homes.Settled(r.Context(), "project", c.Project) {
		http.Error(w, "the project is moving to its computer", http.StatusServiceUnavailable)
		return
	}
	home := s.homes.Owner(r.Context(), "project", c.Project)
	if home == "" {
		http.NotFound(w, r)
		return
	}
	in := r.Clone(r.Context())
	in.URL = &url.URL{
		Path:     "/v1/artifacts/" + c.Project + "/" + c.Name + "/raw",
		RawQuery: url.Values{"version": {strconv.Itoa(int(c.Version))}, "path": {p}}.Encode(),
	}
	in.Header = http.Header{}
	if v := r.Header.Get("If-None-Match"); v != "" {
		in.Header.Set("If-None-Match", v)
	}
	s.homes.Pass(&sealed{ResponseWriter: w, bundle: s.base() + "/c/" + token + "/", lib: s.base() + "/lib/", app: origin(s.cfg.PublicURL)}, in, home, "")
}

// sealed puts the content host's headers on an answer as it starts, over whatever the computer or the broker set.
type sealed struct {
	http.ResponseWriter
	bundle, lib, app string
	wrote            bool
}

func (s *sealed) WriteHeader(code int) {
	if !s.wrote {
		s.wrote = true
		Seal(s.Header(), s.bundle, s.lib, s.app)
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *sealed) Write(b []byte) (int, error) {
	if !s.wrote {
		s.WriteHeader(http.StatusOK)
	}
	return s.ResponseWriter.Write(b)
}

// Seal sets the headers every file of a page is served with. The sandbox gives the page an origin of its own,
// so it has no cookie, storage or service worker of the app's; it loads its own version's files and the pinned
// libraries (lib), fetches only its own files, and only the app may frame it.
func Seal(h http.Header, bundle, lib, app string) {
	for _, k := range []string{"X-Frame-Options", "Set-Cookie", "Content-Disposition", "Access-Control-Allow-Credentials"} {
		h.Del(k)
	}
	// allow-forms only lets a form's submit handler run, which agents write by habit: form-action sends none anywhere.
	h.Set("Content-Security-Policy", strings.Join([]string{
		"sandbox allow-scripts allow-forms", "default-src 'none'",
		"script-src " + bundle + " " + lib + " 'unsafe-inline' blob:", "style-src " + bundle + " " + lib + " 'unsafe-inline'",
		"img-src " + bundle + " data: blob:", "media-src " + bundle + " data: blob:", "font-src " + bundle + " " + lib + " data:",
		"connect-src " + bundle, "form-action 'none'", "frame-src 'none'", "object-src 'none'", "base-uri 'none'",
		"frame-ancestors " + app,
	}, "; "))
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), clipboard-read=(), payment=(), usb=(), serial=(), hid=(), bluetooth=(), display-capture=()")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Robots-Tag", "none")
	h.Set("X-Content-Type-Options", "nosniff")
	// The page's origin is opaque, so its scripts and fetches of its own files are cross-origin requests.
	h.Set("Access-Control-Allow-Origin", "*")
}
