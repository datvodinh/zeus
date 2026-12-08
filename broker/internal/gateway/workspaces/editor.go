package workspaces

import (
	"context"
	"net/http"
	"time"
)

// editorGate keeps the editor's origin apart from the app's. A request to the editor's host gets an editor and
// nothing else: no sign-in route, no API, no web app. A request the editor's pages make of the app is refused, so
// code that runs in an editor cannot act as you even where the browser would send your cookie along (the two hosts
// under one site).
func (h *Host) editorGate(app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case h.editors.Is(r):
			h.editors.ServeHTTP(w, r)
		case h.editors.FromEditor(r):
			http.Error(w, "the editor may not call the app", http.StatusForbidden)
		default:
			app.ServeHTTP(w, r)
		}
	})
}

// sweepEditors ends the editors nobody uses, until ctx ends.
func (h *Host) sweepEditors(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.editors.Sweep()
		}
	}
}
