package capture

import (
	"encoding/binary"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/media"
)

// TestRingNeverTrustsTheSegment pins the rule that the segment is written by another process: whatever bytes sit
// in a ring's index and slots, a drain never panics, never reads more than one lap, and never yields a payload
// larger than a slot holds.
func TestRingNeverTrustsTheSegment(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := newTestSegment()
		shape, base := videoRing, 0
		if rapid.Bool().Draw(t, "audio") {
			shape, base = audioRing, audioOff
		}
		r := s.ring(shape, base)
		for range rapid.IntRange(1, 20).Draw(t, "steps") {
			binary.LittleEndian.PutUint32(s.mem[base:], rapid.Uint32().Draw(t, "index"))
			slot := base + 8 + rapid.IntRange(0, ringSlots-1).Draw(t, "slot")*shape.slot
			binary.LittleEndian.PutUint32(s.mem[slot:], rapid.Uint32().Draw(t, "size"))
			n := r.Drain(func(f media.Frame) {
				if len(f.Payload) > shape.slot-4-frameHead {
					t.Fatalf("payload of %d bytes from a %d-byte slot", len(f.Payload), shape.slot)
				}
			})
			if n >= ringSlots {
				t.Fatalf("drained %d frames in one pass", n)
			}
		}
	})
}
