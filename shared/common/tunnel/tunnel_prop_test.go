package tunnel

import (
	"context"
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a call waiting on a connection that ended waited out its whole timeout, and the broker's mirror, which it held
// up, reached no other computer meanwhile.
// Property: however many calls wait when a tunnel closes, and whenever it closes, each ends then: with its answer when
// that came, and as away when it did not.
func TestNoCallOutlivesItsTunnel(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		answered := rapid.SliceOfN(rapid.Bool(), 1, 8).Draw(rt, "answered")
		delay := time.Duration(rapid.IntRange(0, 3).Draw(rt, "delay ms")) * time.Millisecond
		var a *Tunnel
		a = New(func(ctx context.Context, f *pb.HostFrame) error {
			if string(f.Body) == "yes" {
				a.Got(ctx, &pb.HostFrame{Kind: Reply, Id: f.Id, Body: f.Body})
			}
			return nil
		}, nil, time.Minute)
		type end struct {
			yes bool
			err error
		}
		ends := make(chan end, len(answered))
		for _, yes := range answered {
			body := []byte("no")
			if yes {
				body = []byte("yes")
			}
			go func() {
				_, err := a.Call(context.Background(), &pb.HostFrame{Kind: KindOwns, Body: body})
				ends <- end{yes, err}
			}()
		}
		time.Sleep(delay)
		a.Close()
		for range answered {
			select {
			case e := <-ends:
				we, _ := errors.AsType[*wire.Error](e.err)
				if away := we != nil && we.Reason == "away"; away == e.yes {
					rt.Fatalf("answered %v, ended with %v", e.yes, e.err)
				}
			case <-time.After(10 * time.Second):
				rt.Fatalf("a call still waits on a closed tunnel")
			}
		}
	})
}
