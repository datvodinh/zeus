package media

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// TestThePublicAddressFollowsTheName: whatever the host name gives over time, the media process uses one of the
// IPv4 addresses it gave last, keeps its address while the name still gives it, and keeps it through a lookup that
// fails or gives no IPv4 address, so it is never left without one.
func TestThePublicAddressFollowsTheName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	pool := []net.IP{
		net.IPv4(127, 0, 0, 1), net.IPv4(127, 0, 0, 2), net.IPv4(127, 0, 0, 3), net.ParseIP("::1"),
	}
	rapid.Check(t, func(t *rapid.T) {
		for range rapid.IntRange(1, 20).Draw(t, "lookups") {
			before := r.m.PublicIP()
			var got []net.IP
			var err error
			if rapid.Bool().Draw(t, "fails") {
				err = errors.New("no answer")
			} else {
				for _, i := range rapid.SliceOfN(rapid.IntRange(0, len(pool)-1), 0, 4).Draw(t, "addresses") {
					got = append(got, pool[i])
				}
			}
			r.m.refresh(context.Background(), "agents.example.com", func(context.Context, string) ([]net.IP, error) {
				return got, err
			})
			after := r.m.PublicIP()
			v4 := slices.DeleteFunc(slices.Clone(got), func(ip net.IP) bool { return ip.To4() == nil })
			switch {
			case after == nil || after.To4() == nil:
				t.Fatalf("the address is %v", after)
			case len(v4) == 0 && !after.Equal(before):
				t.Fatalf("a lookup with no IPv4 address moved %v to %v", before, after)
			case len(v4) > 0 && !slices.ContainsFunc(v4, after.Equal):
				t.Fatalf("the name gave %v but the address is %v", v4, after)
			case slices.ContainsFunc(v4, before.Equal) && !after.Equal(before):
				t.Fatalf("the name still gave %v but the address moved to %v", before, after)
			}
		}
	})
}
