package media

import (
	"encoding/binary"
	"fmt"
)

// KindStill is a JPEG of the whole display, taken every 30 seconds while the remote desktop is on, watched or not.
const KindStill Kind = 5

// Still is one still and its size in pixels.
type Still struct {
	Width, Height uint32
	JPEG          []byte
}

func appendStill(b []byte, s Still) ([]byte, error) {
	if s.Width == 0 || s.Height == 0 || len(s.JPEG) == 0 || len(s.JPEG) > MaxPayload {
		return nil, fmt.Errorf("media: still %dx%d of %d bytes", s.Width, s.Height, len(s.JPEG))
	}
	b = binary.LittleEndian.AppendUint32(b, s.Width)
	b = binary.LittleEndian.AppendUint32(b, s.Height)
	return append(b, s.JPEG...), nil
}

func parseStill(b []byte) (Still, error) {
	if len(b) < 9 {
		return Still{}, fmt.Errorf("%w: still of %d bytes", ErrFormat, len(b))
	}
	s := Still{Width: binary.LittleEndian.Uint32(b), Height: binary.LittleEndian.Uint32(b[4:]), JPEG: b[8:]}
	if s.Width == 0 || s.Height == 0 {
		return Still{}, fmt.Errorf("%w: still %dx%d", ErrFormat, s.Width, s.Height)
	}
	return s, nil
}
