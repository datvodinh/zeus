package threads

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/blob"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// CheckpointHost is what checkpoints need from the rest of the broker.
type CheckpointHost interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	MachineName(ctx context.Context, id string) string
	EmitThreadState(ctx context.Context, t store.Thread)
}

// CheckpointConfig is the size a checkpoint may have and how long a resolved thread's are kept.
type CheckpointConfig struct {
	MaxBytes int64
	Keep     time.Duration
}

// Checkpoints keeps a thread's work at each turn end, so a run can go on from it on another computer.
type Checkpoints struct {
	cfg     CheckpointConfig
	q       *store.Queries
	log     *eventlog.Log
	blobs   *blob.Store
	pairing seam.Certs
	online  *computers.Online
	logger  *slog.Logger
	host    CheckpointHost

	// mu guards cfg, which a computer takes from its mirror (SetLimits), and workBranches.
	mu sync.Mutex
	// workBranches are the threads whose work branch was pushed because the work outgrew a checkpoint.
	workBranches map[string]bool
}

func NewCheckpoints(cfg CheckpointConfig, q *store.Queries, log *eventlog.Log, blobs *blob.Store, pairing seam.Certs, online *computers.Online,
	logger *slog.Logger, host CheckpointHost,
) *Checkpoints {
	return &Checkpoints{cfg: cfg, q: q, log: log, blobs: blobs, pairing: pairing, online: online, logger: logger, host: host, workBranches: map[string]bool{}}
}

// keepCheckpoints is how many checkpoints a thread keeps; older ones are deleted as new ones arrive.
const keepCheckpoints = 3

// Put takes a thread's work at a turn end from the machine running it, sealed with the project's key.
func (s *Checkpoints) Put(w http.ResponseWriter, r *http.Request) {
	mid, code, why := s.pairing.CertMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return
	}
	ctx := r.Context()
	run, err := s.q.GetRun(ctx, r.PathValue("run"))
	if err != nil || pgval.Text(run.MachineID) != mid {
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
		// Line is the last one in the journal of the thread's agent whose work this has; 0 for an agent without one.
		Line int64 `json:"line"`
		// Counts are what the work changes; a checkpoint whose work went to a branch has none.
		Files     int32 `json:"changed_files"`
		Additions int32 `json:"additions"`
		Deletions int32 `json:"deletions"`
	}
	if json.Unmarshal(raw, &meta) != nil || (meta.Kind != "git" && meta.Kind != "files") || meta.Line < 0 {
		http.Error(w, "bad checkpoint meta", http.StatusBadRequest)
		return
	}
	id := ids.New("ck")
	n, err := s.blobs.Put(t.ProjectID, id, r.Body, s.limits().MaxBytes)
	if err == nil && r.ContentLength >= 0 && n != r.ContentLength {
		// A broker of an earlier version passes an upload that broke off on as if it were whole.
		err = errors.Join(fmt.Errorf("%d bytes came of %d", n, r.ContentLength), s.blobs.Delete(id))
	}
	if errors.Is(err, blob.ErrTooBig) {
		s.tooBig(context.WithoutCancel(ctx), t, run, meta.Kind)
		http.Error(w, "checkpoint is over the size limit", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		s.logger.Error("checkpoint put", "run", run.ID, "err", err)
		http.Error(w, "could not keep the checkpoint", http.StatusInternalServerError)
		return
	}
	if _, err := s.q.AddCheckpoint(ctx, store.AddCheckpointParams{ID: id, ThreadID: t.ID, RunID: run.ID, MachineID: pgval.PText(mid), Size: n, Meta: raw}); err != nil {
		_ = s.blobs.Delete(id)
		http.Error(w, "could not keep the checkpoint", http.StatusInternalServerError)
		return
	}
	rows, _ := s.q.ListCheckpoints(ctx, t.ID)
	if len(rows) > 0 && rows[0].ID == id && meta.Kind == "git" && meta.Pushed == "" {
		s.keepChanges(ctx, t, &pb.Changes{Files: meta.Files, Additions: meta.Additions, Deletions: meta.Deletions, AsOfMs: time.Now().UnixMilli()})
	}
	for _, c := range rows[min(keepCheckpoints, len(rows)):] {
		s.drop(ctx, c)
	}
	s.host.Audit(ctx, mid, "checkpoint.put", map[string]any{"thread": t.ID, "run": run.ID, "bytes": n, "kind": meta.Kind, "pushed": meta.Pushed, "left_out": len(meta.Dropped)})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "bytes": n})
}

// keepChanges stores how much the thread's work changes and tells the apps when that is new.
func (s *Checkpoints) keepChanges(ctx context.Context, t store.Thread, c *pb.Changes) {
	was := &pb.Changes{}
	_ = jsonIn.Unmarshal(t.Changes, was)
	if was.Files == c.Files && was.Additions == c.Additions && was.Deletions == c.Deletions {
		return
	}
	b, err := protojson.Marshal(c)
	if err != nil {
		return
	}
	nt, err := s.q.SetThreadChanges(ctx, store.SetThreadChangesParams{ID: t.ID, Changes: b})
	if err != nil {
		return
	}
	s.host.EmitThreadState(ctx, nt)
}

