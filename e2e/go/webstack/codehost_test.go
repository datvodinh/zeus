package webstack

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/app/e2e/codehost"
)

// codeHostRoutes are what a person does on the code host while the apps watch: the pull requests as they stand there.
func (ws *webStack) codeHostRoutes(mux *http.ServeMux) {
	host := func(r *http.Request) (*codehost.Host, error) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil && wb.code == nil {
			err = errors.New("start the broker with codeHost")
		}
		if err != nil {
			return nil, err
		}
		return wb.code, nil
	}
	mux.HandleFunc("POST /broker/{id}/pull", func(w http.ResponseWriter, r *http.Request) {
		h, err := host(r)
		var in struct {
			ID   string        `json:"id"`
			Pull codehost.Pull `json:"pull"`
		}
		if err == nil {
			err = json.NewDecoder(r.Body).Decode(&in)
		}
		if err == nil {
			h.API.Put(in.ID, in.Pull)
		}
		reply(w, map[string]bool{"ok": err == nil}, err)
	})
	// A repository made on GitHub by hand, as owner/name: the code host's, else the one every broker has for its App.
	mux.HandleFunc("POST /broker/{id}/repository", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		var in struct {
			Name string `json:"name"`
		}
		if err == nil {
			err = json.NewDecoder(r.Body).Decode(&in)
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		h := wb.code
		if h == nil && wb.github != nil {
			h = wb.github.Host
		}
		if h == nil {
			h = wb.b.GitHub
		}
		if h == nil {
			reply(w, nil, errors.New("this broker has no GitHub App"))
			return
		}
		reply(w, map[string]string{"repository": h.NewRepo(in.Name)}, nil)
	})
	// A commit pushed to a branch of a repository of the broker's App, as a merge into it would leave; from then on
	// that host's pull requests follow its branches and merge for real.
	mux.HandleFunc("POST /broker/{id}/commit", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		var in struct {
			Repo, Branch, Message string
		}
		if err == nil {
			err = json.NewDecoder(r.Body).Decode(&in)
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		h := wb.b.GitHub
		if h == nil {
			reply(w, nil, errors.New("this broker has no GitHub App"))
			return
		}
		h.Git = true
		h.CommitTo(in.Repo, in.Branch, in.Message)
		reply(w, map[string]bool{"ok": true}, nil)
	})
	// The broker's GitHub away, as a git host that cannot be reached, or back.
	mux.HandleFunc("POST /broker/{id}/github/away", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		var in struct{ Away bool }
		if err == nil {
			err = json.NewDecoder(r.Body).Decode(&in)
		}
		if err == nil && wb.b.GitHub == nil {
			err = errors.New("this broker has no GitHub App")
		}
		if err == nil {
			wb.b.GitHub.Away.Store(in.Away)
		}
		reply(w, map[string]bool{"ok": err == nil}, err)
	})
	// A file on a branch of a repository on the broker's GitHub, as the state writer left it.
	mux.HandleFunc("GET /broker/{id}/file", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err == nil && wb.b.GitHub == nil {
			err = errors.New("this broker has no GitHub App")
		}
		if err != nil {
			reply(w, nil, err)
			return
		}
		h := wb.b.GitHub
		q := r.URL.Query()
		body, found := h.File(q.Get("repo"), q.Get("branch"), q.Get("path"))
		reply(w, map[string]any{"body": body, "found": found}, nil)
	})
	mux.HandleFunc("GET /broker/{id}/merges", func(w http.ResponseWriter, r *http.Request) {
		h, err := host(r)
		if err != nil {
			reply(w, nil, err)
			return
		}
		h.API.Mu.Lock()
		defer h.API.Mu.Unlock()
		reply(w, append([]map[string]any{}, h.API.Merges...), nil)
	})
}

// offRoute stops a machine's daemon, as a computer that is turned off.
func (ws *webStack) offRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/machine/{name}/off", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		if m == nil {
			reply(w, nil, errors.New("no such machine"))
			return
		}
		m.Proc.Stop()
		reply(w, map[string]bool{"ok": true}, nil)
	})
}
