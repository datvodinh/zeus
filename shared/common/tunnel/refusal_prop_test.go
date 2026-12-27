package tunnel

import (
	"context"
	"maps"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a refusal lost its reason and its numbers on the way between a computer and the broker.
// Property: whatever one end refuses with, the other end gets the same code, message, reason and counts.
func TestARefusalCrossesTheTunnelWhole(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		said := &wire.Error{
			Code:    rapid.StringMatching(`[a-z_]{1,12}`).Draw(rt, "code"),
			Message: rapid.String().Draw(rt, "message"),
			Reason:  rapid.String().Draw(rt, "reason"),
			Counts:  rapid.MapOf(rapid.String(), rapid.Int32()).Draw(rt, "counts"),
		}
		var asks, answers *Tunnel
		asks = New(func(ctx context.Context, f *pb.HostFrame) error { answers.Got(ctx, f); return nil }, nil, 0)
		answers = New(func(ctx context.Context, f *pb.HostFrame) error { asks.Got(ctx, f); return nil },
			func(context.Context, *pb.HostFrame) ([]byte, error) { return nil, said }, 0)
		defer asks.Close()
		defer answers.Close()
		_, err := asks.Call(context.Background(), &pb.HostFrame{Kind: KindControl})
		got, ok := err.(*wire.Error) //nolint:errorlint // Call returns the error itself
		if !ok || got.Code != said.Code || got.Message != said.Message || got.Reason != said.Reason || !maps.Equal(got.Counts, said.Counts) {
			rt.Fatalf("got %#v, want %#v", err, said)
		}
	})
}
