package broker

import (
	"bytes"
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

// A thread's cover is the latest still of its run's screen: computer runs send one every 30 seconds whether or not
// anyone watches. Apps draw it on project covers and thread cards and fetch it again when Last-Modified moves on.
// The newest still per thread lives in memory and in the project's sealed blob store, so a restart keeps it.

type cover struct {
	jpeg []byte
	at   time.Time
}

type coverStore struct {
	mu sync.Mutex
	m  map[string]cover
}

func coverBlob(thread string) string { return "cover-" + thread }

// keepCover stores a run's still as its thread's cover.
func (s *Server) keepCover(ctx context.Context, f *pb.ScreenFrame) {
	if len(f.Jpeg) == 0 || len(f.Jpeg) > 2<<20 {
		return
	}
	run, err := s.q.GetRun(ctx, f.Run)
	if err != nil {
		return
	}
	t, err := s.q.GetThread(ctx, run.ThreadID)
	if err != nil {
		return
	}
	s.covers.mu.Lock()
	if s.covers.m == nil {
		s.covers.m = map[string]cover{}
	}
	s.covers.m[t.ID] = cover{jpeg: f.Jpeg, at: time.Now()}
	s.covers.mu.Unlock()
	if _, err := s.blobs.Put(t.ProjectID, coverBlob(t.ID), bytes.NewReader(f.Jpeg), 4<<20); err != nil {
		s.logger.Warn("keep cover", "thread", t.ID, "err", err)
	}
}

// threadCover serves a thread's latest cover still (404 until its run has sent one).
func (s *Server) threadCover(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t, err := s.q.GetThread(ctx, r.PathValue("id"))
	if err != nil {
		http.Error(w, "no such thread", http.StatusNotFound)
		return
	}
	s.covers.mu.Lock()
	c, ok := s.covers.m[t.ID]
	s.covers.mu.Unlock()
	if !ok {
		var buf bytes.Buffer
		if err := s.blobs.Get(t.ProjectID, coverBlob(t.ID), &buf); err != nil || buf.Len() == 0 {
			http.Error(w, "no cover yet", http.StatusNotFound)
			return
		}
		c = cover{jpeg: buf.Bytes(), at: t.UpdatedAt.Time.Truncate(time.Second)}
		s.covers.mu.Lock()
		if s.covers.m == nil {
			s.covers.m = map[string]cover{}
		}
		if _, raced := s.covers.m[t.ID]; !raced {
			s.covers.m[t.ID] = c
		}
		s.covers.mu.Unlock()
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Cover-Ms", strconv.FormatInt(c.at.UnixMilli(), 10))
	http.ServeContent(w, r, "", c.at, bytes.NewReader(c.jpeg))
}
