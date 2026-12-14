package media

import (
	"encoding/binary"
	"fmt"
	"unicode/utf8"
)

// KindInput is a person's input for the captured display, from the viewer who drives.
const KindInput Kind = 4

// InputOp is what an input record does.
type InputOp byte

const (
	InputMove InputOp = iota + 1
	InputButtonDown
	InputButtonUp
	InputKeyDown
	InputKeyUp
	InputWheel
	InputText
	// InputReleaseAll lets go of every key and button still held, when the driver leaves or changes.
	InputReleaseAll
)

// Mouse buttons.
const (
	ButtonLeft byte = iota + 1
	ButtonRight
	ButtonMiddle
	ButtonBack
	ButtonForward
)

// MaxText is the most UTF-8 bytes one text record types.
const MaxText = 1024

// WheelNotch is one notch of a wheel in DX and DY, as Windows counts it.
const WheelNotch = 120

// Input is one input event. X and Y place the pointer over the captured display, 0 to 65535 edge to edge; Key is a
// USB HID usage on the keyboard page, so it names a key's place whatever the layout; DX and DY scroll right and up
// when above zero, WheelNotch to a notch; Text is typed as it is.
type Input struct {
	Op     InputOp
	X, Y   uint16
	Button byte
	Key    uint16
	DX, DY int16
	Text   string
}

func appendInput(b []byte, in Input) ([]byte, error) {
	b = append(b, byte(in.Op))
	le := binary.LittleEndian
	switch in.Op {
	case InputMove:
		return le.AppendUint16(le.AppendUint16(b, in.X), in.Y), nil
	case InputButtonDown, InputButtonUp:
		if in.Button < ButtonLeft || in.Button > ButtonForward {
			return nil, fmt.Errorf("media: no mouse button %d", in.Button)
		}
		return append(b, in.Button), nil
	case InputKeyDown, InputKeyUp:
		return le.AppendUint16(b, in.Key), nil
	case InputWheel:
		return le.AppendUint16(le.AppendUint16(b, uint16(in.DX)), uint16(in.DY)), nil
	case InputText:
		if in.Text == "" || len(in.Text) > MaxText || !utf8.ValidString(in.Text) {
			return nil, fmt.Errorf("media: text of %d bytes is empty, too long or not UTF-8", len(in.Text))
		}
		return append(b, in.Text...), nil
	case InputReleaseAll:
		return b, nil
	default:
		return nil, fmt.Errorf("media: no input op %d", in.Op)
	}
}

func parseInput(b []byte) (Input, error) {
	if len(b) == 0 {
		return Input{}, fmt.Errorf("%w: empty input", ErrFormat)
	}
	in, body := Input{Op: InputOp(b[0])}, b[1:]
	le := binary.LittleEndian
	want := map[InputOp]int{
		InputMove: 4, InputButtonDown: 1, InputButtonUp: 1, InputKeyDown: 2, InputKeyUp: 2, InputWheel: 4,
		InputReleaseAll: 0,
	}
	if n, ok := want[in.Op]; ok && len(body) != n {
		return Input{}, fmt.Errorf("%w: input op %d of %d bytes", ErrFormat, in.Op, len(body))
	}
	switch in.Op {
	case InputMove:
		in.X, in.Y = le.Uint16(body), le.Uint16(body[2:])
	case InputButtonDown, InputButtonUp:
		in.Button = body[0]
		if in.Button < ButtonLeft || in.Button > ButtonForward {
			return Input{}, fmt.Errorf("%w: mouse button %d", ErrFormat, in.Button)
		}
	case InputKeyDown, InputKeyUp:
		in.Key = le.Uint16(body)
	case InputWheel:
		in.DX, in.DY = int16(le.Uint16(body)), int16(le.Uint16(body[2:]))
	case InputText:
		if len(body) == 0 || len(body) > MaxText || !utf8.Valid(body) {
			return Input{}, fmt.Errorf("%w: text of %d bytes", ErrFormat, len(body))
		}
		in.Text = string(body)
	case InputReleaseAll:
	default:
		return Input{}, fmt.Errorf("%w: input op %d", ErrFormat, in.Op)
	}
	return in, nil
}
