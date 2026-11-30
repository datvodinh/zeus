package webstack

import (
	"fmt"
	"net/http"
)

// powerRoutes turn a paired computer off and on again, for what the app shows while a coordinator's computer is away.
func (ws *webStack) powerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/machine/{name}/power/{to}", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		if m == nil || m.Proc == nil {
			reply(w, nil, fmt.Errorf("no running machine %s", r.PathValue("name")))
			return
		}
		if r.PathValue("to") == "off" {
			m.Proc.Stop()
		} else {
			m.Run()
		}
		reply(w, map[string]bool{"ok": true}, nil)
	})
}
