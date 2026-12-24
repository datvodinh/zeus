package daemon

import (
	"context"

	pb "example.com/app/shared/gen/protocolv1"
)

// A run is of an agent whose journal is here (agents), which goes on when this daemon ends, or of today's core (runner).

func (d *Daemon) runs() []string { return append(d.runner.IDs(), d.agents.IDs()...) }

func (d *Daemon) openAgents(ctx context.Context) error {
	err := d.agents.Open(ctx)
	if err != nil {
		d.log.Error("the agents' journals cannot be opened", "err", err)
	}
	return err
}

// held is how much would end with this daemon: the runs of today's core, the coordinators' turns, and the desktops of runs.
// An agent whose journal is here goes on with the next one.
func (d *Daemon) held() int { return len(d.runner.IDs()) + d.coord.Count() + d.desks.Count() }

// busy says that an agent works in a thread's folder now.
func (d *Daemon) busy(thread string) bool { return d.agents.Busy(thread) || d.runner.Busy(thread) }

func (d *Daemon) pushBranch(ctx context.Context, b *pb.RunPushBranch) {
	d.agents.PushBranch(ctx, b)
	d.runner.PushBranch(ctx, b)
}
