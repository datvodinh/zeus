package files

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// The daemon's side: a run syncs its copy over its machine's certificate.

func (s *Service) fileRun(w http.ResponseWriter, r *http.Request) (store.Run, store.Thread, bool) {
	mid, code, why := s.host.CertMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return store.Run{}, store.Thread{}, false
	}
	run, err := s.q.GetRun(r.Context(), r.PathValue("run"))
	if err != nil || pgval.Text(run.MachineID) != mid || (run.State != "starting" && run.State != "running") {
		http.Error(w, "no such live run on this machine", http.StatusNotFound)
		return run, store.Thread{}, false
	}
	t, err := s.q.GetThread(r.Context(), run.ThreadID)
	if err != nil {
		http.Error(w, "no such thread", http.StatusNotFound)
		return run, t, false
	}
	return run, t, true
}

func httpErr(w http.ResponseWriter, err error) {
	var we *wire.Error
	switch {
	case errors.Is(err, errFileConflict):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.As(err, &we) && we.Code == "conflict":
		http.Error(w, we.Message, http.StatusConflict)
	case errors.As(err, &we) && we.Code == "not_found":
		http.Error(w, we.Message, http.StatusNotFound)
	case errors.As(err, &we) && we.Code == "too_big":
		http.Error(w, we.Message, http.StatusRequestEntityTooLarge)
	case errors.As(err, &we) && we.Code == "bad_request":
		http.Error(w, we.Message, http.StatusBadRequest)
	case errors.As(err, &we):
		http.Error(w, we.Message, http.StatusInternalServerError)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// filesList: GET /v1/files/{run}, the folder's listing for the run's thread.
func (s *Service) RunList(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	refs, _, err := s.listFiles(r.Context(), t.ProjectID, &t)
	if err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"files": refs})
}

// filesGet: GET /v1/files/{run}/raw?path=
func (s *Service) RunGet(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := s.readFile(r.Context(), t.ProjectID, &t, r.URL.Query().Get("path"), &buf); err != nil {
		httpErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(buf.Bytes())
}

// RunPut: PUT /v1/files/{run}/raw?path=&base=, a file the run changed, sent at turn end. It is a proposal: the
// coordinator decides it, and until then only the run's own thread sees it.
func (s *Service) RunPut(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	p, err := cleanFilePath(r.URL.Query().Get("path"), true)
	if err != nil {
		httpErr(w, err)
		return
	}
	base, ok := s.runBase(w, r, t.ProjectID, p)
	if !ok {
		return
	}
	out, err := s.propose(r.Context(), run, t, p, base, http.MaxBytesReader(w, r.Body, fileMax+1), false)
	if err != nil {
		httpErr(w, err)
		return
	}
	s.host.Audit(r.Context(), pgval.Text(run.MachineID), "file.propose", map[string]any{"thread": t.ID, "path": out["path"], "id": out["id"]})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// RunDelete: DELETE /v1/files/{run}/raw?path=&base=, a file the run removed from its copy: a proposal to delete it,
// or, for a new file the thread proposed, the proposal withdrawn.
func (s *Service) RunDelete(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	p, err := cleanFilePath(r.URL.Query().Get("path"), true)
	if err != nil {
		httpErr(w, err)
		return
	}
	base, ok := s.runBase(w, r, t.ProjectID, p)
	if !ok {
		return
	}
	out, err := s.propose(r.Context(), run, t, p, base, nil, true)
	if err != nil {
		httpErr(w, err)
		return
	}
	s.host.Audit(r.Context(), pgval.Text(run.MachineID), "file.propose", map[string]any{"thread": t.ID, "path": p, "id": out["id"], "delete": true})
	w.WriteHeader(http.StatusNoContent)
}

// runBase is the version a run's change was made from: base, or base_sha256, the content a worktree's branch
// started from ("none": no file), which must be the file's current version.
func (s *Service) runBase(w http.ResponseWriter, r *http.Request, project, p string) (int32, bool) {
	q := r.URL.Query()
	if sum, ok := q["base_sha256"]; ok {
		cur, err := s.q.GetFile(r.Context(), store.GetFileParams{ProjectID: project, Path: p})
		switch {
		case err == nil && cur.Sha256 == sum[0]:
			return cur.Version, true
		case err != nil && sum[0] == "none":
			return 0, true
		}
		http.Error(w, p+" changed in the project since your branch's base: fetch origin, rebase onto the "+
			"integration branch, and propose it again", http.StatusConflict)
		return 0, false
	}
	base, err := strconv.Atoi(q.Get("base"))
	if err != nil || base < 0 {
		http.Error(w, "base is the version the run had (0 for a new file), or base_sha256 the content its branch started from", http.StatusBadRequest)
		return 0, false
	}
	return int32(base), true
}
