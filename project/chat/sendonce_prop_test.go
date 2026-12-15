package chat

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"pgregory.net/rapid"
)

// Bug (the iPhone's Outbox, 2026-12-15): a send whose answer was lost was retried and the chat showed the message
// twice. Property: whatever ids, overlaps and failed posts, an id is posted at most once while its post succeeds, and
// every send of an id that answers without an error answers that one post's id.
func TestAnAppsIDPostsOnce(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		var o sentOnce
		var mu sync.Mutex
		posted := map[string][]string{}
		n := 0
		ids := rapid.SliceOfN(rapid.SampledFrom([]string{"a", "b", "c"}), 1, 20).Draw(rt, "sends")
		fails := rapid.SliceOfN(rapid.Bool(), len(ids), len(ids)).Draw(rt, "fails")
		type answer struct{ key, id string }
		answers := make(chan answer, len(ids))
		var wg sync.WaitGroup
		for i, key := range ids {
			wg.Go(func() {
				id, err := o.do(context.Background(), key, func() (string, error) {
					mu.Lock()
					defer mu.Unlock()
					if fails[i] {
						return "", errors.New("lost")
					}
					n++
					id := fmt.Sprintf("ev-%d", n)
					posted[key] = append(posted[key], id)
					return id, nil
				})
				if err == nil {
					answers <- answer{key, id}
				}
			})
		}
		wg.Wait()
		close(answers)
		for key, ps := range posted {
			if len(ps) > 1 {
				rt.Fatalf("id %s posted %d times: %v", key, len(ps), ps)
			}
		}
		for a := range answers {
			if ps := posted[a.key]; len(ps) != 1 || ps[0] != a.id {
				rt.Fatalf("a send of %s answered %s, posted %v", a.key, a.id, ps)
			}
		}
	})
}

func TestARepeatWaitsForTheFirstAndAnswersItsID(t *testing.T) {
	t.Parallel()
	var o sentOnce
	release := make(chan struct{})
	started := make(chan struct{})
	first := make(chan string)
	go func() {
		id, _ := o.do(context.Background(), "k", func() (string, error) {
			close(started)
			<-release
			return "ev-1", nil
		})
		first <- id
	}()
	<-started
	second := make(chan string)
	go func() {
		id, _ := o.do(context.Background(), "k", func() (string, error) { return "ev-2", nil })
		second <- id
	}()
	close(release)
	if a, b := <-first, <-second; a != "ev-1" || b != "ev-1" {
		t.Fatalf("got %q and %q, want ev-1 twice", a, b)
	}
}
