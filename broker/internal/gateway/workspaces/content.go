package workspaces

import (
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

// contentGate keeps pages on a host of their own when the broker has one: that host serves pages only, and the
// app's serves none.
func (h *Host) contentGate(app http.Handler) http.Handler {
	u, err := url.Parse(h.cfg.ContentURL)
	if h.cfg.ContentURL == "" || err != nil || u.Host == "" {
		return app
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.EqualFold(r.Host, u.Host) != strings.HasPrefix(r.URL.Path, "/c/") {
			http.NotFound(w, r)
			return
		}
		app.ServeHTTP(w, r)
	})
}
