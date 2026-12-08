package host

import (
	"bytes"
	"net/http"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a file downloaded from a project on its computer came back with a block of wrong bytes, about one time in
// thirty. A piece of the answer was taken from the buffer under the lock and copied after it, and the handler's
// next write, which may move what the buffer holds, changed the piece before it was copied.
// Property: however the handler's writes and the broker's reads take turns, the pieces put together are the bytes
// the handler wrote, also when every piece is looked at only after all the writes.
func TestThePiecesOfAnAnswerAreWhatTheHandlerWrote(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := &passing{head: make(chan struct{}), done: make(chan struct{}), header: http.Header{}, room: make(chan struct{}, 1), more: make(chan struct{}, 1)}
		var wrote []byte
		var pieces [][]byte
		steps := rapid.IntRange(1, 60).Draw(t, "steps")
		for i := range steps {
			if rapid.Bool().Draw(t, "write") {
				b := bytes.Repeat([]byte{byte(i + 1)}, rapid.IntRange(1, 5000).Draw(t, "size"))
				if _, err := p.Write(b); err != nil {
					t.Fatal(err)
				}
				wrote = append(wrote, b...)
				continue
			}
			if piece := p.next(rapid.IntRange(1, 3000).Draw(t, "piece")); len(piece) > 0 {
				pieces = append(pieces, piece)
			}
		}
		for {
			piece := p.next(4096)
			if len(piece) == 0 {
				break
			}
			pieces = append(pieces, piece)
		}
		if got := bytes.Join(pieces, nil); !bytes.Equal(got, wrote) {
			t.Fatalf("the pieces hold %d bytes that are not the %d written", len(got), len(wrote))
		}
	})
}
