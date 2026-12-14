package media

import "time"

// askEvery is the most often the computer is asked for a keyframe, whatever its viewers do.
const askEvery = time.Second

// asks holds keyframe asks to one a second: a wish inside the second waits for the second's end, and a keyframe
// that comes on its own answers every wish before it.
type asks struct {
	last    time.Time
	pending bool
}

// want records a wish at now and says whether the ask goes out now.
func (a *asks) want(now time.Time) bool {
	if a.last.IsZero() || now.Sub(a.last) >= askEvery {
		a.last, a.pending = now, false
		return true
	}
	a.pending = true
	return false
}

// due is when a waiting wish may be asked, zero when none waits.
func (a *asks) due() time.Time {
	if !a.pending {
		return time.Time{}
	}
	return a.last.Add(askEvery)
}

// tick says whether the waiting wish goes out at now.
func (a *asks) tick(now time.Time) bool {
	if !a.pending || now.Sub(a.last) < askEvery {
		return false
	}
	a.last, a.pending = now, false
	return true
}

// keyframe answers every waiting wish.
func (a *asks) keyframe() { a.pending = false }
