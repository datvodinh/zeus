package journals

import "sync"

// lostAfter is how many heartbeats in a row must leave out what their computer was given before that counts as lost. One
// is not enough: a heartbeat written just before the computer got it is answered after it.
const lostAfter = 2

// Unheard counts the heartbeats in a row that leave something out, by its id.
type Unheard struct {
	mu sync.Mutex
	n  map[string]int
}

// Lost counts one heartbeat and says whether what has the id is lost by now. One that names it starts the count again.
func (u *Unheard) Lost(id string, out bool) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if out && u.n[id]+1 < lostAfter {
		if u.n == nil {
			u.n = map[string]int{}
		}
		u.n[id]++
		return false
	}
	delete(u.n, id)
	return out
}
