package keeper

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/keeper/apart"
)

// Box is where a keeper lives: its records are there too.
type Box struct {
	apart.Box
	// Agent and Stay say whose it is.
	Agent string `json:"agent"`
	Stay  string `json:"stay"`
}

// ErrGone: the keeper is over. What it wrote down is still there.
var ErrGone = errors.New("the keeper is gone")

// Make starts a keeper apart from this daemon, with a box of its own under root. argv is its command up to the folder.
func Make(ctx context.Context, root, owner, stay string, argv ...string) (*Box, error) {
	b, err := create(root, owner, stay)
	if err != nil {
		return nil, err
	}
	if err := b.Start(ctx, argv); err != nil {
		return nil, fmt.Errorf("start a keeper: %w", err)
	}
	return b, nil
}

func create(root, owner, stay string) (b *Box, err error) {
	b = &Box{Agent: owner, Stay: stay}
	if b.Box, err = apart.NewBox(root); err != nil {
		return nil, err
	}
	err = b.Save(b)
	return b, err
}

// Boxes are all that are under root, also those whose keeper is gone.
func Boxes(root string) (all []*Box, err error) {
	dirs, err := apart.Folders(root)
	for _, dir := range dirs {
		b := &Box{}
		_ = b.Load(dir, b) // a daemon that ended while it made one left nothing to read
		all = append(all, b)
	}
	return all, err
}

// Rest hears the records after one from the box of a keeper that is gone, up to the last that is whole.
func (b *Box) Rest(after uint64, hear func(*agent.Record) error) error {
	r := &reader{dir: b.Dir(), n: after}
	defer r.close()
	for {
		line, err := r.next()
		if line == nil || err != nil {
			if err != nil && !errors.Is(err, ErrGap) {
				// A power cut leaves anything in the last lines.
				err = nil
			}
			return err
		}
		rec, err := decode(line)
		if err != nil {
			return nil // as above
		}
		if err := hear(rec); err != nil {
			return err
		}
	}
}

// End ends the keeper, which ends its program first and writes that down.
func (b *Box) End() {
	b.Box.End(&told{Order: &agent.Order{ID: "end:" + b.ID, Do: agent.Shut}}, 8*time.Second)()
}
