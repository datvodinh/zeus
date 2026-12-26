package webstack

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// remoteRoutes read and write a paired computer's fake folder: touch makes an empty file there, and remote-inputs is
// what its stand-in capture helper was given, a line each.
func (ws *webStack) remoteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/machine/{name}/touch", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		var in struct {
			File string `json:"file"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if m == nil || in.File == "" || strings.ContainsAny(in.File, "/\\") {
			reply(w, nil, fmt.Errorf("no machine %s or bad file", r.PathValue("name")))
			return
		}
		reply(w, map[string]bool{"ok": true}, os.WriteFile(filepath.Join(m.FakeDir, in.File), nil, 0o600))
	})
	mux.HandleFunc("GET /broker/{id}/machine/{name}/remote-inputs", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		if m == nil {
			reply(w, nil, fmt.Errorf("no machine %s", r.PathValue("name")))
			return
		}
		b, err := os.ReadFile(filepath.Join(m.FakeDir, "remote-inputs"))
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		reply(w, map[string]string{"inputs": string(b)}, err)
	})
}
