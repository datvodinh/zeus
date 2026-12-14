package remote

import (
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/media"
)

// TestQueueNeverSendsAFrameWithoutItsKeyframe pins the video queue's rule: whatever the helper writes and however
// slowly the link takes it, frames leave in order, the queue never holds more than its size, and after any frame
// is dropped nothing leaves until a keyframe, and the queue asks for one each time it starts waiting.
func TestQueueNeverSendsAFrameWithoutItsKeyframe(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		size := rapid.IntRange(1, 8).Draw(t, "size")
		asks := 0
		q := newVideoQueue(size, func() { asks++ })
		var index uint64
		var sent []media.Frame
		dropped := false
		for range rapid.IntRange(0, 200).Draw(t, "steps") {
			if rapid.Bool().Draw(t, "push") {
				index++
				f := media.Frame{Index: index}
				if rapid.IntRange(0, 9).Draw(t, "key") == 0 {
					f.Flags = media.FlagKeyframe
				}
				before, was := asks, q.waiting
				q.push(f)
				if !was && q.waiting && asks != before+1 {
					t.Fatalf("frame %d started the wait for a keyframe without asking for one", index)
				}
			} else if f, ok := q.take(); ok {
				sent = append(sent, f)
			}
			if q.len() > size {
				t.Fatalf("the queue holds %d of %d", q.len(), size)
			}
		}
		for f, ok := q.take(); ok; f, ok = q.take() {
			sent = append(sent, f)
		}
		var last uint64
		for _, f := range sent {
			if f.Index <= last {
				t.Fatalf("frame %d after %d", f.Index, last)
			}
			if f.Index != last+1 {
				dropped = true
			}
			if dropped && !f.Keyframe() {
				t.Fatalf("frame %d left after a drop and before a keyframe", f.Index)
			}
			if f.Keyframe() {
				dropped = false
			}
			last = f.Index
		}
	})
}
