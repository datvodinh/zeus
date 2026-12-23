package workplace

import (
	"context"
	"os"
	"path/filepath"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
)

// Diff answers the broker with what a thread's work folder here changes against its base.
func (d *Places) Diff(ctx context.Context, g *pb.DiffGet) {
	rep := &pb.DiffReport{Id: g.Id}
	dir := filepath.Join(d.cfg.WorkDir, g.Thread)
	if filepath.IsLocal(g.Thread) {
		if _, err := os.Stat(dir); err == nil {
			ch, ok, err := checkpoint.Work(dir, g.Thread, d.scannerFor(g.Thread))
			rep.Changes, rep.Found = ch, ok
			if err != nil {
				rep.Error = err.Error()
			}
		}
	}
	if _, err := d.call(ctx, &pb.Request{Params: &pb.Request_DiffReport{DiffReport: rep}}); err != nil {
		d.log.Warn("diff report", "thread", g.Thread, "err", err)
	}
}

// scannerFor knows the secrets of the thread's agent, while one is here.
func (d *Places) scannerFor(thread string) checkpoint.Scanner {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.here {
		if p.a.Thread.GetId() == thread {
			return p.scanner()
		}
	}
	return checkpoint.Scanner{}
}
