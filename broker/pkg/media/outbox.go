package media

import (
	"sync"

	"example.com/app/shared/media"
)

const (
	// movesBehind is how far behind the link may fall before a pointer move is dropped: by then it is late.
	movesBehind = 64
	// keysBehind is how far it may fall before the link is given up, since a key is never dropped.
	keysBehind = 4096
)

// outbox queues the records for a computer's control stream in order. A move right after a move replaces it and a
// move is dropped once the link is behind, so the pointer never lags; a key, a button or an ask is never dropped.
type outbox struct {
	mu     sync.Mutex
	items  []media.Record
	ready  chan struct{}
	closed bool
}

func newOutbox() *outbox { return &outbox{ready: make(chan struct{}, 1)} }

func isMove(r media.Record) bool { return r.Kind == media.KindInput && r.Input.Op == media.InputMove }

// put queues r and says whether the link can still keep up: false means a key would be lost, so give up the link.
func (o *outbox) put(r media.Record) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return true
	}
	n := len(o.items)
	switch {
	case isMove(r) && n > 0 && isMove(o.items[n-1]):
		o.items[n-1] = r
	case isMove(r) && n >= movesBehind:
		return true
	case n >= keysBehind:
		return false
	default:
		o.items = append(o.items, r)
	}
	select {
	case o.ready <- struct{}{}:
	default:
	}
	return true
}

// take returns everything queued, in order.
func (o *outbox) take() []media.Record {
	o.mu.Lock()
	defer o.mu.Unlock()
	items := o.items
	o.items = nil
	return items
}

func (o *outbox) close() {
	o.mu.Lock()
	o.closed, o.items = true, nil
	o.mu.Unlock()
}
