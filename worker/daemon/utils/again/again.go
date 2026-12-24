// Package again does something again that came to nothing because the project side was away, or could not do it then.
package again

import (
	"context"
	"errors"
	"slices"
	"time"

	"example.com/app/shared/common/wire"
)

// Beat is what a Pace counts its pauses in, outside of tests.
const Beat = time.Second / 2

// Pace is how fast something is tried again: the first time after half of it.
type Pace time.Duration

// Insist does it for as long as the project side is away. One that is there and cannot do it has so long, unless that
// is 0. Any other error is an answer.
func (p Pace) Insist(ctx context.Context, most time.Duration, do func() error) error {
	var since time.Time
	for pause := time.Duration(0); ; {
		err := do()
		switch {
		case err == nil || !Away(err):
			return err
		case Absent(err):
			since = time.Time{}
		case since.IsZero():
			since = time.Now()
		case most > 0 && time.Since(since) > most:
			return err
		}
		pause = p.Later(pause, err)
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Later is how long to wait before the next try, after a pause. A project side that is away is asked more often than one
// that cannot do it: once it is back, people look at what comes.
func (p Pace) Later(pause time.Duration, err error) time.Duration {
	most := 30 * time.Second
	if Absent(err) {
		most = 10 * time.Duration(p)
	}
	return min(2*pause+time.Duration(p)/2, most)
}

// Away says that the project side was not reached, or could not do it right then.
func Away(err error) bool {
	e, is := errors.AsType[*wire.Error](err)
	return is && (e.Code == "unavailable" || e.Code == "internal")
}

// Absent says that it was not reached. Until it is, nobody sees its threads, and nobody could be told why one fails.
func Absent(err error) bool {
	e, is := errors.AsType[*wire.Error](err)
	return is && e.Code == "unavailable" && slices.Contains([]string{"away", "timeout", "moving"}, e.Reason)
}
