package artifacts

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// What a run reaches over its machine's certificate (proto/openapi/daemon.yaml), and what the apps and the content
// host read (proto/openapi/app.yaml).

func httpErr(w http.ResponseWriter, err error) {
	var we *wire.Error
	if !errors.As(err, &we) {
		http.Error(w, "could not do that", http.StatusInternalServerError)
		return
	}
	code := map[string]int{
		"bad_request": http.StatusBadRequest, "not_found": http.StatusNotFound, "forbidden": http.StatusForbidden,
		"stale_base": http.StatusConflict, "conflict": http.StatusConflict, "too_big": http.StatusRequestEntityTooLarge,
		"secret": http.StatusUnprocessableEntity, "too_many": http.StatusTooManyRequests,
	}[we.Code]
	if code == 0 {
		code = http.StatusInternalServerError
	}
	http.Error(w, we.Message, code)
}

// runOf is the live run on the certificate's machine that a request names, and its thread.
func (s *Service) runOf(w http.ResponseWriter, r *http.Request) (store.Run, store.Thread, bool) {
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

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// RunPublish: PUT /v1/artifacts/{run}?kind=&title=&artifact=&base=&note=&folder=, a version's files as a tar stream.
func (s *Service) RunPublish(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	base := 0
	if q.Get("artifact") != "" {
		var err error
		if base, err = strconv.Atoi(q.Get("base")); err != nil || base < 1 {
			http.Error(w, "base is the version your change was made from: artifact_list shows the live one", http.StatusBadRequest)
			return
		}
	}
	files, err := artifact.ReadTar(http.MaxBytesReader(w, r.Body, artifact.MaxBundle))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p := Publish{
		Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, Run: run.ID, Actor: pgval.Text(run.MachineID),
		Name: q.Get("artifact"), Folder: q.Get("folder"), Kind: q.Get("kind"), Title: q.Get("title"), Note: q.Get("note"),
		Base: int32(base), Files: files,
	}
	if owner, err := s.q.GetArtifact(r.Context(), store.GetArtifactParams{ProjectID: t.ProjectID, Name: p.Name}); p.Name != "" && err == nil && owner.ThreadID != t.ID && !s.sameSchedule(r.Context(), owner.ThreadID, t.ID) {
		pr, err := s.Propose(r.Context(), p)
		if err != nil {
			httpErr(w, err)
			return
		}
		writeJSON(w, map[string]any{
			"artifact": pr.Name, "proposal": pr.ID, "status": "proposed",
			"next": "another thread made " + pr.Name + ", so this version is a proposal: the coordinator reviews it, and its answer comes to you as a message",
		})
		return
	}
	a, err := s.Publish(r.Context(), p)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"artifact": a.Name, "version": a.Version, "title": a.Title, "kind": a.Kind, "files": len(files)})
}

// RunList: GET /v1/artifacts/{run}, the project's artifacts for the run's thread.
func (s *Service) RunList(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	all, err := s.List(r.Context(), t.ProjectID)
	if err != nil {
		httpErr(w, err)
		return
	}
	out := make([]map[string]any, 0, len(all))
	for _, a := range all {
		out = append(out, map[string]any{
			"artifact": a.Name, "title": a.Title, "kind": a.Kind, "version": a.Version, "note": a.Note,
			"thread": a.ThreadTitle, "yours": a.Thread == t.ID, "updated": a.UpdatedMs,
		})
	}
	writeJSON(w, map[string]any{"artifacts": out})
}

// RunGet: GET /v1/artifacts/{run}/files?artifact=&version=, a version's files as a tar stream; X-Artifact says which.
func (s *Service) RunGet(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	version, _ := strconv.Atoi(r.URL.Query().Get("version"))
	v, err := s.Version(r.Context(), t.ProjectID, r.URL.Query().Get("artifact"), int32(version))
	if err != nil {
		httpErr(w, err)
		return
	}
	files, err := s.Files(t.ProjectID, v)
	if err != nil {
		httpErr(w, err)
		return
	}
	meta, _ := json.Marshal(map[string]any{"artifact": v.Name, "version": v.Version, "kind": v.Kind, "title": v.Title, "entry": v.Entry, "note": v.Note})
	w.Header().Set("X-Artifact", string(meta))
	w.Header().Set("Content-Type", "application/x-tar")
	_ = artifact.WriteTar(w, files)
}

