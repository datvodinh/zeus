package broker

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// Steps (contract section 15): one ordered list per thread of everything its agents did, every computer action and
// every tool call, numbered across runs. A computer step keeps the screen as it was after the action.

func stepBlob(thread string, index int32) string { return fmt.Sprintf("step-%s-%d", thread, index) }

// numberStep gives a daemon's step its place in the thread and keeps its screenshot.
func (s *Server) numberStep(ctx context.Context, r store.Run, ev *pb.StreamEvent, st *pb.Step) {
	s.stepsMu.Lock()
	n, ok := s.steps[r.ThreadID]
	if !ok {
		if last, err := s.log.Last(ctx, eventlog.ThreadStream(r.ThreadID), []string{"step"}, 1); err == nil && len(last) == 1 {
			n = last[0].GetStep().GetIndex()
		}
	}
	n++
	if s.steps == nil {
		s.steps = map[string]int32{}
	}
	s.steps[r.ThreadID] = n
	s.stepsMu.Unlock()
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

// captionScreen puts the latest computer step on the run's live screen.
func (s *Server) captionScreen(ctx context.Context, r store.Run, evs []*pb.StreamEvent) {
	var last *pb.Step
	for _, ev := range evs {
		if st := ev.GetStep(); st != nil && st.Kind == "computer" {
			last = st
		}
	}
	if last == nil {
		return
	}
	key := s.physKey("run:" + r.ID)
	s.mu.Lock()
	_, you := s.driving[key]
	s.mu.Unlock()
	driving := "agent"
	if you {
		driving = "you"
	}
	s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{
		Run: r.ID, Live: true, Driving: driving, StepLabel: last.Label, StepIndex: last.Index}}})
}

// threadSteps pages a thread's steps, oldest first.
func (s *Server) threadSteps(ctx context.Context, q *pb.ThreadSteps) (*pb.Steps, error) {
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

// stepShot serves a computer step's screenshot to a signed-in app.
func (s *Server) stepShot(w http.ResponseWriter, r *http.Request) {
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
