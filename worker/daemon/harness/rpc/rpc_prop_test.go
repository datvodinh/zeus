package rpc

import (
	"context"
	"errors"
	"testing"

	"pgregory.net/rapid"
)

type brokenWriter struct{ err error }

func (w brokenWriter) Write([]byte) (int, error) { return 0, w.err }

// Bug: a prompt written to an agent killed a moment earlier failed with the raw EPIPE, so the ACP adapter made up an
// "error" turn end for a dead agent and could send it after its items had closed (CI run 48620818117).
// Property: whatever the call and whatever the write failure, Call fails with ErrClosed and leaves nothing pending.
func TestACallThatCannotBeWrittenIsClosed(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		werr := errors.New(rapid.StringN(0, 40, -1).Draw(t, "write error"))
		c := New(brokenWriter{err: werr}, rapid.Bool().Draw(t, "v2"))
		params := rapid.MapOfN(rapid.StringN(0, 8, -1), rapid.StringN(0, 16, -1), 0, 4).Draw(t, "params")
		var out map[string]any
		err := c.Call(context.Background(), rapid.StringN(0, 20, -1).Draw(t, "method"), params, &out)
		if !errors.Is(err, ErrClosed) || !errors.Is(err, werr) {
			t.Fatalf("Call = %v, want ErrClosed wrapping %v", err, werr)
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if len(c.pending) != 0 {
			t.Fatalf("%d calls left pending", len(c.pending))
		}
	})
}
