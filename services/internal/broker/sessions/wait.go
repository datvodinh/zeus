package sessions

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/app/services/internal/broker/db/gen/store"
)

type waits struct {
	mu      sync.Mutex
	replies map[string]chan store.PeerMessage
	// waits: a thread waiting on sessions_wait, by the thread waiting.
	waits map[string]*spawnWait
}

type spawnWait struct {
	ids   []string
	timer *time.Timer
}

// wait: the caller ends its turn; the broker wakes it with the first finished result, or a timeout notice.
func (s *Service) wait(ctx context.Context, t store.Thread, args map[string]any) (string, error) {
	want := anyStrings(args["ids"])
	if len(want) == 0 {
		return "", bad("ids is empty")
	}
	for _, id := range want {
		o, err := s.peer(ctx, t, id)
		if err != nil {
			return "", err
		}
		if st := s.status(ctx, o); st == "done" || st == "failed" || (st == "idle" && o.State != "paused") {
			b, _ := json.Marshal(map[string]string{"status": "finished", "id": o.ID, "state": st, "summary": cut(s.hub.LastSummary(ctx, o.ID))})
			return string(b), nil
		}
	}
	timeout := time.Duration(num(args["timeout_s"])) * time.Second
	if timeout <= 0 || timeout > 24*time.Hour {
		timeout = time.Hour
	}
	w := &spawnWait{ids: want}
	tid := t.ID
	w.timer = time.AfterFunc(timeout, func() {
		s.waits.mu.Lock()
		cur := s.waits.waits[tid]
		if cur == w {
			delete(s.waits.waits, tid)
		}
		s.waits.mu.Unlock()
		if cur == w {
			s.hub.Deliver(context.Background(), tid, fmt.Sprintf("sessions_wait timed out after %s; still running: %s", timeout, strings.Join(want, ", ")), "system", false)
		}
	})
	s.waits.mu.Lock()
	if old := s.waits.waits[tid]; old != nil {
		old.timer.Stop()
	}
	s.waits.waits[tid] = w
	s.waits.mu.Unlock()
	return `{"status":"waiting","note":"End your turn now; you will be woken when one of them finishes."}`, nil
}

// waitersFor: threads waiting on finished, removed from the wait list.
func (s *Service) waitersFor(finished string) []string {
	s.waits.mu.Lock()
	defer s.waits.mu.Unlock()
	var out []string
	for tid, w := range s.waits.waits {
		if slices.Contains(w.ids, finished) {
			w.timer.Stop()
			delete(s.waits.waits, tid)
			out = append(out, tid)
		}
	}
	return out
}

// Finished tells anyone waiting on it, and the parent when its turn ended (not again when it is resolved).
func (s *Service) Finished(ctx context.Context, t store.Thread, summary string, parent bool) {
	st := s.status(ctx, t)
	tail, _ := json.Marshal(map[string]string{"finished": t.ID, "state": st})
	note := fmt.Sprintf("Sub-thread %q (%s) finished: %s\n%s", t.Title, t.ID, summary, tail)
	waiting := s.waitersFor(t.ID)
	if parent && t.ParentID.Valid && !slices.Contains(waiting, t.ParentID.String) {
		s.hub.Deliver(ctx, t.ParentID.String, note, "system", false)
	}
	for _, w := range waiting {
		s.hub.Deliver(ctx, w, fmt.Sprintf("sessions_wait: %q (%s) %s: %s\n%s", t.Title, t.ID, st, summary, tail), "system", false)
	}
}
