//go:build integration

package homes

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: that a computer stays away was said once, so a broker or a project's computer that was off just then missed it.
// Property: whatever connects, leaves, is started again or refuses a mirror, the last one that each computer with projects
// took names those that have been away for MoveAfter, and no other.
func TestEveryProjectKnowsWhichComputersStayAway(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	all, homes := []string{"a", "b", "home1", "home2"}, []string{"home1", "home2"}
	for _, id := range all {
		addMachine(t, pool, id)
	}
	rapid.Check(t, func(rt *rapid.T) {
		var seconds atomic.Int64
		now := func() time.Time { return time.Unix(1_800_000_000+seconds.Load(), 0) }
		refuses := map[string]*atomic.Bool{}
		for _, id := range all {
			refuses[id] = &atomic.Bool{}
		}
		var s *Service
		here, left := map[string]*far{}, map[string]time.Time{}
		starts := func() {
			s = newService(t, pool)
			s.online, s.MoveAfter = computers.NewOnlineAt(now), time.Minute
			clear(here)
			for _, id := range all {
				left[id] = now()
			}
		}
		comes := func(id string) {
			f := connect(t, s, id)
			here[id] = f
			f.answers(func(fr *pb.HostFrame) ([]byte, error) {
				if fr.Kind == tunnel.KindMirror && refuses[id].Load() {
					return nil, wire.Errf("internal", "cannot store it")
				}
				return nil, nil
			})
			if !slices.Contains(homes, id) {
				return
			}
			if _, err := f.call(tunnel.KindHello, hello(t, 12)); err != nil {
				rt.Fatalf("hello: %v", err)
			}
		}
		starts()
		for range rapid.IntRange(1, 25).Draw(rt, "steps") {
			id := rapid.SampledFrom(all).Draw(rt, "computer")
			switch rapid.SampledFrom([]string{"comes or goes", "comes or goes", "time", "time", "takes no mirror", "the broker starts again"}).Draw(rt, "what") {
			case "comes or goes":
				if here[id] == nil {
					comes(id)
					continue
				}
				here[id].goes()
				delete(here, id)
				left[id] = now()
			case "time":
				seconds.Add(int64(rapid.IntRange(1, 90).Draw(rt, "seconds")))
			case "takes no mirror":
				refuses[id].Store(!refuses[id].Load())
			case "the broker starts again":
				starts()
			}
		}
		var want []string
		for _, id := range all {
			refuses[id].Store(false)
			if here[id] == nil && now().Sub(left[id]) >= s.MoveAfter {
				want = append(want, id)
			}
		}
		s.Sync(t.Context())
		for _, id := range homes {
			if here[id] == nil {
				continue
			}
			mirrors := here[id].frames(tunnel.KindMirror)
			if len(mirrors) == 0 {
				rt.Fatalf("%s took no mirror", id)
			}
			if got := awayIn(rt, mirrors[len(mirrors)-1]); !slices.Equal(got, want) {
				rt.Fatalf("%s was told that %v stay away, want %v", id, got, want)
			}
		}
	})
}

func awayIn(t *rapid.T, mirror *pb.HostFrame) (out []string) {
	var m structpb.Struct
	if err := proto.Unmarshal(mirror.Body, &m); err != nil {
		t.Fatalf("mirror: %v", err)
	}
	for _, v := range m.Fields["away"].GetListValue().GetValues() {
		out = append(out, v.GetStringValue())
	}
	return out
}
