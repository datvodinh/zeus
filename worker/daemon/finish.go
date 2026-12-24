package daemon

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/setup"
)

// HarnessCLIs are the agent CLIs this account can run: the ones the daemon was pointed at, then those on PATH.
func HarnessCLIs(cfg Config) []string {
	return slices.DeleteFunc(harnessesOf(cfg), func(n string) bool {
		a, _ := adapters.Get(n)
		return a.Binary() == ""
	})
}

func harnessesOf(cfg Config) []string {
	var out []string
	for _, n := range adapters.Names() {
		a, _ := adapters.Get(n)
		has := cfg.HarnessBins[n] != ""
		if bin := a.Binary(); !has && bin == "" {
			has = n != "computer-use" || len(cfg.SidecarCmd) > 0
		} else if !has {
			_, err := exec.LookPath(bin)
			has = err == nil
		}
		if has {
			out = append(out, n)
		}
	}
	return out
}

func (d *Daemon) harnessesNow() []string {
	now := d.Facts().Harnesses
	if d.had != nil && !slices.Equal(now, d.had) {
		d.setup.look(d.cfg)
	}
	d.had = now
	return now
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
