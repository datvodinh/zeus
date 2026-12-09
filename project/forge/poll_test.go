package forge

import (
	"context"
	"testing"
	"time"
)

func TestSetPaceIgnoresAPaceThatIsNotPositive(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	for _, p := range [][2]time.Duration{{0, time.Minute}, {time.Minute, 0}, {-time.Second, time.Minute}, {time.Minute, -time.Second}} {
		s.SetPace(p[0], p[1])
		if s.pace != nil {
			t.Fatalf("SetPace(%v, %v) was kept: %+v", p[0], p[1], s.pace)
		}
	}
	s.SetPace(time.Minute, 10*time.Minute)
	if s.pace == nil || s.pace.watched != time.Minute || s.pace.idle != 10*time.Minute {
		t.Fatalf("pace = %+v", s.pace)
	}
	s.SetPace(0, 0)
	if s.pace.watched != time.Minute {
		t.Errorf("a bad pace replaced a good one: %+v", s.pace)
	}
}

func TestPollStopsWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		s.Poll(ctx, time.Hour, time.Hour)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Poll kept running after its context ended")
	}
}
