package workspaces

import (
	"context"
	"net/http"
	"time"

	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/internal/server"
)

// metricsServer is the -metrics listener, nil when the broker was not given one. A scrape asks the open
// workspaces for what it reports at that moment.
func (h *Host) metricsServer() *http.Server {
	srv := metrics.Server(h.cfg.MetricsAddr)
	if srv == nil {
		return nil
	}
	metrics.SetSources(metrics.Sources{RunsGoing: h.runsGoing, NewestBackup: h.newestBackup})
	return srv
}

// open are the workspaces open now.
func (h *Host) open() []*server.Server {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]*server.Server, 0, len(h.servers))
	for _, s := range h.servers {
		out = append(out, s)
	}
	return out
}

// scrapeWait bounds what one scrape asks the database, so a slow database leaves a gap and not a hung collector.
const scrapeWait = 2 * time.Second

func (h *Host) runsGoing() float64 {
	ctx, cancel := context.WithTimeout(context.Background(), scrapeWait)
	defer cancel()
	n := 0
	for _, s := range h.open() {
		n += s.RunsGoing(ctx)
	}
	return float64(n)
}

func (h *Host) newestBackup() (time.Time, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), scrapeWait)
	defer cancel()
	var newest time.Time
	for _, s := range h.open() {
		if at, ok := s.NewestBackup(ctx); ok && at.After(newest) {
			newest = at
		}
	}
	return newest, !newest.IsZero()
}
