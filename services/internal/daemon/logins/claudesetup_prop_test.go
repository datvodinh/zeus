package logins

import (
	"context"
	"errors"
	"testing"

	"pgregory.net/rapid"
)

// Bug: the one-time "Sign in to Claude" item ended after 30 minutes when nobody pasted a code, and came back only
// when the machine reconnected (PR 39, 05d23dc).
// Property: for any run of pages, a page that ran out unused never ends the setup and never counts as a try; only
// three pages that took a wrong code, another failure, or the daemon stopping end it; and the first token wins.
func TestSetupLoopKeepsWaiting(t *testing.T) {
	type page struct {
		token string
		asked bool
		err   error
	}
	broken := errors.New("claude not found")
	rapid.Check(t, func(t *rapid.T) {
		pages := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) page {
			switch rapid.IntRange(0, 9).Draw(t, "page") {
			case 0:
				return page{token: "tok-" + rapid.StringMatching(`[a-z]{3}`).Draw(t, "token")}
			case 1:
				return page{err: broken} // could not run at all
			case 2, 3, 4:
				return page{asked: true, err: errors.New("wrong code")}
			default:
				return page{err: context.DeadlineExceeded} // ran out, nobody came
			}
		}), 0, 60).Draw(t, "pages")
		life, stop := context.WithCancel(context.Background())
		defer stop()
		shown := 0
		got := setupLoop(life, func() (string, bool, error) {
			if shown == len(pages) {
				stop() // the daemon stops while the last page is up
				return "", false, context.DeadlineExceeded
			}
			p := pages[shown]
			shown++
			return p.token, p.asked, p.err
		})

		want, wantShown, wrong := "", len(pages), 0
		for i, p := range pages {
			if p.token != "" {
				want, wantShown = p.token, i+1
				break
			}
			if p.asked {
				wrong++
			}
			if wrong == setupTries || (!p.asked && !errors.Is(p.err, context.DeadlineExceeded)) {
				wantShown = i + 1
				break
			}
		}
		if got != want {
			t.Fatalf("token %q, want %q", got, want)
		}
		if shown != wantShown {
			t.Fatalf("stopped after %d pages, want %d of %d", shown, wantShown, len(pages))
		}
	})
}
