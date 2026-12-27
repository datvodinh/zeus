//go:build integration

package host

import (
	"flag"
	"slices"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"
	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
)

// Bug: the daemon crashed when its database ended while it took the broker's mirror with a computer that had just come.
// Property: a mirror that a project side began to take before it was closed adds nobody, so that the next side hears of
// each computer; one the running side takes leaves exactly the computers it names.
func TestAMirrorIsOfTheSideThatTookIt(t *testing.T) {
	// Each case opens the records a few times: 20 cases, not rapid's 100.
	if f := flag.Lookup("rapid.checks"); f != nil && f.Value.String() == f.DefValue {
		_ = f.Value.Set("20")
		defer func() { _ = f.Value.Set(f.DefValue) }()
	}
	dsn := dbtest.New(t)
	rapid.Check(t, func(rt *rapid.T) {
		s, _ := newService(t)
		defer s.Close()
		open := func() {
			if _, err := s.Open(t.Context(), dsn); err != nil {
				rt.Fatal(err)
			}
		}
		here := func() []string {
			ids := []string{}
			for _, d := range s.online.All() {
				ids = append(ids, d.ID)
			}
			slices.Sort(ids)
			return ids
		}
		open()
		for range rapid.IntRange(1, 3).Draw(rt, "mirrors") {
			took, before := s.Side(), here()
			ids := rapid.SliceOfNDistinct(rapid.SampledFrom([]string{"mac_a", "mac_b", "mac_c"}), 0, 3, rapid.ID[string]).Draw(rt, "connected")
			slices.Sort(ids)
			var now []*structpb.Value
			for _, id := range ids {
				v, _ := structpb.NewValue(map[string]any{"id": id, "name": id})
				now = append(now, v)
			}
			ends := rapid.SampledFrom([]string{"goes on", "has ended", "is open again"}).Draw(rt, "the database")
			if ends != "goes on" {
				s.Close()
			}
			if ends == "is open again" {
				open()
			}
			s.connected(t.Context(), took, now)
			got := here()
			if ends == "goes on" && !slices.Equal(got, ids) {
				rt.Fatalf("%v are connected, want %v", got, ids)
			}
			if i := slices.IndexFunc(got, func(id string) bool { return !slices.Contains(before, id) }); ends != "goes on" && i >= 0 {
				rt.Fatalf("the database %s: %s was added, and the next side does not hear of it", ends, got[i])
			}
			if ends == "has ended" {
				open()
			}
		}
	})
}
