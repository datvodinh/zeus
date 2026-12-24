package pieces

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"pgregory.net/rapid"
)

// stream gives its parts one after another, the last one with its end or before it.
type stream struct {
	parts [][]byte
	end   error
	with  bool
}

func (s *stream) Read(p []byte) (int, error) {
	if len(s.parts) == 0 {
		return 0, s.end
	}
	n := copy(p, s.parts[0])
	if s.parts[0] = s.parts[0][n:]; len(s.parts[0]) == 0 {
		s.parts = s.parts[1:]
	}
	if s.with && len(s.parts) == 0 {
		return n, s.end
	}
	return n, nil
}

// Property: whatever parts it comes in, all of a stream is read, in full pieces but for the last, and it is over only when it
// ended.
func TestPropAStreamIsOverOnlyAtItsEnd(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		parts := rapid.SliceOf(rapid.SliceOfN(rapid.Byte(), 0, 9)).Draw(t, "parts")
		end := rapid.SampledFrom([]error{io.EOF, io.ErrUnexpectedEOF, io.ErrClosedPipe, errors.New("gone")}).Draw(t, "end")
		size := rapid.IntRange(1, 7).Draw(t, "size")
		var want, got []byte
		for _, p := range parts {
			want = append(want, p...)
		}
		r := &stream{parts: parts, end: end, with: rapid.Bool().Draw(t, "with")}
		for {
			piece := make([]byte, size)
			n, over, err := Next(r, piece)
			got = append(got, piece[:n]...)
			if over || err != nil {
				if over != errors.Is(end, io.EOF) || !over && !errors.Is(err, end) || !bytes.Equal(got, want) {
					t.Fatalf("after %q of %q it is over %v (%v)", got, want, over, err)
				}
				return
			}
			if n != size {
				t.Fatalf("a piece of %d in the middle", n)
			}
		}
	})
}
