package daemon

import (
	"errors"
	"net/http"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a removed computer took the broker's refusal for a line that broke, and stayed paired for ever. Property: of all
// that a broker, or what is in front of it, may answer, only 410 unpairs a computer; with any other answer, or none, it
// goes on trying.
func TestOnlyTheBrokersWordUnpairsAComputer(t *testing.T) {
	t.Parallel()
	failed := errors.New("no connection")
	rapid.Check(t, func(rt *rapid.T) {
		var res *http.Response
		code := rapid.OneOf(rapid.Just(0), rapid.Just(http.StatusGone), rapid.IntRange(100, 599)).Draw(rt, "status, 0 for no answer")
		if code != 0 {
			res = &http.Response{StatusCode: code}
		}
		if got := errors.Is(refused(res, failed), ErrRemoved); got != (code == http.StatusGone) {
			rt.Fatalf("status %d: removed %v", code, got)
		}
	})
}
