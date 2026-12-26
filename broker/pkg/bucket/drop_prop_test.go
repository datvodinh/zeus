package bucket

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a removed worker kept its keys to the bucket when the S3 server was away in that moment, or the broker was stopped.
// Property: once the S3 server answers and the pass has run, no removed worker has a key, whatever came before, and every
// other worker has the one that it was given last.
func TestARemovedWorkersKeysGoOnceTheServerAnswers(t *testing.T) {
	ctx := context.Background()
	rapid.Check(t, func(rt *rapid.T) {
		f := &fakeIAM{users: map[string][]string{}}
		srv := httptest.NewServer(f)
		defer srv.Close()
		var s *Service
		starts := func(*rapid.T) {
			s = New(Config{Endpoint: srv.URL, Bucket: "b", AccessKey: "admin", SecretKey: "secret"}, "w1", slog.New(slog.DiscardHandler))
		}
		starts(rt)
		given, removed := map[string]string{}, []string{}
		some := rapid.SampledFrom([]string{"m1", "m2", "m3"})
		rt.Repeat(map[string]func(*rapid.T){
			"a worker asks for its keys": func(rt *rapid.T) {
				m := some.Draw(rt, "worker")
				if slices.Contains(removed, m) {
					return
				}
				if a, err := s.Access(ctx, m); err == nil {
					given[m] = a.AccessKey
				} else {
					delete(given, m) // it asks again
				}
			},
			"a worker is removed": func(rt *rapid.T) {
				if m := some.Draw(rt, "worker"); !slices.Contains(removed, m) {
					removed = append(removed, m)
				}
				s.Drop(ctx, removed)
			},
			"the S3 server goes away": func(rt *rapid.T) { f.away, f.answers = true, rapid.IntRange(0, 5).Draw(rt, "answers") },
			"the S3 server is back":   func(*rapid.T) { f.away = false },
			"the pass":                func(*rapid.T) { s.Drop(ctx, removed) },
			"the broker starts again": starts,
		})
		f.away = false
		s.Drop(ctx, removed)
		for _, m := range removed {
			if keys, is := f.users[user(m)]; is {
				rt.Fatalf("%s was removed and has the keys %v", m, keys)
			}
		}
		for m, key := range given {
			if keys := f.users[user(m)]; !slices.Contains(removed, m) && !slices.Equal(keys, []string{key}) {
				rt.Fatalf("%s was given %s and has the keys %v", m, key, keys)
			}
		}
	})
}
