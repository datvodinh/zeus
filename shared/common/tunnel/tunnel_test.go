package tunnel

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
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

func wireErr(t *testing.T, err error) *wire.Error {
	t.Helper()
	we, ok := errors.AsType[*wire.Error](err)
	if !ok {
		t.Fatalf("error %v is not a wire.Error", err)
	}
	return we
}

func TestCallReturnsTheBodyTheOtherEndAnswered(t *testing.T) {
	t.Parallel()
	a := pair(t, nil, func(_ context.Context, f *pb.HostFrame) ([]byte, error) {
		return []byte(f.Kind + ":" + f.Stream + ":" + string(f.Body)), nil
	}, time.Second)
	got, err := a.Call(context.Background(), &pb.HostFrame{Kind: KindStreamHead, Stream: "chat", Body: []byte("x")})
	if err != nil || string(got) != "stream.head:chat:x" {
		t.Fatalf("Call = %q, %v", got, err)
	}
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

func TestCallReturnsTheOtherEndsRefusalWithItsCode(t *testing.T) {
	t.Parallel()
	a := pair(t, nil, func(_ context.Context, f *pb.HostFrame) ([]byte, error) {
		if string(f.Body) == "wire" {
			return []byte("ignored"), wire.Errf("not_found", "no project %s", "p1")
		}
		return []byte("ignored"), errors.New("disk full")
	}, time.Second)
	body, err := a.Call(context.Background(), &pb.HostFrame{Kind: KindOwns, Body: []byte("wire")})
	if we := wireErr(t, err); we.Code != "not_found" || we.Message != "no project p1" || body != nil {
		t.Fatalf("Call = %q, %+v", body, we)
	}
	body, err = a.Call(context.Background(), &pb.HostFrame{Kind: KindOwns, Body: []byte("plain")})
	if we := wireErr(t, err); we.Code != "internal" || we.Message != "disk full" || body != nil {
		t.Fatalf("Call = %q, %+v", body, we)
	}
}

func TestCallIsUnavailableWhenTheFrameCannotBeSent(t *testing.T) {
	t.Parallel()
	a := New(func(context.Context, *pb.HostFrame) error { return errors.New("socket closed") }, nil, time.Second)
	defer a.Close()
	_, err := a.Call(context.Background(), &pb.HostFrame{Kind: KindOwns})
	if we := wireErr(t, err); we.Code != "unavailable" || we.Reason != "away" {
		t.Fatalf("Call = %+v", we)
	}
}

func TestCallIsUnavailableWhenNoAnswerComesInTime(t *testing.T) {
	t.Parallel()
	a := New(func(context.Context, *pb.HostFrame) error { return nil }, nil, time.Hour)
	defer a.Close()
	_, err := a.CallFor(context.Background(), &pb.HostFrame{Kind: KindOwns}, 10*time.Millisecond)
	if we := wireErr(t, err); we.Code != "unavailable" || we.Reason != "timeout" {
		t.Fatalf("CallFor = %+v", we)
	}
}

func TestCallEndsWhenItsContextDoes(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	a := New(func(context.Context, *pb.HostFrame) error { cancel(); return nil }, nil, time.Hour)
	defer a.Close()
	if _, err := a.Call(ctx, &pb.HostFrame{Kind: KindOwns}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Call = %v, want context.Canceled", err)
	}
}

func TestAnAnswerThatComesAfterTheCallGaveUpIsDropped(t *testing.T) {
	t.Parallel()
	var sent []*pb.HostFrame
	a := New(func(_ context.Context, f *pb.HostFrame) error { sent = append(sent, f); return nil }, nil, time.Hour)
	defer a.Close()
	if _, err := a.CallFor(context.Background(), &pb.HostFrame{Kind: KindOwns}, time.Millisecond); err == nil {
		t.Fatal("the call was answered by no one")
	}
	a.Got(context.Background(), &pb.HostFrame{Kind: Reply, Id: sent[0].Id, Body: []byte("late")})
	a.Got(context.Background(), &pb.HostFrame{Kind: Reply, Id: "hf_unknown"})
	a.Got(context.Background(), &pb.HostFrame{Kind: Reply})
}

func TestSendClearsTheIdSoNothingAnswersIt(t *testing.T) {
	t.Parallel()
	var sent *pb.HostFrame
	a := New(func(_ context.Context, f *pb.HostFrame) error { sent = f; return nil }, nil, time.Second)
	defer a.Close()
	if err := a.Send(context.Background(), &pb.HostFrame{Kind: KindEmit, Id: "left over", Stream: "s"}); err != nil {
		t.Fatal(err)
	}
	if sent.Id != "" || sent.Kind != KindEmit || sent.Stream != "s" {
		t.Fatalf("sent %v", sent)
	}
	failing := New(func(context.Context, *pb.HostFrame) error { return errors.New("closed") }, nil, time.Second)
	defer failing.Close()
	if err := failing.Send(context.Background(), &pb.HostFrame{Kind: KindEmit}); err == nil {
		t.Fatal("Send hid the failure")
	}
}

func TestFramesNothingAnswersAreServedInTheOrderTheyCameAndGetNoReply(t *testing.T) {
	t.Parallel()
	const n = 500
	var mu sync.Mutex
	var got []string
	done := make(chan struct{})
	replies := 0
	b := New(func(context.Context, *pb.HostFrame) error {
		mu.Lock()
		replies++
		mu.Unlock()
		return nil
	}, func(_ context.Context, f *pb.HostFrame) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, string(f.Body))
		if len(got) == n {
			close(done)
		}
		return nil, errors.New("an error nothing hears")
	}, time.Second)
	defer b.Close()
	for i := range n {
		b.Got(context.Background(), &pb.HostFrame{Kind: KindEmit, Body: []byte(strconv.Itoa(i))})
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the frames were not all served")
	}
	mu.Lock()
	defer mu.Unlock()
	for i, s := range got {
		if s != strconv.Itoa(i) {
			t.Fatalf("frame %d was served in place %d", i, i)
		}
	}
	if replies != 0 {
		t.Fatalf("%d replies were sent to frames nothing answers", replies)
	}
}

func TestGotOnAClosedTunnelDoesNotBlockWhenItsQueueIsFull(t *testing.T) {
	t.Parallel()
	block := make(chan struct{})
	defer close(block)
	b := New(nil, func(context.Context, *pb.HostFrame) ([]byte, error) { <-block; return nil, nil }, time.Second)
	b.Close()
	b.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 5000 {
			b.Got(context.Background(), &pb.HostFrame{Kind: KindEmit})
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Got blocked on a closed tunnel")
	}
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

func TestNewWaitsFifteenSecondsWhenNoTimeoutIsGiven(t *testing.T) {
	t.Parallel()
	for _, d := range []time.Duration{0, -time.Second} {
		a := New(nil, nil, d)
		if a.timeout != 15*time.Second {
			t.Fatalf("timeout for %v is %v", d, a.timeout)
		}
		a.Close()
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
