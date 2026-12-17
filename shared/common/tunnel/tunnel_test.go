package tunnel

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

type serveFunc = func(ctx context.Context, f *pb.HostFrame) ([]byte, error)

// pair wires two ends to each other, what one sends the other gets, and returns the first.
func pair(t *testing.T, serveA, serveB serveFunc, timeout time.Duration) *Tunnel {
	t.Helper()
	var a, b *Tunnel
	a = New(func(ctx context.Context, f *pb.HostFrame) error { b.Got(ctx, f); return nil }, serveA, timeout)
	b = New(func(ctx context.Context, f *pb.HostFrame) error { a.Got(ctx, f); return nil }, serveB, timeout)
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	return a
}

func TestManyCallsAtOnceEachGetTheirOwnAnswer(t *testing.T) {
	t.Parallel()
	a := pair(t, nil, func(_ context.Context, f *pb.HostFrame) ([]byte, error) { return f.Body, nil }, 5*time.Second)
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			want := strconv.Itoa(i)
			got, err := a.Call(context.Background(), &pb.HostFrame{Kind: KindOwns, Body: []byte(want)})
			if err != nil || string(got) != want {
				t.Errorf("call %s got %q, %v", want, got, err)
			}
		})
	}
	wg.Wait()
}

func TestGotGivesUpAFullQueueWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	block := make(chan struct{})
	defer close(block)
	b := New(nil, func(context.Context, *pb.HostFrame) ([]byte, error) { <-block; return nil, nil }, time.Second)
	defer b.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 5000 {
			b.Got(ctx, &pb.HostFrame{Kind: KindEmit})
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Got blocked after its context ended")
	}
}

func TestTablesNameATableForEveryKindOwnsAsksAbout(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"project", "thread", "run", "wake", "approval", "question", "schedule"} {
		if Tables[kind] != kind+"s" {
			t.Errorf("Tables[%s] = %q", kind, Tables[kind])
		}
	}
	if len(Tables) != 7 {
		t.Fatalf("Tables has %d kinds", len(Tables))
	}
}
