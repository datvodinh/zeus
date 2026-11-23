package broker

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/blob"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/common/ids"
)

// keepCheckpoints is how many checkpoints a thread keeps; older ones are deleted as new ones arrive.
const keepCheckpoints = 3

// checkpointPut takes a thread's work at a turn end from the machine running it, sealed with the project's key.
func (s *Server) checkpointPut(w http.ResponseWriter, r *http.Request) {
	m, _, code, why := s.certMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return
	}
	ctx := r.Context()
	run, err := s.q.GetRun(ctx, r.PathValue("run"))
	if err != nil || text(run.MachineID) != m.ID {
		http.Error(w, "no such run on this machine", http.StatusNotFound)
		return
	}
	t, err := s.q.GetThread(ctx, run.ThreadID)
	if err != nil {
		http.Error(w, "no such thread", http.StatusNotFound)
		return
	}
	raw, _ := base64.StdEncoding.DecodeString(r.Header.Get("X-Checkpoint-Meta"))
	var meta struct {
		Kind    string   `json:"kind"`
		Pushed  string   `json:"pushed"`
		Dropped []string `json:"dropped"`
	}
	if json.Unmarshal(raw, &meta) != nil || (meta.Kind != "git" && meta.Kind != "files") {
		http.Error(w, "bad checkpoint meta", http.StatusBadRequest)
		return
	}
	id := ids.New("ck")
	n, err := s.blobs.Put(t.ProjectID, id, r.Body, s.cfg.CheckpointMaxBytes)
	if errors.Is(err, blob.ErrTooBig) {
		s.checkpointTooBig(context.WithoutCancel(ctx), t, run, meta.Kind)
		http.Error(w, "checkpoint is over the size limit", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		s.logger.Error("checkpoint put", "run", run.ID, "err", err)
		http.Error(w, "could not keep the checkpoint", http.StatusInternalServerError)
		return
	}
	if _, err := s.q.AddCheckpoint(ctx, store.AddCheckpointParams{ID: id, ThreadID: t.ID, RunID: run.ID, MachineID: ptext(m.ID), Size: n, Meta: raw}); err != nil {
		_ = s.blobs.Delete(id)
		http.Error(w, "could not keep the checkpoint", http.StatusInternalServerError)
		return
	}
	if rows, err := s.q.ListCheckpoints(ctx, t.ID); err == nil {
		for i, c := range rows {
			if i >= keepCheckpoints {
				s.dropCheckpoint(ctx, c)
			}
		}
	}
	s.audit(ctx, m.ID, "checkpoint.put", map[string]any{"thread": t.ID, "run": run.ID, "bytes": n, "kind": meta.Kind, "pushed": meta.Pushed, "left_out": len(meta.Dropped)})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "bytes": n})
}

