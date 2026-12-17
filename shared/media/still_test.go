package media

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestRefusedStills(t *testing.T) {
	t.Parallel()
	for _, s := range []Still{{Width: 1, Height: 1}, {Width: 0, Height: 1, JPEG: []byte{1}}, {Width: 1, Height: 0, JPEG: []byte{1}}} {
		if err := Write(io.Discard, Record{Kind: KindStill, Still: s}); err == nil {
			t.Errorf("wrote %+v", s)
		}
	}
	if err := Write(io.Discard, Record{Kind: KindStill, Still: Still{Width: 1, Height: 1, JPEG: make([]byte, MaxPayload+1)}}); err == nil {
		t.Error("wrote a still over MaxPayload")
	}
	for _, b := range [][]byte{{0, 0, 0, 5, byte(KindStill), 1, 0, 0, 0}, {0, 0, 0, 9, byte(KindStill), 1, 0, 0, 0, 1, 0, 0, 0}} {
		if _, err := NewReader(bytes.NewReader(b)).Next(); !errors.Is(err, ErrFormat) {
			t.Errorf("% x: %v", b, err)
		}
	}
}
