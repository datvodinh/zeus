package gitclone

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"pgregory.net/rapid"
)

// Property: whoever needs a clone as origin is from a moment on gets it so, waits no longer than he wants to, and no fetch
// is made that nobody needs: of five threads that start together, at most two fetch.
func TestThoseWhoNeedACloneAtTheSameTimeShareAFetch(t *testing.T) {
	type fetch struct{ from, to time.Time }
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 8).Draw(rt, "threads")
		ms := func(of string, most int) []time.Duration {
			out := make([]time.Duration, n)
			for k, d := range rapid.SliceOfN(rapid.IntRange(0, most), n, n).Draw(rt, of) {
				out[k] = time.Duration(d) * time.Millisecond
			}
			return out
		}
		starts, takes, patience := ms("start", 100), ms("a fetch takes", 100), ms("patience", 1000)
		fails := rapid.SliceOfN(rapid.Bool(), n, n).Draw(rt, "a fetch fails")
		var wrong []string
		synctest.Test(t, func(t *testing.T) {
			c, broken := NewShared(), errors.New("broken")
			var mu sync.Mutex
			var all sync.WaitGroup
			var good []fetch
			running := false
			say := func(ok bool, what string) {
				if !ok {
					wrong = append(wrong, what)
				}
			}
			for k := range n {
				all.Go(func() {
					time.Sleep(starts[k])
					since := time.Now()
					ctx, stop := context.WithTimeout(t.Context(), patience[k])
					defer stop()
					err := c.Fresh(ctx, since, func() error {
						mu.Lock()
						say(!running, "two fetches run at once")
						say(len(good) == 0 || !good[len(good)-1].from.After(since), "a fetch that the last one made needless")
						running = true
						from := time.Now()
						mu.Unlock()
						select {
						case <-time.After(takes[k] + 1):
						case <-ctx.Done():
							err := ctx.Err()
							mu.Lock()
							running = false
							mu.Unlock()
							return err
						}
						mu.Lock()
						defer mu.Unlock()
						running = false
						if fails[k] {
							return broken
						}
						good = append(good, fetch{from, time.Now()})
						return nil
					})
					mu.Lock()
					defer mu.Unlock()
					now := time.Now()
					say(now.Sub(since) <= patience[k], "it waits longer than it wants to")
					say(!errors.Is(err, broken) || fails[k], "the failure of another one's fetch")
					if err == nil {
						say(slices.ContainsFunc(good, func(f fetch) bool { return !f.from.Before(since) && !f.to.After(now) }), "a clone that is too old")
					}
				})
			}
			all.Wait()
		})
		if len(wrong) > 0 {
			rt.Fatal(wrong)
		}
	})
}
