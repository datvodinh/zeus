package webstack

import (
	"fmt"
	"net/http"
	"os/exec"
	"strings"

	"example.com/app/e2e/stack"
)

// ownerLinkRoute runs `broker -cmd owner-link` against a broker, as the operator does on the server, and returns the
// link it printed.
func (ws *webStack) ownerLinkRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/owner-link", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		out, err := exec.CommandContext(r.Context(), stack.Bin(ws.t, "broker"),
			"-data", wb.b.DataDir, "-db", wb.b.DB, "-public-url", wb.b.URL, "-cmd", "owner-link").CombinedOutput()
		if err != nil {
			reply(w, nil, fmt.Errorf("owner-link: %w: %s", err, out))
			return
		}
		link, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		reply(w, map[string]string{"link": link}, nil)
	})
}
