// Package keeper has an agent's program in a process of its own, so that no daemon that is updated, restarted or killed
// ends what the agent does. It carries out what the daemon orders, each order once, and writes down what happens, also
// while there is no daemon. It decides nothing: that is for the agent (worker/daemon/agents/agent).
package keeper

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/keeper/apart"
)

// look is how often a keeper looks at the processes its program has started, where nothing else says which they are.
const look = 200 * time.Millisecond

type keeper struct {
	dir  string
	get  func(harness string) (harness.Adapter, error)
	den  *apart.Den // nil when it is part of another process (tests)
	log  *slog.Logger
	recs *records
	shut chan struct{} // closed when it has to end
	// It ends when it has had no daemon and nothing to write down for so many seconds. Until the first daemon comes that
	// is less: nobody knows of it.
	unknown, alone int

	mark apart.Mark

	mu      sync.Mutex
	did     map[string]bool // orders, by id
	program *program        // the last one
	waits   map[string]*wait
	ear     *ear // the daemon that hears it
	closed  bool // it takes no more orders
	deaf    bool // nor daemons
}

// Keep is the life of a keeper whose box is dir. It returns when the box is shut, when ctx ends, or when nobody comes.
func Keep(ctx context.Context, dir string, get func(harness string) (harness.Adapter, error), log *slog.Logger) error {
	b, err := open(dir)
	if err != nil {
		return err
	}
	k := newKeeper(b, get, log)
	if k.den, err = apart.Here(b.ID); err != nil {
		return err
	}
	k.mark = k.den.Mark()
	return k.keep(ctx, b)
}

// Here is Make for a keeper that is a part of this process, for tests. It ends with ctx, and the channel is closed then.
func Here(ctx context.Context, root, owner, stay string, get func(harness string) (harness.Adapter, error), log *slog.Logger) (*Box, <-chan struct{}, error) {
	b, err := create(root, owner, stay)
	if err != nil {
		return nil, nil, err
	}
	var kept error
	ends := make(chan struct{})
	go func() {
		defer close(ends)
		kept = newKeeper(b, get, log).keep(ctx, b)
	}()
	for !b.answers() {
		select {
		case <-ends:
			return nil, nil, cmp.Or(kept, ErrGone)
		case <-time.After(time.Millisecond):
		}
	}
	return b, ends, nil
}

func newKeeper(b *Box, get func(harness string) (harness.Adapter, error), log *slog.Logger) *keeper {
	return &keeper{
		dir: b.dir, get: get, log: log, recs: newRecords(b.dir), shut: make(chan struct{}),
		unknown: 60, alone: 3600, did: map[string]bool{}, waits: map[string]*wait{},
	}
}

func (k *keeper) keep(ctx context.Context, b *Box) error {
	lock, err := b.lock()
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err := k.note(); err != nil {
		return err
	}
	l, err := listen(b.Socket)
	if err != nil {
		return err
	}
	go k.accept(l)
	k.live(ctx)
	_ = l.Close()
	k.finish()
	return nil
}

func listen(path string) (net.Listener, error) {
	l, err := net.Listen("unix", path)
	if err == nil {
		err = os.Chmod(path, 0o600)
	}
	return l, err
}

// live returns when the keeper has to end. One whose box was removed has nobody to work for: a daemon ended while it
// made the box, and the next one did not know what for.
func (k *keeper) live(ctx context.Context) {
	t := time.NewTicker(look)
	defer t.Stop()
	seen, quiet, limit := uint64(0), 0, k.unknown
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return
		case <-k.shut:
			return
		case <-t.C:
		}
		k.kin()
		if n%int(time.Second/look) != 0 {
			continue
		}
		k.recs.tick()
		last, _ := k.recs.last()
		k.mu.Lock()
		heard := k.ear != nil
		k.mu.Unlock()
		if heard {
			limit = k.alone
		}
		if quiet++; heard || last != seen {
			quiet, seen = 0, last
		}
		if _, err := os.Stat(filepath.Join(k.dir, boxFile)); quiet >= limit || errors.Is(err, fs.ErrNotExist) {
			k.log.Info("nobody comes", "removed", err != nil)
			return
		}
	}
}

// finish ends the program, and has all of it on the disk. Without a mark there is nothing left to end.
func (k *keeper) finish() {
	k.mu.Lock()
	k.closed = true
	p := k.program
	k.mu.Unlock()
	if p != nil {
		p.end()
		select {
		case <-p.over:
		case <-time.After(20 * time.Second):
			k.log.Error("the program does not end", "program", p.id)
		}
	}
	k.recs.close()
	k.mu.Lock()
	k.deaf = true
	if k.ear != nil {
		_ = k.ear.c.Close()
	}
	k.mu.Unlock()
	_ = os.Remove(filepath.Join(k.dir, markFile))
}

// kin writes down what a daemon needs to end what the program has started, when that is new.
func (k *keeper) kin() {
	k.mu.Lock()
	var group *apart.Group
	if k.program != nil {
		group = k.program.group
	}
	k.mu.Unlock()
	if group == nil || !group.Look() {
		return
	}
	k.mark.Kin = group.Kin()
	if err := k.note(); err != nil {
		k.log.Warn("write the mark", "err", err)
	}
}

func (k *keeper) note() error { return writeJSON(filepath.Join(k.dir, markFile), &k.mark) }

// take carries out an order, each id once. What is for a program that is not there any more is for nobody.
func (k *keeper) take(o *agent.Order, op *Opening) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.did[o.ID] || k.closed {
		return
	}
	k.did[o.ID] = true
	p := k.program
	here := p != nil && p.id == o.Program && !p.gone
	switch o.Do {
	case agent.Shut:
		k.closed = true
		close(k.shut)
	case agent.Start:
		if p != nil {
			p.end()
		}
		k.program = k.make(o)
		go k.program.run(o, op, p)
	case agent.Reply:
		if w := k.waits[o.Call]; w != nil {
			w.answer <- o.Answer
			k.over(o.Call)
		}
	case agent.Kill:
		if here {
			p.end()
		}
	case agent.Send, agent.Interrupt:
		if here {
			p.give(o)
		}
	}
}

// let is what the agent's connections give from now on.
func (k *keeper) let(g *doors.Given) error {
	k.mu.Lock()
	p := k.program
	var d *doors.Doors
	if p != nil {
		p.given, d = g, p.doors
	}
	k.mu.Unlock()
	if d == nil {
		return nil
	}
	return d.Let(*g)
}

// environ has this process, and so the programs that it starts, take over the daemon's environment.
func environ(env []string) {
	if env == nil {
		return
	}
	os.Clearenv()
	for _, kv := range env {
		if name, v, ok := strings.Cut(kv, "="); ok && name != "" {
			_ = os.Setenv(name, v)
		}
	}
}

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

var errOver = errors.New("the program is over")
