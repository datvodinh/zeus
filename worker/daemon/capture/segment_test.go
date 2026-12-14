package capture

import (
	"bytes"
	"encoding/binary"
	"testing"

	"example.com/app/shared/media"
)

func newTestSegment() *Segment { return NewSegment(make([]byte, SegmentSize)) }

// produce writes a packet into a ring's next slot and advances its index, as the fork does.
func produce(s *Segment, r ringShape, base int, packet []byte) {
	idx := int(binary.LittleEndian.Uint32(s.mem[base:]))
	slot := base + 8 + idx*r.slot
	binary.LittleEndian.PutUint32(s.mem[slot:], uint32(len(packet)))
	copy(s.mem[slot+4:], packet)
	binary.LittleEndian.PutUint32(s.mem[base:], uint32((idx+1)%ringSlots))
}

func packet(index uint64, flags byte, payload string) []byte {
	b := binary.LittleEndian.AppendUint64(nil, index)
	b = binary.LittleEndian.AppendUint64(b, 1500)
	return append(append(b, flags), payload...)
}

func TestStampWritesTheLayoutAndCodec(t *testing.T) {
	t.Parallel()
	s := newTestSegment()
	s.Stamp(CodecHEVC)
	le := binary.LittleEndian
	if le.Uint32(s.mem[stampOff:]) != layoutMagic || le.Uint32(s.mem[stampOff+4:]) != layoutVersion ||
		le.Uint32(s.mem[stampOff+8:]) != SegmentSize {
		t.Fatal("layout stamp not written")
	}
	if le.Uint32(s.mem[metaOff+4:]) != uint32(CodecHEVC) {
		t.Fatal("codec not written to display 0")
	}
}

func TestVideoRingStartsAtTheProducerAndReadsInOrder(t *testing.T) {
	t.Parallel()
	s := newTestSegment()
	produce(s, videoRing, 0, packet(1, 0, "old"))
	r := s.Video(0)
	produce(s, videoRing, 0, packet(2, media.FlagKeyframe, "idr"))
	produce(s, videoRing, 0, packet(3, 0, "p"))
	var got []media.Frame
	n := r.Drain(func(f media.Frame) { got = append(got, f) })
	if n != 2 || len(got) != 2 || got[0].Index != 2 || !got[0].Keyframe() || string(got[1].Payload) != "p" {
		t.Fatalf("drained %d: %+v", n, got)
	}
	if r.Drain(func(media.Frame) { t.Fatal("nothing new was written") }) != 0 {
		t.Fatal("a second drain read again")
	}
}

func TestAudioRingReadsOpusPackets(t *testing.T) {
	t.Parallel()
	s := newTestSegment()
	r := s.Audio()
	produce(s, audioRing, audioOff, packet(1, 0, "opus"))
	var got []media.Frame
	r.Drain(func(f media.Frame) { got = append(got, f) })
	if len(got) != 1 || string(got[0].Payload) != "opus" || got[0].Duration != 1500 {
		t.Fatalf("got %+v", got)
	}
}

func TestBadSlotsAreSkipped(t *testing.T) {
	t.Parallel()
	s := newTestSegment()
	r := s.Video(0)
	produce(s, videoRing, 0, []byte("short"))
	produce(s, videoRing, 0, packet(5, 0, "ok"))
	binary.LittleEndian.PutUint32(s.mem[8+2*videoRing.slot:], 0xffffffff)
	binary.LittleEndian.PutUint32(s.mem[0:], 3)
	var got []uint64
	r.Drain(func(f media.Frame) { got = append(got, f.Index) })
	if len(got) != 1 || got[0] != 5 {
		t.Fatalf("got %v, want only frame 5", got)
	}
}

func TestControlGoesToTheOutgoingRing(t *testing.T) {
	t.Parallel()
	s := newTestSegment()
	w := s.Control(0)
	w.Send(media.Control{Op: media.OpKeyframe})
	w.Send(media.Control{Op: media.OpBitrateKbps, Value: 8000})
	le := binary.LittleEndian
	if le.Uint32(s.mem[4:]) != 2 {
		t.Fatalf("outindex %d, want 2", le.Uint32(s.mem[4:]))
	}
	first := s.mem[outgoingOff:]
	if le.Uint32(first) != 2 || !bytes.Equal(first[4:6], []byte{opIdr, 0}) {
		t.Fatalf("keyframe ask: % x", first[:6])
	}
	second := s.mem[outgoingOff+dataSlot:]
	want := append([]byte{opBitrateKbps}, le.AppendUint32(nil, 8000)...)
	if le.Uint32(second) != 5 || !bytes.Equal(second[4:9], want) {
		t.Fatalf("bitrate: % x", second[:9])
	}
}

func TestBitrateIsClampedToWhatTheForkTakes(t *testing.T) {
	t.Parallel()
	s := newTestSegment()
	w := s.Control(0)
	w.Send(media.Control{Op: media.OpBitrateKbps, Value: 10})
	w.Send(media.Control{Op: media.OpBitrateKbps, Value: 5_000_000})
	le := binary.LittleEndian
	if v := le.Uint32(s.mem[outgoingOff+5:]); v != minKbps {
		t.Fatalf("low bitrate %d, want %d", v, minKbps)
	}
	if v := le.Uint32(s.mem[outgoingOff+dataSlot+5:]); v != maxKbps {
		t.Fatalf("high bitrate %d, want %d", v, maxKbps)
	}
}
