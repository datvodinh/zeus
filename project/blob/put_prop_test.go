package blob

import (
	"errors"
	"io"
	"testing"

	"pgregory.net/rapid"
)

// Bug: what came of a source that broke off with io.ErrUnexpectedEOF, as an upload does whose connection breaks, was kept
// as all of it.
// Property: wherever a source breaks, and with whatever error, nothing is kept and the error comes back.
func TestPropABrokenSourceKeepsNothing(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	rapid.Check(t, func(rt *rapid.T) {
		after := rapid.SampledFrom([]int{0, 1, 100, chunk - 1, chunk, chunk + 1}).Draw(rt, "after")
		end := rapid.SampledFrom([]error{io.ErrUnexpectedEOF, io.ErrClosedPipe, errors.New("gone")}).Draw(rt, "end")
		if _, err := s.Put("p1", "a", &failing{after, end}, 0); !errors.Is(err, end) || s.Has("a") {
			rt.Fatalf("after %d bytes and %v it is kept: %v (%v)", after, end, s.Has("a"), err)
		}
	})
}
