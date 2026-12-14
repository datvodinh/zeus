package webstack

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/app/e2e/stack"
)

// pairRoute pairs a machine with the fake harness using a setup code the app showed; it runs once approved.
func (ws *webStack) pairRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/pair", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		var in struct {
			Code     string   `json:"code"`
			Name     string   `json:"name"`
			Scenario string   `json:"scenario"`
			Apps     []string `json:"apps"`
			Env      []string `json:"env"`
			Commands string   `json:"commands"`
			Repos    []string `json:"repos"`
			// HostScreen stands the drawn test screen in for the computer's real screen.
			HostScreen bool `json:"hostScreen"`
			// Editor starts the daemon with the stand-in for an editor's server.
			Editor bool `json:"editor"`
			// RealEditor starts it with the editor server E2E_REAL_EDITOR names, e.g. VS Code's own.
			RealEditor bool `json:"realEditor"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		repos := map[string]string{}
		for _, n := range in.Repos {
			if wb.code != nil {
				repos[n] = wb.code.Checkout(n)
				continue
			}
			dir, err := os.MkdirTemp("", "repo-")
			if err != nil {
				reply(w, nil, err)
				return
			}
			repos[n] = dir
		}
		code := in.Code
		if i := strings.LastIndex(code, " "); i >= 0 {
			code = code[i+1:]
		}
		o := stack.MachineOpts{Name: in.Name, Scenario: in.Scenario, Apps: in.Apps, ExtraEnv: in.Env, Commands: in.Commands, Repos: repos}
		if in.HostScreen {
			o.HostScreen = stack.FakeSidecar()
		}
		if in.Editor {
			o.Args = []string{"-editor", stack.Bin(ws.t, "openvscode-server")}
		}
		if in.RealEditor {
			o.Args = []string{"-editor", os.Getenv("E2E_REAL_EDITOR")}
		}
		m := wb.b.PairPending(o, code)
		ws.mu.Lock()
		wb.machines[in.Name] = m
		ws.mu.Unlock()
		go func() {
			if err := m.PairWait(5 * time.Minute); err == nil {
				m.Run()
			}
		}()
		reply(w, map[string]bool{"ok": true}, nil)
	})
}
