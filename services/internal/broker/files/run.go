package files

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/common/text"
	"example.com/app/services/internal/common/wire"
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
	default:
		http.Error(w, "could not do that", http.StatusInternalServerError)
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

// filesPut: PUT /v1/files/{run}/raw?path=&base=, a changed file from the run's copy at turn end.
func (s *Service) RunPut(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	base, err := strconv.Atoi(r.URL.Query().Get("base"))
	if err != nil || base < 0 {
		http.Error(w, "base is the version the run had (0 for a new file)", http.StatusBadRequest)
		return
	}
	f, conflict, err := s.putFile(r.Context(), t.ProjectID, r.URL.Query().Get("path"), int32(base), http.MaxBytesReader(w, r.Body, fileMax+1),
		"thread", t.ID, text.OneLine(t.Title, 40))
	if err != nil {
		httpErr(w, err)
		return
	}
	s.host.Audit(r.Context(), pgval.Text(run.MachineID), "file.put", map[string]any{"thread": t.ID, "path": f.Path, "bytes": f.Size, "conflict": conflict})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"path": f.Path, "version": f.Version, "sha256": f.Sha256, "conflict": conflict})
}

// filesDelete: DELETE /v1/files/{run}/raw?path=&base=, a file the run removed from its copy.
func (s *Service) RunDelete(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	base, err := strconv.Atoi(r.URL.Query().Get("base"))
	if err != nil || base < 1 {
		http.Error(w, "base is the version the run had", http.StatusBadRequest)
		return
	}
	p := r.URL.Query().Get("path")
	if err := s.trashFile(r.Context(), t.ProjectID, p, int32(base)); err != nil {
		httpErr(w, err)
		return
	}
	s.host.Audit(r.Context(), pgval.Text(run.MachineID), "file.delete", map[string]any{"thread": t.ID, "path": p})
	w.WriteHeader(http.StatusNoContent)
}
