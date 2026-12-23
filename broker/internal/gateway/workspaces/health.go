package workspaces

import (
	"context"
	"net/http"
	"time"

	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/internal/server"
	"example.com/app/broker/internal/worker/alive"
)

// openMax is how long a closed workspace may take to open. Every request waits for it, and the first time after an
// update it runs the workspace's migrations.
const openMax = 15 * time.Minute

// watchItself has the broker start over once it is stuck, and tells the service manager that it runs.
func (h *Host) watchItself(ctx context.Context) {
	go h.watch.Run(ctx)
	if err := alive.Notify("READY=1"); err != nil {
		h.logger.Warn("the service manager was not told that the broker runs", "err", err)
	}
	go alive.Beat(ctx)
}

// look asks for what every request needs of the broker itself, and says what did not come.
func (h *Host) look(ctx context.Context) error {
	needs := []alive.Need{
		{What: "its own address", Get: func(ctx context.Context) error {
			_, err := alive.Ask(ctx, h.cfg.HTTPAddr)
			return err
		}},
		alive.Database("a database connection for sign-in", h.pool),
	}
	open := make(chan []*server.Server, 1)
	err := alive.Check(ctx, alive.Need{What: "the list of workspaces", Get: func(context.Context) error { open <- h.open(); return nil }})
	if err != nil {
		if at := h.opening.Load(); at > 0 && time.Since(time.Unix(0, at)) < openMax {
			return nil
		}
		return err
	}
	for _, s := range <-open {
		needs = append(needs, s.Needs()...)
	}
	return alive.Check(ctx, needs...)
}

func (h *Host) stuck(why error) {
	h.logger.Error("the broker is stuck and starts over", "after", h.cfg.StuckAfter, "missing", why)
	if h.Stuck != nil {
		h.Stuck()
	}
}

// health answers ok while the broker works: a check from outside sees what the broker sees of itself.
func (h *Host) health(w http.ResponseWriter, _ *http.Request) {
	if h.watch.Err() != nil {
		http.Error(w, "stuck", http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write([]byte("ok"))
}

// metricsServer is the -metrics listener, nil when the broker was not given one. A scrape asks the open
// workspaces for what it reports at that moment.
func (h *Host) metricsServer() *http.Server {
	srv := metrics.Server(h.cfg.MetricsAddr)
	if srv == nil {
		return nil
	}
	metrics.SetSources(metrics.Sources{NewestBackup: h.newestBackup})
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
