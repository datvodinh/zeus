package media

import (
	"testing"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/media"
)

// encode is a computer's input record as an app sends it on a data channel.
func encode(t interface{ Fatal(...any) }, in media.Input) []byte {
	r := &pb.RemoteInput{
		X: uint32(in.X), Y: uint32(in.Y), Key: uint32(in.Key), Dx: int32(in.DX), Dy: int32(in.DY), Text: in.Text,
	}
	for name, op := range inputOps {
		if op == in.Op {
			r.Op = name
		}
	}
	for name, b := range inputButtons {
		if b == in.Button {
			r.Button = name
		}
	}
	data, err := proto.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestAnInputTheComputerCannotTakeIsRefused(t *testing.T) {
	t.Parallel()
	long := make([]byte, media.MaxText+1)
	for i := range long {
		long[i] = 'a'
	}
	for name, r := range map[string]*pb.RemoteInput{
		"nothing":               {},
		"no such op":            {Op: "click"},
		"a move off the screen": {Op: "move", X: 65536},
		"no such button":        {Op: "button_down", Button: "left "},
		"no button":             {Op: "button_up"},
		"no key":                {Op: "key_down"},
		"a key past the page":   {Op: "key_up", Key: 1 << 16},
		"a wheel too far":       {Op: "wheel", Dy: 1 << 15},
		"no text":               {Op: "text"},
		"too much text":         {Op: "text", Text: string(long)},
	} {
		data, err := proto.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if in, err := parseInput(data); err == nil {
			t.Errorf("%s: taken as %+v", name, in)
		}
	}
	if _, err := parseInput([]byte{0xff}); err == nil {
		t.Error("took bytes that are no message")
	}
}
