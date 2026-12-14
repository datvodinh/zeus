package remote

import (
	"sync"

	"example.com/app/shared/media"
)

// videoQueue holds frames between the helper and a link slower than the video. When it is full it drops what it
// holds and asks for a keyframe, and drops every frame until one comes: a frame whose references were dropped is
// noise to the viewer, and a backlog is delay. Sound has no such order and is never queued behind video.
type videoQueue struct {
	mu      sync.Mutex
	frames  []media.Frame
	size    int
	waiting bool
	ask     func()
	ready   chan struct{}
}

func newVideoQueue(size int, ask func()) *videoQueue {
	return &videoQueue{size: size, ask: ask, ready: make(chan struct{}, 1)}
}

func (q *videoQueue) push(f media.Frame) {
	q.mu.Lock()
	ask := false
	switch {
	case q.waiting && !f.Keyframe():
	case len(q.frames) >= q.size && !f.Keyframe():
		q.frames, q.waiting, ask = q.frames[:0], true, true
	default:
		if len(q.frames) >= q.size {
			q.frames = q.frames[:0]
		}
		q.frames = append(q.frames, f)
		q.waiting = false
	}
	q.mu.Unlock()
	if ask {
		q.ask()
	}
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *videoQueue) take() (media.Frame, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.frames) == 0 {
		return media.Frame{}, false
	}
	f := q.frames[0]
	q.frames = q.frames[1:]
	return f, true
}

func (q *videoQueue) len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.frames)
}
