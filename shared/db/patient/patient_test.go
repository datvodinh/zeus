package patient

import (
	"context"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

// An absence of the database that is shorter than most is noticed by nobody. A longer one holds up whoever reads for
// that long once, however much they read.
func TestReadsWaitForTheDatabaseTogether(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := New(nil)
		for _, away := range []time.Duration{time.Second, most - time.Second, most - time.Second, time.Minute, most - time.Second} {
			from, failed := time.Now(), 0
			for range 100 {
				if r.insist(t.Context(), func() error {
					if time.Since(from) < away {
						return io.ErrUnexpectedEOF
					}
					return nil
				}) != nil {
					failed++
				}
			}
			took := time.Since(from)
			if long := away > most; took > most+time.Second || !long && failed > 0 || long && failed < 100 {
				t.Errorf("away for %v: %d of 100 reads failed, after %v", away, failed, took)
			}
			time.Sleep(away - took)
		}
	})
}

// Who never gets an answer while others do gives up too.
func TestAReadThatIsNeverAnsweredGivesUp(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		r, from := New(nil), time.Now()
		err := r.insist(ctx, func() error {
			_ = r.insist(ctx, func() error { return nil })
			return io.ErrUnexpectedEOF
		})
		if took := time.Since(from); err == nil || took < most || took > most+time.Second {
			t.Errorf("it waited %v: %v", took, err)
		}
	})
}
