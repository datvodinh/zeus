package media

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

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
