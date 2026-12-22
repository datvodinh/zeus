// Package snapshots takes the pictures of this computer's own screen for the Machines page: one every 30 seconds
// while someone is using the screen, never while it is locked, and none from an idle computer. The pictures stay in
// memory; the daemon sends each and keeps nothing.
package snapshots

import "time"

// Rules say when a picture is taken.
type Rules struct {
	// Every is the least time between two pictures.
	Every time.Duration
	// ActiveWithin is how recently someone must have used the keyboard or pointer.
	ActiveWithin time.Duration
}

// Default is a picture every 30 seconds, for a screen used in the last 2 minutes: long enough to cover reading and
// thinking between keystrokes, short enough that a computer left alone stops being photographed within the
// time it takes to walk away.
var Default = Rules{Every: 30 * time.Second, ActiveWithin: 2 * time.Minute}

// Reading is what the computer says of its screen now.
type Reading struct {
	// SinceInput is the time since the last keyboard or pointer input.
	SinceInput time.Duration
	// Locked: the lock screen or a screen saver with a password is up.
	Locked bool
}

// Take says whether a picture is due: the last one is old enough, the screen is in use and it is not locked. A
// computer whose last input is in the future (a clock that moved) counts as idle, so a bad reading takes no picture.
func (r Rules) Take(sinceLast time.Duration, have bool, in Reading) bool {
	switch {
	case in.Locked:
		return false
	case in.SinceInput < 0 || in.SinceInput > r.ActiveWithin:
		return false
	case have && (sinceLast < r.Every):
		return false
	}
	return true
}
