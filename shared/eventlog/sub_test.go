package eventlog

import (
	"testing"
)

func TestAppendingNothingNeedsNoDatabase(t *testing.T) {
	t.Parallel()
	l := New(nil)
	evs, err := l.AppendMany(t.Context(), "s", nil)
	if err != nil || len(evs) != 0 {
		t.Fatalf("AppendMany(nil) = %v, %v", evs, err)
	}
}
