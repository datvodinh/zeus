package desktops

import (
	"context"
	"slices"
	"strings"

	"example.com/app/worker/daemon/desktops/holder"
	"example.com/app/worker/daemon/sidecar"
)

// start has the sidecar of the real screen here, and that of a run in a process of its own.
func (k *Desktop) start(ctx context.Context, box *holder.Box) (*sidecar.Client, error) {
	if k.standing {
		return sidecar.Start(ctx, k.cmd)
	}
	if box == nil {
		made, err := holder.Make(ctx, k.d.cfg.Dir, strings.TrimPrefix(k.id, "run:"), k.cmd, k.d.cfg.Keep...)
		if err != nil {
			return nil, err
		}
		k.mu.Lock()
		if ctx.Err() != nil {
			k.mu.Unlock()
			k.d.end(made)
			return nil, ctx.Err()
		}
		k.box, box = made, made
		k.mu.Unlock()
	}
	return box.Desktop(ctx)
}

// end ends a run's desktop. It is told so at once, and ends whatever becomes of this daemon.
func (d *Set) end(box *holder.Box) {
	if box == nil {
		return
	}
	wait := box.End()
	go func() {
		wait()
		if err := box.Remove(); err != nil {
			d.log.Warn("what a desktop leaves here", "box", box.ID, "err", err)
		}
	}()
}

// left is what an earlier daemon had for a run, if that still lives.
func (d *Set) left(id string) (last *holder.Box) {
	run, ok := strings.CutPrefix(id, "run:")
	if !ok {
		return nil
	}
	for _, b := range d.boxes() {
		switch {
		case b.Run != run:
		case !b.Alive() || last != nil && last.Made.After(b.Made):
			d.end(b)
		default:
			d.end(last)
			last = b
		}
	}
	return last
}

// Sweep ends what an earlier daemon had for runs that are not here any more. runs are those that are.
func (d *Set) Sweep(runs []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, b := range d.boxes() {
		if d.desks["run:"+b.Run] == nil && !slices.Contains(runs, b.Run) {
			d.end(b)
		}
	}
}

func (d *Set) boxes() []*holder.Box {
	all, err := holder.Boxes(d.cfg.Dir)
	if err != nil {
		d.log.Error("the desktops that are left here", "err", err)
	}
	return all
}

// Leave leaves a run's desktop to the next daemon, as it is.
func (d *Set) Leave(k *Desktop) {
	k.mu.Lock()
	c, _ := k.off()
	k.mu.Unlock()
	if c != nil {
		c.Leave()
	}
	d.forget(k)
}
