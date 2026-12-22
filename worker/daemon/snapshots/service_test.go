package snapshots

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/media"
)

type rig struct {
	mu      sync.Mutex
	reading Reading
	readErr error
	why     string
	takeErr error
	sent    atomic.Int32
	reports []string
}

func (r *rig) service() *Service {
	return New(Config{
		Rules: Rules{Every: 20 * time.Millisecond, ActiveWithin: time.Minute}, Poll: 5 * time.Millisecond,
		Can: func() string { r.mu.Lock(); defer r.mu.Unlock(); return r.why },
		Read: func() (Reading, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.reading, r.readErr
		},
		Take: func() (media.Still, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			return media.Still{Width: 1, Height: 1, JPEG: []byte{1}}, r.takeErr
		},
		Send: func(context.Context, media.Still) { r.sent.Add(1) },
		Report: func(_ context.Context, state, reason string) {
			r.mu.Lock()
			r.reports = append(r.reports, state+"/"+reason)
			r.mu.Unlock()
		},
	})
}

func (r *rig) set(f func()) { r.mu.Lock(); f(); r.mu.Unlock() }

func (r *rig) said() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.reports...)
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}

func TestPicturesComeOnlyFromAUsedUnlockedScreen(t *testing.T) {
	t.Parallel()
	r := &rig{reading: Reading{SinceInput: time.Hour}}
	s := r.service()
	s.On()
	t.Cleanup(s.Off)
	time.Sleep(100 * time.Millisecond)
	if r.sent.Load() != 0 {
		t.Fatal("an idle computer sent a picture")
	}
	r.set(func() { r.reading = Reading{Locked: true} })
	time.Sleep(100 * time.Millisecond)
	if r.sent.Load() != 0 {
		t.Fatal("a locked computer sent a picture")
	}
	r.set(func() { r.readErr = errors.New("cannot tell"); r.reading = Reading{} })
	time.Sleep(100 * time.Millisecond)
	if r.sent.Load() != 0 {
		t.Fatal("a computer that cannot tell sent a picture")
	}
	r.set(func() { r.readErr = nil })
	waitFor(t, "a picture once the screen is in use", func() bool { return r.sent.Load() >= 2 })
}

func TestOffStopsAtOnce(t *testing.T) {
	t.Parallel()
	r := &rig{}
	s := r.service()
	s.On()
	waitFor(t, "a picture", func() bool { return r.sent.Load() >= 1 })
	s.Off()
	time.Sleep(20 * time.Millisecond)
	n := r.sent.Load()
	time.Sleep(150 * time.Millisecond)
	if r.sent.Load() != n {
		t.Fatal("pictures kept coming after off")
	}
	s.On()
	waitFor(t, "pictures again after on", func() bool { return r.sent.Load() > n })
	s.Off()
}

func TestAPictureWaitingForTheBrokerEndsWithOff(t *testing.T) {
	t.Parallel()
	r := &rig{}
	s := r.service()
	waiting, ended := make(chan struct{}), make(chan struct{})
	s.cfg.Send = func(ctx context.Context, _ media.Still) {
		close(waiting)
		<-ctx.Done()
		close(ended)
	}
	s.On()
	<-waiting
	s.Off()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("a picture still waits to be sent after off")
	}
}

func TestAComputerThatCannotSaysWhy(t *testing.T) {
	t.Parallel()
	r := &rig{why: "display"}
	s := r.service()
	s.On()
	t.Cleanup(s.Off)
	waitFor(t, "unavailable with the reason", func() bool { return len(r.said()) > 0 && r.said()[len(r.said())-1] == "unavailable/display" })
	if r.sent.Load() != 0 {
		t.Fatal("a computer with no display sent a picture")
	}
	r.set(func() { r.why = "" })
	waitFor(t, "on once it can", func() bool { return r.said()[len(r.said())-1] == "on/" && r.sent.Load() > 0 })
}

func TestOnAgainSaysWhereItStands(t *testing.T) {
	t.Parallel()
	r := &rig{reading: Reading{SinceInput: time.Hour}}
	s := r.service()
	s.On()
	t.Cleanup(s.Off)
	waitFor(t, "the first report", func() bool { return len(r.said()) == 1 })
	s.On()
	waitFor(t, "the same word again", func() bool { return len(r.said()) == 2 && r.said()[1] == "on/" })
}
