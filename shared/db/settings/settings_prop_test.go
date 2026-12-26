//go:build integration

package settings_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/settings"
)

// Bug: what you always allow was read and then written with one more: a read that failed, or a change in between, lost it.
// Property: a setting is what every change so far made of it, also when several come at once. One that is not wanted, or
// that the database does not take, leaves it as it was.
func TestASettingIsWhatItsChangesMade(t *testing.T) {
	pool := dbtest.Pool(t)
	change := func(n int, how string) error {
		ctx, away := context.WithCancel(t.Context())
		defer away()
		if how == "no database" {
			away()
		}
		return settings.Change(ctx, pool, "numbers", func(was []int) ([]int, error) {
			switch how {
			case "not wanted":
				return nil, errors.ErrUnsupported
			case "the database goes":
				away()
			}
			return append(was, n), nil
		})
	}
	hows := rapid.SliceOfN(rapid.SampledFrom([]string{"", "", "", "not wanted", "no database", "the database goes"}), 1, 4)
	rapid.Check(t, func(rt *rapid.T) {
		if _, err := pool.Exec(t.Context(), `DELETE FROM settings`); err != nil {
			t.Fatal(err)
		}
		n, want := 0, []int(nil)
		for range rapid.IntRange(1, 5).Draw(rt, "times") {
			var all sync.WaitGroup
			for _, how := range hows.Draw(rt, "at once") {
				n++
				next := n
				if how == "" {
					want = append(want, next)
				}
				all.Go(func() {
					if err := change(next, how); (err == nil) != (how == "") {
						t.Errorf("a change (%s): %v", how, err)
					}
				})
			}
			all.Wait()
			var got []int
			b, err := store.New(pool).GetSetting(t.Context(), "numbers")
			if err == nil {
				err = json.Unmarshal(b, &got)
			}
			if slices.Sort(got); !slices.Equal(got, want) {
				rt.Fatalf("the numbers are %v, and not %v: %v", got, want, err)
			}
		}
	})
}
