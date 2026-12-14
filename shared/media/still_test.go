package media

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestStillAndVideoControlsRoundTrip(t *testing.T) {
	t.Parallel()
	want := []Record{
		{Kind: KindStill, Still: Still{Width: 1280, Height: 800, JPEG: []byte{0xFF, 0xD8, 0xFF, 0xD9}}},
		{Kind: KindControl, Control: Control{Op: OpVideoStart}},
		{Kind: KindControl, Control: Control{Op: OpVideoStop}},
	}
	var buf bytes.Buffer
	for _, r := range want {
		if err := Write(&buf, r); err != nil {
			t.Fatal(err)
		}
	}
	rd := NewReader(&buf)
	for i, w := range want {
		got, err := rd.Next()
		if err != nil || !Equal(got, w) {
			t.Fatalf("record %d: got %+v, %v", i, got, err)
		}
	}
}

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
