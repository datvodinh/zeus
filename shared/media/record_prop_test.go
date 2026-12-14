package media

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"pgregory.net/rapid"
)

type chunked struct {
	b     []byte
	sizes []int
}

func (c *chunked) Read(p []byte) (int, error) {
	if len(c.b) == 0 {
		return 0, io.EOF
	}
	n := len(c.b)
	if len(c.sizes) > 0 {
		n = min(n, c.sizes[0])
		c.sizes = c.sizes[1:]
	}
	n = copy(p, c.b[:n])
	c.b = c.b[n:]
	return n, nil
}

func drawRecord(t *rapid.T) Record {
	switch rapid.IntRange(0, 2).Draw(t, "kind") {
	case 0, 1:
		k := KindVideo
		if rapid.Bool().Draw(t, "audio") {
			k = KindAudio
		}
		return Record{Kind: k, Frame: Frame{
			Index:    rapid.Uint64().Draw(t, "index"),
			Duration: rapid.Uint64().Draw(t, "duration"),
			Flags:    rapid.Byte().Draw(t, "flags"),
			Payload:  rapid.SliceOfN(rapid.Byte(), 0, 300).Draw(t, "payload"),
		}}
	default:
		return Record{Kind: KindControl, Control: Control{
			Op:    rapid.SampledFrom([]Op{OpKeyframe, OpBitrateKbps}).Draw(t, "op"),
			Value: rapid.Uint32().Draw(t, "value"),
		}}
	}
}

// TestFrameRecordsSurviveAnySplit pins the stream rule: however a stream is cut into reads, the records come out
// whole and in order, and a stream cut short ends in io.ErrUnexpectedEOF, never in a partial record.
func TestFrameRecordsSurviveAnySplit(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		recs := rapid.SliceOfN(rapid.Custom(drawRecord), 0, 12).Draw(t, "records")
		var buf bytes.Buffer
		var ends []int
		for _, r := range recs {
			if err := Write(&buf, r); err != nil {
				t.Fatal(err)
			}
			ends = append(ends, buf.Len())
		}
		cut := rapid.IntRange(0, buf.Len()).Draw(t, "cut")
		sizes := rapid.SliceOfN(rapid.IntRange(1, 64), 0, 200).Draw(t, "reads")
		rd := NewReader(&chunked{b: buf.Bytes()[:cut], sizes: sizes})
		for i, want := range recs {
			got, err := rd.Next()
			if ends[i] > cut {
				atBoundary := i == 0 && cut == 0 || i > 0 && ends[i-1] == cut
				cleanEnd := errors.Is(err, io.EOF) && atBoundary
				if !errors.Is(err, io.ErrUnexpectedEOF) && !cleanEnd {
					t.Fatalf("record %d cut at %d: %v", i, cut, err)
				}
				return
			}
			if err != nil || !Equal(got, want) {
				t.Fatalf("record %d: got %+v, %v; want %+v", i, got, err, want)
			}
		}
		if _, err := rd.Next(); !errors.Is(err, io.EOF) {
			t.Fatalf("after the last record: %v", err)
		}
	})
}
