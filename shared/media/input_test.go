package media

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestInputRecordRoundTrip(t *testing.T) {
	t.Parallel()
	want := []Input{
		{Op: InputMove, X: 0, Y: 65535},
		{Op: InputButtonDown, Button: ButtonLeft},
		{Op: InputButtonUp, Button: ButtonForward},
		{Op: InputKeyDown, Key: 0xE1},
		{Op: InputKeyUp, Key: 0x04},
		{Op: InputWheel, DX: -120, DY: 360},
		{Op: InputText, Text: "héllo, 世界"},
		{Op: InputReleaseAll},
	}
	var buf bytes.Buffer
	for _, in := range want {
		if err := Write(&buf, Record{Kind: KindInput, Input: in}); err != nil {
			t.Fatal(err)
		}
	}
	rd := NewReader(&buf)
	for i, w := range want {
		got, err := rd.Next()
		if err != nil || !Equal(got, Record{Kind: KindInput, Input: w}) {
			t.Fatalf("input %d: got %+v, %v; want %+v", i, got.Input, err, w)
		}
	}
	if _, err := rd.Next(); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestRefusedInputs(t *testing.T) {
	t.Parallel()
	bad := []Input{
		{Op: 0},
		{Op: InputButtonDown, Button: 0},
		{Op: InputButtonDown, Button: ButtonForward + 1},
		{Op: InputText, Text: ""},
		{Op: InputText, Text: strings.Repeat("a", MaxText+1)},
		{Op: InputText, Text: "\xff"},
	}
	for _, in := range bad {
		if err := Write(io.Discard, Record{Kind: KindInput, Input: in}); err == nil {
			t.Errorf("wrote %+v", in)
		}
	}
	wire := [][]byte{
		{0, 0, 0, 2, byte(KindInput), 99},
		{0, 0, 0, 3, byte(KindInput), byte(InputMove), 1},
		{0, 0, 0, 3, byte(KindInput), byte(InputButtonDown), 9},
		{0, 0, 0, 3, byte(KindInput), byte(InputText), 0xff},
		{0, 0, 0, 3, byte(KindInput), byte(InputReleaseAll), 0},
	}
	for _, b := range wire {
		if _, err := NewReader(bytes.NewReader(b)).Next(); !errors.Is(err, ErrFormat) {
			t.Errorf("% x: %v, want ErrFormat", b, err)
		}
	}
}
