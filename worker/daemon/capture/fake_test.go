//go:build darwin || windows

package capture

import (
	"encoding/binary"
	"strconv"
	"sync/atomic"
	"time"
)

const (
	fakeEnv    = "CAPTURE_FAKE_SUNSHINE"
	fakeFrames = 20
	fakeExit   = 7
)

// fakeSunshine plays the fork: it checks the stamp, writes frames and Opus packets, answers a keyframe ask with a
// keyframe, then exits so the helper starts it again.
func fakeSunshine(args []string) int {
	flags := map[string]string{}
	for i := 0; i+1 < len(args); i += 2 {
		flags[args[i]] = args[i+1]
	}
	mem, wake, err := openFake(flags["--shm-handle"], flags["--output-wake"])
	if err != nil {
		return 3
	}
	s := NewSegment(mem)
	le := binary.LittleEndian
	if le.Uint32(mem[stampOff:]) != layoutMagic || le.Uint32(mem[stampOff+8:]) != SegmentSize {
		return 2
	}
	codec := strconv.Itoa(int(le.Uint32(mem[metaOff+4:])))
	var ctlCur uint32
	asked := func() bool {
		p := atomic.LoadUint32(s.index(4))
		found := false
		for ; ctlCur != p; ctlCur = (ctlCur + 1) % ringSlots {
			if mem[outgoingOff+int(ctlCur)*dataSlot+4] == opIdr {
				found = true
			}
		}
		return found
	}
	for i := uint64(1); i <= fakeFrames; i++ {
		flags := byte(0)
		payload := "codec " + codec
		if i == 1 || asked() {
			flags, payload = 1, "idr"
		}
		fakeWrite(s, 0, mediaSlot, i, flags, payload)
		fakeWrite(s, audioOff, dataSlot, i, 0, "opus")
		wake()
		time.Sleep(15 * time.Millisecond)
	}
	return fakeExit
}

func fakeWrite(s *Segment, base, slotSize int, index uint64, flags byte, payload string) {
	le := binary.LittleEndian
	idx := atomic.LoadUint32(s.index(base)) % ringSlots
	slot := base + 8 + int(idx)*slotSize
	b := le.AppendUint64(nil, index)
	b = le.AppendUint64(b, 1500)
	b = append(append(b, flags), payload...)
	le.PutUint32(s.mem[slot:], uint32(len(b)))
	copy(s.mem[slot+4:], b)
	atomic.StoreUint32(s.index(base), (idx+1)%ringSlots)
}
