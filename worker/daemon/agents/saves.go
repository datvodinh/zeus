package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/utils/again"
	"example.com/app/worker/daemon/workplace"
)

const (
	// folderTries is how long a folder that cannot be read is tried again: a file can change while it is.
	folderTries = 10
	// perByte is how long the next save in the middle of a turn waits for each byte of the last one. That is 100 MB an
	// hour: they take the computer's line, and room in its checkout.
	perByte = 36 * time.Microsecond
)

// try is one at saving the work folder after a line: in the middle of a turn, at its end, or once the stay is over.
type try struct {
	after  uint64
	midway bool
	over   bool
}

// like says that it would come to nothing as well. The last try of a stay is worth it, unless that one was refused.
func (t try) like(vain try) bool { return t.after == vain.after && (vain.over || !t.over) }

// midway is when the folder was saved last in the middle of a turn, or when the life began, and how long the next one waits
// if that is longer than usual.
type midway struct {
	last  time.Time
	pause time.Duration
}

// saves has the work folder kept at the project side as it is after what was done in it, once that knows that the turn is
// over. One that comes to nothing is tried again when more was done and when the stay is over. The project side hears of
// that only then, so whoever takes over has all of the work.
func (l *life) saves() error {
	s := l.core.State()
	now := try{after: s.Work(), over: s.Left != ""}
	if l.coordinates() {
		now.after = 0 // it works in no folder
	}
	if now != l.wanted {
		l.wanted, l.known = now, s.N
	}
	if !s.InTurn || now.over {
		l.breakOff()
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
		if now = (try{after: min(s.Did.N, has), midway: true}); !l.due(now.after) {
			return nil
		}
	case l.known > has:
		return nil
	}
	l.send(now)
	return nil
}

// due says that the folder is to be saved after a line in the middle of a turn: that took so long since the last time, and
// waits for nobody. A computer that does not come back takes little with it then. The save at the end of the turn comes
// all the same. A script begins again from its beginning, so it has none.
func (l *life) due(after uint64) bool {
	s := l.core.State()
	if l.mid.last.IsZero() {
		l.mid.last = time.Now()
	}
	works := s.Did.On == s.Computer && after > s.Ended.N && len(l.asks) == 0
	return works && l.ready && !l.coordinates() && l.a.Run.Harness != "script" &&
		time.Since(l.mid.last) >= max(l.mid.pause, time.Duration(l.s.cfg.Limits.Save)*time.Millisecond)
}

// send saves the folder beside all else.
func (l *life) send(now try) {
	ctx, stop := context.WithCancel(l.ctx)
	l.saving, l.fell = true, false
	l.tried.Store(now.after)
	if now.midway {
		l.breakOff = stop
	}
	// Nobody waits for it when another stay begins here: that has the folder.
	l.s.works.Go(func() {
		defer stop()
		sent, err := l.save(ctx, now)
		l.do(func() error {
			l.saving = false
			e, is := errors.AsType[*wire.Error](err)
			refused := is && !again.Away(e)
			switch {
			case now.midway:
				if l.mid = (midway{time.Now(), time.Duration(sent) * perByte}); refused {
					l.mid.pause = 24 * time.Hour // it is too big, and will hardly be smaller soon
				}
			case err == nil && l.fell: // it goes again
			case err == nil:
				return l.disk.SetSaved(now.after)
			default:
				l.vain = try{after: now.after, over: now.over || refused}
			}
			if err != nil {
				l.log.Warn("the work folder is not saved", "midway", now.midway, "err", err)
			}
			return nil
		})
	})
}

// save does it. sent is how many bytes went up.
func (l *life) save(ctx context.Context, now try) (sent int64, err error) {
	until, stop := context.WithTimeout(ctx, l.s.beats(patience))
	defer stop()
	// A stay can be over before that is ready, and have what the one before it did here.
	if err := l.folder(until); err != nil {
		return 0, err
	}
	if err := l.lease(until); err != nil {
		return 0, fmt.Errorf("nobody knows what must not be in it: %w", err)
	}
	var w *workplace.Saved
	err = l.s.pace().Insist(ctx, l.s.beats(folderTries), func() (err error) {
		if w, err = l.place.Save(now.after, now.midway); err != nil {
			return wire.Errf("internal", "%v", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	defer w.Drop()
	return w.Send(ctx)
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
