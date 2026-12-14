// Package media is the record the remote desktop's media travels in between the helper, the daemon and the media
// process: a 4-byte length, a kind, then a frame (the Sunshine fork's 17-byte header and its payload), a control, or
// a person's input.
package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Kind says what a record holds.
type Kind byte

const (
	KindVideo   Kind = 1
	KindAudio   Kind = 2
	KindControl Kind = 3
)

// Op is what a control record asks of the encoder.
type Op byte

const (
	OpKeyframe    Op = 1
	OpBitrateKbps Op = 2
	// OpVideoStart and OpVideoStop start and stop the video; stills go on while the remote desktop is on.
	OpVideoStart Op = 3
	OpVideoStop  Op = 4
)

const (
	// FlagKeyframe is bit 0 of a frame's flags, as the fork writes it.
	FlagKeyframe byte = 1
	// MaxPayload is the fork's slot (5 MiB) less the frame header: nothing larger can come out of a ring.
	MaxPayload = 5<<20 - frameHead
	frameHead  = 17
	controlLen = 5
	maxBody    = 1 + frameHead + MaxPayload
	stillHead  = 8
)

// ErrFormat is a record no writer of this package makes.
var ErrFormat = errors.New("media: malformed record")

// Frame is one encoded video frame or audio packet: Duration is in 90 kHz ticks.
type Frame struct {
	Index    uint64
	Duration uint64
	Flags    byte
	Payload  []byte
}

// Keyframe says whether the frame starts a picture on its own.
func (f Frame) Keyframe() bool { return f.Flags&FlagKeyframe != 0 }

// Control asks the encoder for a keyframe, or a bitrate in Value.
type Control struct {
	Op    Op
	Value uint32
}

// Record is one record of either shape; Kind says which field holds it.
type Record struct {
	Kind    Kind
	Frame   Frame
	Control Control
	Input   Input
	Still   Still
}

// Equal compares two records by what is on the wire.
func Equal(a, b Record) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case KindControl:
		return a.Control == b.Control
	case KindInput:
		return a.Input == b.Input
	case KindStill:
		return a.Still.Width == b.Still.Width && a.Still.Height == b.Still.Height && bytes.Equal(a.Still.JPEG, b.Still.JPEG)
	case KindVideo, KindAudio:
		fa, fb := a.Frame, b.Frame
		return fa.Index == fb.Index && fa.Duration == fb.Duration && fa.Flags == fb.Flags &&
			bytes.Equal(fa.Payload, fb.Payload)
	}
	return false
}

// Write writes one record in a single call, so records from one writer never interleave on w.
func Write(w io.Writer, r Record) error {
	var b []byte
	switch r.Kind {
	case KindVideo, KindAudio:
		if len(r.Frame.Payload) > MaxPayload {
			return fmt.Errorf("media: payload of %d bytes is over %d", len(r.Frame.Payload), MaxPayload)
		}
		b = make([]byte, 4, 4+1+frameHead+len(r.Frame.Payload))
		b = append(b, byte(r.Kind))
		b = binary.LittleEndian.AppendUint64(b, r.Frame.Index)
		b = binary.LittleEndian.AppendUint64(b, r.Frame.Duration)
		b = append(append(b, r.Frame.Flags), r.Frame.Payload...)
	case KindControl:
		b = append(make([]byte, 4, 4+1+controlLen), byte(KindControl), byte(r.Control.Op))
		b = binary.LittleEndian.AppendUint32(b, r.Control.Value)
	case KindStill:
		var err error
		if b, err = appendStill(append(make([]byte, 4, 4+1+stillHead+len(r.Still.JPEG)), byte(KindStill)), r.Still); err != nil {
			return err
		}
	case KindInput:
		var err error
		if b, err = appendInput(append(make([]byte, 4, 4+1+8), byte(KindInput)), r.Input); err != nil {
			return err
		}
	default:
		return fmt.Errorf("media: no record of kind %d", r.Kind)
	}
	binary.BigEndian.PutUint32(b, uint32(len(b)-4))
	_, err := w.Write(b)
	return err
}

// Reader reads records off a stream. A frame's Payload is valid until the next call to Next.
type Reader struct {
	r   io.Reader
	buf []byte
}

// NewReader reads records from r.
func NewReader(r io.Reader) *Reader { return &Reader{r: r} }

// Next returns the next record: io.EOF at a record's end, io.ErrUnexpectedEOF inside one, ErrFormat for a record
// this package never writes.
func (rd *Reader) Next() (Record, error) {
	var head [4]byte
	if _, err := io.ReadFull(rd.r, head[:]); err != nil {
		return Record{}, err
	}
	n := binary.BigEndian.Uint32(head[:])
	if n == 0 || n > maxBody {
		return Record{}, fmt.Errorf("%w: length %d", ErrFormat, n)
	}
	if cap(rd.buf) < int(n) {
		rd.buf = make([]byte, n)
	}
	b := rd.buf[:n]
	if _, err := io.ReadFull(rd.r, b); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return Record{}, err
	}
	return parse(b)
}

func parse(b []byte) (Record, error) {
	switch k := Kind(b[0]); k {
	case KindVideo, KindAudio:
		if len(b) < 1+frameHead {
			return Record{}, fmt.Errorf("%w: frame of %d bytes", ErrFormat, len(b))
		}
		return Record{Kind: k, Frame: Frame{
			Index:    binary.LittleEndian.Uint64(b[1:]),
			Duration: binary.LittleEndian.Uint64(b[9:]),
			Flags:    b[17],
			Payload:  b[1+frameHead:],
		}}, nil
	case KindControl:
		if len(b) != 1+controlLen {
			return Record{}, fmt.Errorf("%w: control of %d bytes", ErrFormat, len(b))
		}
		c := Control{Op: Op(b[1]), Value: binary.LittleEndian.Uint32(b[2:])}
		if c.Op < OpKeyframe || c.Op > OpVideoStop {
			return Record{}, fmt.Errorf("%w: control op %d", ErrFormat, c.Op)
		}
		return Record{Kind: KindControl, Control: c}, nil
	case KindStill:
		st, err := parseStill(b[1:])
		return Record{Kind: KindStill, Still: st}, err
	case KindInput:
		in, err := parseInput(b[1:])
		return Record{Kind: KindInput, Input: in}, err
	default:
		return Record{}, fmt.Errorf("%w: kind %d", ErrFormat, k)
	}
}
