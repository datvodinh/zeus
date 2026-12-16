package workspaces

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"example.com/app/broker/internal/server"
)

// content serves a file of an artifact's page: the token says whose page and which version, and the workspace it
// names passes the file from the project's computer. A token that does not check out is no page at all.
func (h *Host) content(w http.ResponseWriter, r *http.Request) {
	tok := r.PathValue("token")
	c, err := h.signer.Check(tok)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !h.serving(w, r, c.Workspace, func(s *server.Server) http.Handler { return s.Content(c, tok, r.PathValue("path")) }) {
		http.NotFound(w, r)
	}
}

// contentGate keeps pages on a host of their own when the broker has one: that host serves pages and the pinned
// libraries only, and the app's serves neither.
func (h *Host) contentGate(app http.Handler) http.Handler {
	u, err := url.Parse(h.cfg.ContentURL)
	if h.cfg.ContentURL == "" || err != nil || u.Host == "" {
		return app
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forPages := strings.HasPrefix(r.URL.Path, "/c/") || strings.HasPrefix(r.URL.Path, "/lib/")
		if strings.EqualFold(r.Host, u.Host) != forPages {
			http.NotFound(w, r)
			return
		}
		app.ServeHTTP(w, r)
	})
}

// contentHost checks -content-url: an http(s) origin on a host name of its own, since that host answers nothing but
// pages, and the browser's boundary between sites is what it adds over the sandbox.
func contentHost(contentURL string, others ...string) error {
	if contentURL == "" {
		return nil
	}
	u, err := url.Parse(contentURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("content-url is not an http(s) origin")
	}
	for _, o := range others {
		if p, err := url.Parse(o); err == nil && p.Host != "" && strings.EqualFold(p.Hostname(), u.Hostname()) {
			return errors.New("content-url must be another host name than public-url and editor-url: it answers artifacts' pages and nothing else")
		}
	}
	return nil
}
