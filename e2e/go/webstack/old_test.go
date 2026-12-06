package webstack

import (
	"encoding/json"
	"net/http"
)

// oldProjectRoute makes a project the broker holds look like one made before a project had one repository
// (ADR 0009): no repository, and these repositories in its list.
func (ws *webStack) oldProjectRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/old-project", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		var in struct {
			Project string   `json:"project"`
			Repos   []string `json:"repos"`
		}
		if err == nil {
			err = json.NewDecoder(r.Body).Decode(&in)
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		if in.Repos == nil {
			in.Repos = []string{}
		}
		wb.b.SQL(`UPDATE projects SET repository = '', repos = $2 WHERE id = $1`, in.Project, in.Repos)
		reply(w, map[string]bool{"ok": true}, nil)
	})
}
