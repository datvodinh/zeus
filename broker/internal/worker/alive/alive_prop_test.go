package alive

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"pgregory.net/rapid"
)

// Bug: a broker that hung was never started again: nothing told Docker or systemd to. Property: whatever each look finds,
// an answer, an error or nothing at all, the broker starts over at the first moment a whole row of looks failed, not one
// look earlier, and never for looks that failed apart.
func TestABrokerStartsOverOnlyAfterAWholeRowOfFailedLooks(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		looks := rapid.SliceOfN(rapid.SampledFrom([]string{"fine", "fine", "wrong", "hangs", "hangs"}), 1, 40).Draw(rt, "looks")
		want := 0
		for i, row := 0, 0; i < len(looks) && want == 0; i++ {
			if row++; looks[i] == "fine" {
				row = 0
			}
			if row == tries {
				want = i + 1
			}
		}
		const limit = time.Minute
		var after time.Duration
		var why error
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			from, n := time.Now(), 0
			look := func(ctx context.Context) error {
				n++
				if n > len(looks) {
					cancel()
					return nil
				}
				switch looks[n-1] {
				case "wrong":
					return errors.New("no")
				case "hangs":
					<-ctx.Done()
					time.Sleep(time.Second)
				}
				return nil
			}
			New(limit, look, func(err error) { after, why = time.Since(from), err; cancel() }).Run(ctx)
			time.Sleep(time.Minute)
		})
		// Look n begins after n intervals and may take one more.
		const every = limit / tries
		switch {
		case want == 0 && why != nil:
			rt.Fatalf("it started over after %v for looks that failed apart", after)
		case want > 0 && why == nil:
			rt.Fatalf("it never started over, want at look %d", want)
		case want > 0 && (after < time.Duration(want)*every || after > time.Duration(want+1)*every):
			rt.Fatalf("it started over after %v, want at look %d", after, want)
		}
	})
}

// What hangs is named, and what works beside it is not held up nor blamed.
func TestACheckNamesExactlyWhatDoesNotCome(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		names := []string{"the first", "the second", "the third", "the fourth"}
		state := map[string]string{}
		var needs []Need
		var want []string
		for _, name := range names {
			s := rapid.SampledFrom([]string{"fine", "wrong", "hangs"}).Draw(rt, name)
			state[name] = s
			if s != "fine" {
				want = append(want, name)
			}
		}
		var err error
		synctest.Test(t, func(t *testing.T) {
			stop := make(chan struct{})
			for _, name := range names {
				needs = append(needs, Need{name, func(context.Context) error {
					switch state[name] {
					case "wrong":
						return errors.New("no")
					case "hangs":
						<-stop
					}
					return nil
				}})
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			err = Check(ctx, needs...)
			close(stop)
		})
		var got []string
		if missing, ok := errors.AsType[*MissingError](err); ok {
			got = missing.What
		}
		if !slices.Equal(got, want) {
			rt.Fatalf("blamed %q, want %q", got, want)
		}
	})
}