// checkpointGet hands the run's machine the thread's latest checkpoint, for a run that starts on another computer.
func (s *Server) checkpointGet(w http.ResponseWriter, r *http.Request) {
	m, _, code, why := s.certMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return
	}
	ctx := r.Context()
	run, err := s.q.GetRun(ctx, r.PathValue("run"))
	if err != nil || text(run.MachineID) != m.ID || (run.State != "starting" && run.State != "running") {
		http.Error(w, "no such live run on this machine", http.StatusNotFound)
		return
	}
	t, err := s.q.GetThread(ctx, run.ThreadID)
	if err != nil {
		http.Error(w, "no such thread", http.StatusNotFound)
		return
	}
	c, err := s.q.LatestCheckpoint(ctx, t.ID)
	if err != nil {
		http.Error(w, "this thread has no checkpoint", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	if err := s.blobs.Get(t.ProjectID, c.ID, w); err != nil {
		s.logger.Error("checkpoint get", "checkpoint", c.ID, "err", err)
	}
	s.audit(ctx, m.ID, "checkpoint.get", map[string]string{"thread": t.ID, "run": run.ID, "checkpoint": c.ID})
}

// checkpointFor is the checkpoint a new run restores: the latest one, when it was made on another machine.
func (s *Server) checkpointFor(ctx context.Context, t store.Thread, run store.Run) *pb.Checkpoint {
	c, err := s.q.LatestCheckpoint(ctx, t.ID)
	if err != nil || text(c.MachineID) == text(run.MachineID) {
		return nil
	}
	return &pb.Checkpoint{Id: c.ID, MetaJson: string(c.Meta), Size: c.Size, FromMachine: s.machineName(ctx, text(c.MachineID))}
}

func (s *Server) dropCheckpoint(ctx context.Context, c store.Checkpoint) {
	if err := s.blobs.Delete(c.ID); err != nil {
		s.logger.Error("delete checkpoint", "checkpoint", c.ID, "err", err)
		return
	}
	_ = s.q.DeleteCheckpoint(ctx, c.ID)
}

// sweepCheckpoints deletes the checkpoints of threads resolved more than CheckpointKeep ago.
func (s *Server) sweepCheckpoints(ctx context.Context) {
	rows, err := s.q.ExpiredCheckpoints(ctx, tsz(time.Now().Add(-s.cfg.CheckpointKeep)))
	if err != nil {
		return
	}
	for _, c := range rows {
		s.dropCheckpoint(ctx, c)
	}
}

// checkpointTooBig: the work is over the size a move carries. A git worktree can go to origin as a work branch,
// which you approve in the Inbox; plain folders say a move starts from the summary.
func (s *Server) checkpointTooBig(ctx context.Context, t store.Thread, run store.Run, kind string) {
	limit := fmt.Sprintf("%d MB", s.cfg.CheckpointMaxBytes>>20)
	if s.cfg.CheckpointMaxBytes < 1<<20 {
		limit = fmt.Sprintf("%d KB", s.cfg.CheckpointMaxBytes>>10)
	}
	if kind != "git" {
		s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "cktoobig:" + t.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
			Text: "The work is over " + limit + ", too big to carry to another computer; a move would start from the summary"}}})
		return
	}
	pattern := "push_branch|" + t.ID
	if rows, err := s.q.PendingByPattern(ctx, pattern); err == nil && len(rows) > 0 {
		return
	}
	branch := "thread/" + t.ID
	ap := &pb.Approval{
		Id: ids.New("ap"), Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, Env: envOf(t), Action: "push_branch",
		Detail: "git push origin " + branch, Risk: "medium", Status: "pending", Count: 1, Harness: run.Harness,
		Why:       "The work is over " + limit + ", too big to carry if this thread moves to another computer. Pushing it as a work branch lets a move fetch it.",
		Facts:     []string{"branch " + branch, "repo " + needsFromJSON(t.Needs).Repo},
		Machine:   text(run.MachineID),
		CreatedMs: time.Now().UnixMilli(), ExpiresMs: time.Now().Add(7 * 24 * time.Hour).UnixMilli(),
	}
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		ap.ProjectName = pr.Name
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, ThreadID: ptext(t.ID), ProjectID: ptext(t.ProjectID), RunID: ptext(run.ID), Pattern: pattern, Body: b,
		ExpiresAt: tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		s.logger.Error("push card", "err", err)
		return
	}
	s.publishApproval(ctx, ap, t)
}

// pushDecided: you allowed pushing the work branch; the machine running the thread pushes it and checkpoints the
// branch instead of the files.
func (s *Server) pushDecided(ctx context.Context, ap *pb.Approval, allowed bool) {
	if !allowed {
		return
	}
	branch := ""
	for _, f := range ap.Facts {
		if v, ok := strings.CutPrefix(f, "branch "); ok {
			branch = v
		}
	}
	run, err := s.q.ActiveRunForThread(ctx, ap.Thread)
	if err != nil || branch == "" {
		s.emit(ctx, eventlog.ThreadStream(ap.Thread), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: "The work branch is pushed at the next turn end, when the thread runs again"}}})
		return
	}
	if d := s.daemonFor(text(run.MachineID)); d != nil {
		_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunPushBranch{RunPushBranch: &pb.RunPushBranch{Run: run.ID, Branch: branch}}})
	}
}

// checklistText is the thread's latest checklist, for a run that continues elsewhere.
func (s *Server) checklistText(ctx context.Context, thread string) string {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"plan"}, 1)
	if err != nil || len(evs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, st := range evs[0].GetPlan().GetSteps() {
		fmt.Fprintf(&b, "- [%s] %s\n", st.State, st.Text)
	}
	return strings.TrimSpace(b.String())
}
