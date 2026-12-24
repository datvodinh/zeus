// Package steps keeps, for each thread, one ordered list of everything its agents did: every computer action and every
// tool call, numbered across runs (contract section 15). A computer step keeps the screen as it was after the action.
package steps

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"example.com/app/project/blob"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Service numbers a thread's steps across runs and keeps their screenshots.
type Service struct {
	q      *store.Queries
	log    *eventlog.Log
	blobs  *blob.Store
	logger *slog.Logger

	mu sync.Mutex
	n  map[string]int32 // thread -> last step number
}

func New(q *store.Queries, log *eventlog.Log, blobs *blob.Store, logger *slog.Logger) *Service {
	return &Service{q: q, log: log, blobs: blobs, logger: logger, n: map[string]int32{}}
}

// Of is the step that a tool call makes once it is over, or nil. Computer tools make theirs when they act.
func Of(ev *pb.StreamEvent) *pb.StreamEvent {
	tc := ev.GetToolCall()
	if tc == nil || (tc.Status != "completed" && tc.Status != "failed") || tc.Tool.GetCategory() == "computer" || tc.Tool.GetTitle() == "" {
		return nil
	}
	status := "done"
	if tc.Status == "failed" {
		status = "failed"
	}
	return Event(&pb.Step{Kind: "tool", Label: tc.Tool.GetTitle(), Detail: tc.Tool.GetNative(), Status: status, AtMs: ev.TsMs})
}

// Event is a step as an event, made now when it does not say when. It has no number and its screenshot is in it, until
// Number.
func Event(st *pb.Step) *pb.StreamEvent {
	if st.AtMs == 0 {
		st.AtMs = time.Now().UnixMilli()
	}
	return &pb.StreamEvent{TsMs: st.AtMs, Body: &pb.StreamEvent_Step{Step: st}}
}

func stepBlob(thread string, index int32) string { return fmt.Sprintf("step-%s-%d", thread, index) }

// Number gives a daemon's step its place in the thread and keeps its screenshot.
func (s *Service) Number(ctx context.Context, r store.Run, ev *pb.StreamEvent, st *pb.Step) {
	s.mu.Lock()
	n, ok := s.n[r.ThreadID]
	if !ok {
		if last, err := s.log.Last(ctx, eventlog.ThreadStream(r.ThreadID), []string{"step"}, 1); err == nil && len(last) == 1 {
			n = last[0].GetStep().GetIndex()
		}
	}
	n++
	s.n[r.ThreadID] = n
	s.mu.Unlock()
	st.Index = n
	ev.Id = fmt.Sprintf("step:%d", n)
	if st.AtMs == 0 {
		st.AtMs = time.Now().UnixMilli()
	}
	if len(st.Screenshot) > 0 && len(st.Screenshot) <= 4<<20 {
		if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
			if _, err := s.blobs.Put(t.ProjectID, stepBlob(t.ID, n), bytes.NewReader(st.Screenshot), 4<<20); err == nil {
				st.ScreenshotBlob = stepBlob(t.ID, n)
			} else {
				s.logger.Warn("keep step screenshot", "thread", t.ID, "err", err)
			}
		}
	}
	st.Screenshot = nil
}

// Forget has the next step of a thread numbered after the last one stored: the ones numbered since then are not.
func (s *Service) Forget(thread string) {
	s.mu.Lock()
	delete(s.n, thread)
	s.mu.Unlock()
}

// Page pages a thread's steps, oldest first.
func (s *Service) Page(ctx context.Context, q *pb.ThreadSteps) (*pb.Steps, error) {
	if _, err := s.q.GetThread(ctx, q.Thread); err != nil {
		return nil, wire.Errf("not_found", "no such thread")
	}
	limit := int(q.Limit)
	if limit <= 0 {
		limit = 200
	}
	limit = min(limit, 500)
	evs, err := s.log.Steps(ctx, eventlog.ThreadStream(q.Thread), max(int(q.After), 0), limit)
	if err != nil {
		return nil, err
	}
	out := &pb.Steps{}
	for _, ev := range evs {
		if st := ev.GetStep(); st != nil {
			out.Steps = append(out.Steps, st)
		}
	}
	return out, nil
}

// Shot serves a computer step's screenshot to a signed-in app.
func (s *Service) Shot(w http.ResponseWriter, r *http.Request) {
	t, err := s.q.GetThread(r.Context(), r.PathValue("id"))
	if err != nil {
		http.Error(w, "no such thread", http.StatusNotFound)
		return
	}
	n, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || n <= 0 {
		http.Error(w, "no such step", http.StatusNotFound)
		return
	}
	var buf bytes.Buffer
	if err := s.blobs.Get(t.ProjectID, stepBlob(t.ID, int32(n)), &buf); err != nil || buf.Len() == 0 {
		http.Error(w, "no screenshot for this step", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
	_, _ = w.Write(buf.Bytes())
}
