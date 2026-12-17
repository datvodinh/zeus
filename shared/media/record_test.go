package media

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestRefusedRecords(t *testing.T) {
	t.Parallel()
	cases := map[string][]byte{
		"empty":         {0, 0, 0, 0},
		"too long":      {0xff, 0xff, 0xff, 0xff},
		"unknown kind":  {0, 0, 0, 1, 9},
		"short frame":   {0, 0, 0, 3, byte(KindVideo), 1, 2},
		"short control": {0, 0, 0, 2, byte(KindControl), byte(OpBitrateKbps)},
		"unknown op":    {0, 0, 0, 6, byte(KindControl), 9, 0, 0, 0, 0},
	}
	for name, b := range cases {
		if _, err := NewReader(bytes.NewReader(b)).Next(); err == nil || errors.Is(err, io.EOF) {
			t.Errorf("%s: got %v, want a format error", name, err)
		}
	}
	if err := Write(io.Discard, Record{Kind: KindVideo, Frame: Frame{Payload: make([]byte, MaxPayload+1)}}); err == nil {
		t.Error("a payload over MaxPayload was written")
	}
	if err := Write(io.Discard, Record{Kind: 0}); err == nil {
		t.Error("a record of no kind was written")
	}
}
