// Package capture is the remote desktop's helper: it creates the shared segment the Sunshine fork writes into, starts
// and supervises the fork, and turns its rings into shared/media records. Written from the fork's documented segment
// contract; no fork source is copied here. It imports nothing of the daemon.
package capture

import (
	"encoding/binary"
	"sync/atomic"
	"unsafe"

	"example.com/app/shared/media"
)

// Codec is what the fork encodes display 0 as; it reads it once at start.
type Codec int32

const (
	CodecH264 Codec = 0
	CodecHEVC Codec = 1
)

// The segment layout: three display rings, an audio ring and a stamp, every field a 4-byte little-endian int.
const (
	SegmentSize   = 126034392
	ringSlots     = 8
	mediaSlot     = 4 + 5<<20
	dataSlot      = 4 + 5<<10
	displaySize   = 41984128
	outgoingOff   = 8 + ringSlots*mediaSlot
	metaOff       = outgoingOff + ringSlots*dataSlot
	audioOff      = 3 * displaySize
	stampOff      = audioOff + 8 + 2*ringSlots*dataSlot + 4
	layoutMagic   = 0x544D5348
	layoutVersion = 1
	frameHead     = 17
	opIdr         = 3
	opBitrateKbps = 12
	minKbps       = 500
	maxKbps       = 1_000_000
)

type ringShape struct{ slot int }

var (
	videoRing = ringShape{slot: mediaSlot}
	audioRing = ringShape{slot: dataSlot}
)

// Segment is a mapped segment; the fork writes the incoming sides and reads the outgoing ones.
type Segment struct{ mem []byte }

// NewSegment wraps mem, which must be SegmentSize bytes.
func NewSegment(mem []byte) *Segment {
	if len(mem) < SegmentSize {
		panic("capture: segment too small")
	}
	return &Segment{mem: mem}
}

// Stamp writes the layout the fork checks before it streams, and the codec of display 0.
func (s *Segment) Stamp(c Codec) {
	le := binary.LittleEndian
	le.PutUint32(s.mem[stampOff:], layoutMagic)
	le.PutUint32(s.mem[stampOff+4:], layoutVersion)
	le.PutUint32(s.mem[stampOff+8:], SegmentSize)
	le.PutUint32(s.mem[metaOff+4:], uint32(c))
}

// index is a ring index in the segment, for atomic loads and stores; every offset passed is 4-byte aligned.
func (s *Segment) index(off int) *uint32 {
	return (*uint32)(unsafe.Pointer(&s.mem[off])) //nolint:gosec // G103: an aligned int32 in the mapped segment
}

// Ring reads one incoming side. Its cursor is private and starts at the producer's index, so a packet written
// before the reader opened is skipped.
type Ring struct {
	s     *Segment
	shape ringShape
	base  int
	cur   uint32
}

// Video is display i's frame ring.
func (s *Segment) Video(i int) *Ring { return s.ring(videoRing, i*displaySize) }

// Audio is the Opus ring.
func (s *Segment) Audio() *Ring { return s.ring(audioRing, audioOff) }

func (s *Segment) ring(shape ringShape, base int) *Ring {
	r := &Ring{s: s, shape: shape, base: base}
	r.cur = atomic.LoadUint32(s.index(base)) % ringSlots
	return r
}

// Drain hands every packet written since the last drain to f and returns how many. The fork never waits for the
// reader, so a reader more than a lap behind loses packets; the frame index shows the gap. Payloads are copies.
func (r *Ring) Drain(f func(media.Frame)) int {
	p := atomic.LoadUint32(r.s.index(r.base))
	if p >= ringSlots {
		return 0
	}
	n := 0
	for ; r.cur != p; r.cur = (r.cur + 1) % ringSlots {
		slot := r.base + 8 + int(r.cur)*r.shape.slot
		size := int(binary.LittleEndian.Uint32(r.s.mem[slot:]))
		if size < frameHead || size > r.shape.slot-4 {
			continue
		}
		b := r.s.mem[slot+4 : slot+4+size]
		f(media.Frame{
			Index:    binary.LittleEndian.Uint64(b),
			Duration: binary.LittleEndian.Uint64(b[8:]),
			Flags:    b[16],
			Payload:  append([]byte(nil), b[frameHead:]...),
		})
		n++
	}
	return n
}

// ControlRing writes display i's outgoing side; only one goroutine may send.
type ControlRing struct {
	s    *Segment
	base int
}

// Control is display i's control side.
func (s *Segment) Control(i int) *ControlRing { return &ControlRing{s: s, base: i * displaySize} }

// Send writes c in the fork's own opcodes, then publishes the index. The caller rings the control wake.
func (w *ControlRing) Send(c media.Control) {
	var msg []byte
	switch c.Op {
	case media.OpKeyframe:
		msg = []byte{opIdr, 0}
	case media.OpBitrateKbps:
		msg = binary.LittleEndian.AppendUint32([]byte{opBitrateKbps}, min(max(c.Value, minKbps), maxKbps))
	default:
		return
	}
	idx := atomic.LoadUint32(w.s.index(w.base+4)) % ringSlots
	slot := w.base + outgoingOff + int(idx)*dataSlot
	copy(w.s.mem[slot+4:], msg)
	binary.LittleEndian.PutUint32(w.s.mem[slot:], uint32(len(msg)))
	atomic.StoreUint32(w.s.index(w.base+4), (idx+1)%ringSlots)
}

// Reset zeroes every ring index and stamps the segment again, before each start of the fork, so a new fork and new
// readers agree on where every ring begins.
func (s *Segment) Reset(c Codec) {
	for i := range 3 {
		atomic.StoreUint32(s.index(i*displaySize), 0)
		atomic.StoreUint32(s.index(i*displaySize+4), 0)
	}
	atomic.StoreUint32(s.index(audioOff), 0)
	atomic.StoreUint32(s.index(audioOff+4), 0)
	s.Stamp(c)
}
