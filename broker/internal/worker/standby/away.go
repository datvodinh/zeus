package standby

import "time"

// settle is how long after a broker starts no project of a computer last heard before the start is taken over: the
// computers that were only waiting for the broker reconnect in it.
const settle = time.Minute

// settling says whether a computer last heard at seen may still be one waiting to reconnect to a broker that started
// at started.
func settling(seen, started, now time.Time) bool {
	return seen.Before(started) && now.Sub(started) < settle
}

// awayFor is how long a computer last heard at seen has been away at now, counting only the time a broker ran: a
// broker that was down knew nothing, and its computers may have been waiting for it. This broker started at
// started; the one before last ticked at before (zero when none did). A computer never heard counts from the start.
func awayFor(seen, before, started, now time.Time) time.Duration {
	if !seen.IsZero() && !seen.Before(started) {
		return max(0, now.Sub(seen))
	}
	var earlier time.Duration
	if !seen.IsZero() && before.After(seen) {
		earlier = before.Sub(seen)
	}
	return earlier + max(0, now.Sub(started))
}
