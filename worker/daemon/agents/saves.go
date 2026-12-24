package agents

import (
	"context"
	"errors"
	"fmt"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/utils/again"
	"example.com/app/worker/daemon/workplace"
)

// folderTries is how long a folder that cannot be read is tried again: a file can change while it is.
const folderTries = 10

// try is one at saving the work folder after a line, while the stay lasts or once it is over.
type try struct {
	after uint64
	over  bool
}

// like says that it would come to nothing as well. The last try of a stay is worth it, unless that one was refused.
func (t try) like(vain try) bool { return t.after == vain.after && (vain.over || !t.over) }

// saves has the work folder kept at the project side as it is after what was done in it, once that knows that the turn is
// over. One that comes to nothing is tried again when more was done and when the stay is over. The project side hears of
// that only then, so whoever takes over has all of the work.
func (l *life) saves() error {
	s := l.core.State()
	now := try{s.Work(), s.Left != ""}
	if l.coordinates() {
		now.after = 0 // it works in no folder
	}
	if now != l.wanted {
		l.wanted, l.known = now, s.N
	}
	if l.saving || l.preparing != nil {
		return nil
	}
	has, err := l.disk.Stored()
	if err != nil {
		return err
	}
	saved, err := l.disk.Saved()
	if err != nil {
		return err
	}
	switch _, moved := l.ended(); {
	case moved || now.after <= saved || now.like(l.vain) || !l.ready && !now.over:
		if l.over != nil {
			l.post.finish(l.over)
			l.over = nil
		}
		return nil
	case l.known > has:
		return nil
	}
	l.saving = true
	l.tried.Store(now.after)
	// Nobody waits for it when another stay begins here: that has the folder.
	l.s.works.Go(func() {
		err := l.save(now.after)
		l.do(func() error {
			if l.saving = false; err == nil {
				return l.disk.SetSaved(now.after)
			}
			e, is := errors.AsType[*wire.Error](err)
			l.vain = try{now.after, now.over || is && !again.Away(e)}
			l.log.Warn("the work folder is not saved", "err", err)
			return nil
		})
	})
	return nil
}

func (l *life) save(after uint64) error {
	ctx, stop := context.WithTimeout(l.ctx, l.s.beats(patience))
	defer stop()
	// A stay can be over before that is ready, and have what the one before it did here.
	if err := l.folder(ctx); err != nil {
		return err
	}
	if err := l.lease(ctx); err != nil {
		return fmt.Errorf("nobody knows what must not be in it: %w", err)
	}
	var w *workplace.Saved
	err := l.s.pace().Insist(l.ctx, l.s.beats(folderTries), func() (err error) {
		if w, err = l.place.Save(after); err != nil {
			return wire.Errf("internal", "%v", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	defer w.Drop()
	return w.Send(l.ctx)
}

// push pushes its work as a branch, through doors of its own.
func (y *stay) push(ctx context.Context, b *pb.RunPushBranch) {
	if y.lease(y.ctx) != nil {
		return
	}
	d, err := doors.Open(ctx, y.place.Doors(y.id+".push"))
	if err == nil {
		defer d.Close()
		err = y.place.PushBranch(ctx, b, d, y.tried.Load())
	}
	if err != nil {
		y.log.Warn("push the work branch", "err", err)
	}
}