// Raw: GET /v1/artifacts/{project}/{name}/raw?version=&path=, one file of a version (the entry when path is empty).
// A version never changes, so a named one is kept by the browser. It is never a page on the app's own origin: the
// content host serves html with its own headers. Ranges are served, which a video or a sound needs to play.
func (s *Service) Raw(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	version, _ := strconv.Atoi(q.Get("version"))
	v, err := s.Version(r.Context(), r.PathValue("project"), r.PathValue("name"), int32(version))
	if err != nil {
		httpErr(w, err)
		return
	}
	e, err := entryOf(v, q.Get("path"))
	if err != nil {
		httpErr(w, err)
		return
	}
	etag := `"` + e.Sha256 + `"`
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("X-Artifact-Version", itoa(v.Version))
	if version > 0 {
		h.Set("Cache-Control", "private, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "private, no-cache")
	}
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	b, err := s.bytesOf(r.PathValue("project"), e)
	if err != nil {
		httpErr(w, err)
		return
	}
	h.Set("Content-Type", e.Mime)
	h.Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'")
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
}

// RunComments: GET /v1/artifacts/{run}/comments?artifact=, an artifact's comments with their answers.
func (s *Service) RunComments(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	name := r.URL.Query().Get("artifact")
	cs, err := s.Comments(r.Context(), t.ProjectID, name)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"artifact": name, "comments": cs})
}

// RunReply: POST /v1/artifacts/{run}/comments {"comment", "text"}, the thread's answer to a comment on its artifact.
func (s *Service) RunReply(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	var body struct {
		Comment string `json:"comment"`
		Text    string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		http.Error(w, "the body is {\"comment\", \"text\"}", http.StatusBadRequest)
		return
	}
	c, err := s.Reply(r.Context(), t, body.Comment, body.Text)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"comment": c.ReplyTo, "answer": c.Id, "answered": true})
}

// RunRows: GET /v1/artifacts/{run}/rows?artifact=, a page's data, by key.
func (s *Service) RunRows(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	name := r.URL.Query().Get("artifact")
	rows, err := s.Rows(r.Context(), t.ProjectID, name)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"artifact": name, "rows": rowsJSON(rows)})
}

// RunRowsSet: POST /v1/artifacts/{run}/rows {"artifact", "set": {key: value}, "delete": [key]}, a change to the data
// of a page the thread made (or a run of its schedule did), answered with every row after it.
func (s *Service) RunRowsSet(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.runOf(w, r)
	if !ok {
		return
	}
	var body struct {
		Artifact string                     `json:"artifact"`
		Set      map[string]json.RawMessage `json:"set"`
		Delete   []string                   `json:"delete"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&body); err != nil {
		http.Error(w, "the body is {\"artifact\", \"set\": {key: value}, \"delete\": [key]}", http.StatusBadRequest)
		return
	}
	a, err := s.q.GetArtifact(r.Context(), store.GetArtifactParams{ProjectID: t.ProjectID, Name: body.Artifact})
	if err != nil {
		httpErr(w, notFound(err, "the project has no artifact "+body.Artifact))
		return
	}
	if a.ThreadID != t.ID && !s.sameSchedule(r.Context(), a.ThreadID, t.ID) {
		http.Error(w, a.Name+"'s rows are changed by the thread that made it and by the people using it: tell the coordinator what should change", http.StatusForbidden)
		return
	}
	for _, k := range body.Delete {
		if err := s.DeleteRow(r.Context(), t.ProjectID, a.Name, k); err != nil {
			httpErr(w, err)
			return
		}
	}
	for k, v := range body.Set {
		if _, err := s.PutRow(r.Context(), t.Title, t.ProjectID, a.Name, k, string(v)); err != nil {
			httpErr(w, err)
			return
		}
	}
	rows, err := s.Rows(r.Context(), t.ProjectID, a.Name)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"artifact": a.Name, "rows": rowsJSON(rows)})
}

// rowsJSON is a page's rows as an agent reads them: each value as JSON, not a string of it.
func rowsJSON(rows []*pb.ArtifactRow) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{"key": r.Key, "value": json.RawMessage(r.ValueJson), "by": r.By, "updated": r.UpdatedMs})
	}
	return out
}
