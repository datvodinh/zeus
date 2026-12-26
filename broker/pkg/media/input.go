package media

import (
	"errors"
	"fmt"
	"math"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/media"
)

// errInput is a data channel message that is no RemoteInput a computer could be sent.
var errInput = errors.New("media: not a remote input")

var inputOps = map[string]media.InputOp{
	"move":        media.InputMove,
	"button_down": media.InputButtonDown,
	"button_up":   media.InputButtonUp,
	"key_down":    media.InputKeyDown,
	"key_up":      media.InputKeyUp,
	"wheel":       media.InputWheel,
	"text":        media.InputText,
	"release_all": media.InputReleaseAll,
}

var inputButtons = map[string]byte{
	"left":    media.ButtonLeft,
	"right":   media.ButtonRight,
	"middle":  media.ButtonMiddle,
	"back":    media.ButtonBack,
	"forward": media.ButtonForward,
}

// parseInput reads one data channel message, a RemoteInput (proto/protocol/v1/desktops.proto), as the record the
// computer is sent. Only what the op uses is read; a value the record cannot hold is refused, never cut short.
func parseInput(data []byte) (media.Input, error) {
	var r pb.RemoteInput
	if err := proto.Unmarshal(data, &r); err != nil {
		return media.Input{}, fmt.Errorf("%w: %w", errInput, err)
	}
	in := media.Input{Op: inputOps[r.Op]}
	ok := true
	switch in.Op {
	case media.InputMove:
		ok = r.X <= math.MaxUint16 && r.Y <= math.MaxUint16
		in.X, in.Y = uint16(r.X), uint16(r.Y)
	case media.InputButtonDown, media.InputButtonUp:
		in.Button, ok = inputButtons[r.Button]
	case media.InputKeyDown, media.InputKeyUp:
		ok = r.Key > 0 && r.Key <= math.MaxUint16
		in.Key = uint16(r.Key)
	case media.InputWheel:
		ok = fits16(r.Dx) && fits16(r.Dy)
		in.DX, in.DY = int16(r.Dx), int16(r.Dy)
	case media.InputText:
		ok = r.Text != "" && len(r.Text) <= media.MaxText
		in.Text = r.Text
	case media.InputReleaseAll:
	default:
		ok = false
	}
	if !ok {
		return media.Input{}, fmt.Errorf("%w: %s", errInput, r.Op)
	}
	return in, nil
}

func fits16(v int32) bool { return v >= math.MinInt16 && v <= math.MaxInt16 }
