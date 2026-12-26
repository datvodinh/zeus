package again

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"example.com/app/shared/common/wire"
)

func TestHowLongSomethingIsTriedAgain(t *testing.T) {
	away, cannot, no := &wire.Error{Code: "unavailable", Reason: "away"}, wire.Errf("internal", "the disk is full"), wire.Errf("not_found", "no such run")
	const most = 2 * time.Minute
	for _, c := range []struct {
		what string
		most time.Duration
		says []error // and the last of them from then on
		want error
		took time.Duration // at least, and less than half a minute more
	}{
		{"it works", most, []error{nil}, nil, 0},
		{"the answer is no", most, []error{no}, no, 0},
		{"it is away for an hour", most, append(slices.Repeat([]error{away}, 720), nil), nil, 59*time.Minute + 30*time.Second},
		{"it cannot do it", most, []error{cannot}, cannot, most},
		{"it cannot do it after it was away", most, append(slices.Repeat([]error{cannot, away}, 60), cannot), cannot, 16*time.Minute + 30*time.Second},
		{"there is no end to it", 0, append(slices.Repeat([]error{cannot}, 100), nil), nil, 47*time.Minute + 15*time.Second},
	} {
		t.Run(c.what, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				from, says := time.Now(), c.says
				err := Pace(Beat).Insist(t.Context(), c.most, func() error {
					now := says[0]
					says = says[min(1, len(says)-1):]
					return now
				})
				if took := time.Since(from); !errors.Is(err, c.want) || took < c.took || took > c.took+30*time.Second {
					t.Fatalf("it is %v after %v, not %v after %v", err, took, c.want, c.took)
				}
			})
		})
	}
}

func TestNobodyWantsItAnyMore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), time.Minute)
		defer stop()
		from := time.Now()
		err := Pace(Beat).Insist(ctx, 0, func() error { return wire.Errf("internal", "not yet") })
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(from) != time.Minute {
			t.Fatalf("it is %v after %v", err, time.Since(from))
		}
	})
}
