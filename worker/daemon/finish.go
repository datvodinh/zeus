package daemon

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/setup"
)

// HarnessCLIs are the agent CLIs this account can run: the ones the daemon was pointed at, then those on PATH.
func HarnessCLIs(cfg Config) []string {
	var out []string
	for _, n := range adapters.Names() {
		a, _ := adapters.Get(n)
		if a.Binary() == "" {
			continue
		}
		if cfg.HarnessBins[n] != "" {
			out = append(out, n)
		} else if _, err := exec.LookPath(a.Binary()); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// finishSetup is the computer's Finish setup list, worked out at start and each hour after.
type finishSetup struct {
	mu    sync.Mutex
	items []*pb.SetupItem
}

func (f *finishSetup) look(cfg Config) {
	items := setup.List(setup.Probe(HarnessCLIs(cfg), ""))
	f.mu.Lock()
	f.items = items
	f.mu.Unlock()
}

func (f *finishSetup) now() []*pb.SetupItem {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.items
}

func (f *finishSetup) watch(ctx context.Context, cfg Config, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			f.look(cfg)
		}
	}
}

// setupKey tells two lists apart, so a heartbeat carries the list only when it changed.
func setupKey(items []*pb.SetupItem) string {
	var b strings.Builder
	for _, it := range items {
		b.WriteString(it.Key + "\x00" + it.Title + "\x00" + it.Text + "\x00" + it.Command + "\x01")
	}
	return b.String()
}
