package media

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestFrameRecordRoundTrip(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	want := []Record{
		{Kind: KindVideo, Frame: Frame{Index: 7, Duration: 1500, Flags: FlagKeyframe, Payload: []byte{0, 0, 0, 1, 0x65}}},
		{Kind: KindAudio, Frame: Frame{Index: 8, Duration: 450, Payload: []byte("opus")}},
		{Kind: KindControl, Control: Control{Op: OpKeyframe}},
		{Kind: KindControl, Control: Control{Op: OpBitrateKbps, Value: 8000}},
		{Kind: KindVideo, Frame: Frame{Index: 9, Duration: 1500}},
	}
	for _, r := range want {
		if err := Write(&buf, r); err != nil {
			t.Fatal(err)
		}
	}
	rd := NewReader(&buf)
	for i, w := range want {
		got, err := rd.Next()
		if err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
		if !Equal(got, w) {
			t.Fatalf("record %d: got %+v, want %+v", i, got, w)
		}
	}
	if _, err := rd.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("after the last record: %v, want io.EOF", err)
	}
}

func TestKeyframeFlag(t *testing.T) {
	t.Parallel()
	if !(Frame{Flags: FlagKeyframe | 4}).Keyframe() || (Frame{Flags: 2}).Keyframe() {
		t.Fatal("Keyframe must read bit 0 only")
	}
}

func TestShortReadIsAnError(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := Write(&buf, Record{Kind: KindVideo, Frame: Frame{Index: 1, Payload: []byte("abcdef")}}); err != nil {
		t.Fatal(err)
	}
	whole := buf.Bytes()
	for cut := 1; cut < len(whole); cut++ {
		_, err := NewReader(bytes.NewReader(whole[:cut])).Next()
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("cut at %d of %d: %v, want io.ErrUnexpectedEOF", cut, len(whole), err)
		}
	}
}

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