// Get hands the run's machine the thread's latest checkpoint, for a run that starts on another computer.
func (s *Checkpoints) Get(w http.ResponseWriter, r *http.Request) {
	mid, code, why := s.pairing.CertMachine(r)
	if code != 0 {
		http.Error(w, why, code)
		return
	}
	ctx := r.Context()
	run, err := s.q.GetRun(ctx, r.PathValue("run"))
	if err != nil || pgval.Text(run.MachineID) != mid || (run.State != "starting" && run.State != "running") {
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
	// Whoever gets less of it than this knows that it is not whole.
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Length", strconv.FormatInt(c.Size, 10))
	sent := &begun{Writer: w}
	if err := s.blobs.Get(t.ProjectID, c.ID, sent); err != nil {
		s.logger.Error("checkpoint get", "checkpoint", c.ID, "err", err)
		switch {
		case sent.has:
		case errors.Is(err, os.ErrNotExist):
			http.Error(w, "the checkpoint is not there any more", http.StatusNotFound)
		default:
			http.Error(w, "could not read the checkpoint", http.StatusInternalServerError)
		}
		return
	}
	s.host.Audit(ctx, mid, "checkpoint.get", map[string]string{"thread": t.ID, "run": run.ID, "checkpoint": c.ID})
}

// begun says whether something was written.
type begun struct {
	io.Writer
	has bool
}

func (b *begun) Write(p []byte) (int, error) {
	b.has = true
	return b.Writer.Write(p)
}

// For is the checkpoint a new run restores: the latest one, when it was made on another machine.
func (s *Checkpoints) For(ctx context.Context, t store.Thread, run store.Run) *pb.Checkpoint {
	c, err := s.q.LatestCheckpoint(ctx, t.ID)
	if err != nil || pgval.Text(c.MachineID) == pgval.Text(run.MachineID) {
		return nil
	}
	return &pb.Checkpoint{Id: c.ID, MetaJson: string(c.Meta), Size: c.Size, FromMachine: s.host.MachineName(ctx, pgval.Text(c.MachineID))}
}

func (s *Checkpoints) drop(ctx context.Context, c store.Checkpoint) {
	if err := s.blobs.Delete(c.ID); err != nil {
		s.logger.Error("delete checkpoint", "checkpoint", c.ID, "err", err)
		return
	}
	_ = s.q.DeleteCheckpoint(ctx, c.ID)
}

// Sweep deletes the checkpoints of threads resolved more than CheckpointKeep ago.
func (s *Checkpoints) Sweep(ctx context.Context) {
	rows, err := s.q.ExpiredCheckpoints(ctx, pgval.Tsz(time.Now().Add(-s.limits().Keep)))
	if err != nil {
		return
	}
	for _, c := range rows {
		s.drop(ctx, c)
	}
}

// SetLimits has a checkpoint be at most maxBytes and a resolved thread's be kept keep, from now on; a value that is
// not positive leaves it as it was.
func (s *Checkpoints) SetLimits(maxBytes int64, keep time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if maxBytes > 0 {
		s.cfg.MaxBytes = maxBytes
	}
	if keep > 0 {
		s.cfg.Keep = keep
	}
}

func (s *Checkpoints) limits() CheckpointConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// tooBig: the work is over the size a move carries. A git worktree goes to origin as a work branch (a
// branch of its own, never the default one), so a move fetches it; plain folders say a move starts from the summary.
func (s *Checkpoints) tooBig(ctx context.Context, t store.Thread, run store.Run, kind string) {
	maxBytes := s.limits().MaxBytes
	limit := fmt.Sprintf("%d MB", maxBytes>>20)
	if maxBytes < 1<<20 {
		limit = fmt.Sprintf("%d KB", maxBytes>>10)
	}
	if kind != "git" {
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "cktoobig:" + t.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
			Text: "The work is over " + limit + ", too big to carry to another computer; a move would start from the summary",
		}}})
		return
	}
	branch := "thread/" + t.ID
	s.mu.Lock()
	pushed := s.workBranches[t.ID]
	s.workBranches[t.ID] = true
	s.mu.Unlock()
	if pushed {
		return
	}
	s.host.Audit(ctx, "thread:"+t.ID, "checkpoint.push_branch", map[string]string{"branch": branch, "run": run.ID})
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "cktoobig:" + t.ID, Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{
		Text: "The work is over " + limit + ", so it is pushed as the work branch " + branch + " for a move to fetch",
	}}})
	if d := s.online.Get(pgval.Text(run.MachineID)); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunPushBranch{RunPushBranch: &pb.RunPushBranch{Run: run.ID, Branch: branch}}})
	}
}

// PushDecided: an older Inbox card for pushing the work branch was allowed; the machine running the thread pushes it.
func (s *Checkpoints) PushDecided(ctx context.Context, ap *pb.Approval, allowed bool) {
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
		s.host.Emit(ctx, eventlog.ThreadStream(ap.Thread), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: "The work branch is pushed at the next turn end, when the thread runs again"}}})
		return
	}
	if d := s.online.Get(pgval.Text(run.MachineID)); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunPushBranch{RunPushBranch: &pb.RunPushBranch{Run: run.ID, Branch: branch}}})
	}
}

// ChecklistText is the thread's latest checklist, for a run that continues elsewhere.
func (s *Checkpoints) ChecklistText(ctx context.Context, thread string) string {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"plan"}, 1)
	if err != nil || len(evs) == 0 {
		return ""
	}
	return checklist(evs[0].GetPlan())
}

func checklist(p *pb.PlanUpdate) string {
	var b strings.Builder
	for _, st := range p.GetSteps() {
		fmt.Fprintf(&b, "- [%s] %s\n", st.State, st.Text)
	}
	return strings.TrimSpace(b.String())
}
