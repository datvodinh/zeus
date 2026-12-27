package remote

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/media"
)

func waitFor[T any](t *testing.T, c <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(10 * time.Second):
		t.Fatalf("no %s in 10 s", what)
	}
	var zero T
	return zero
}

func watching(t *testing.T, p *pki, m *fakeMedia) chan media.Still {
	t.Helper()
	t.Setenv(fakeEnv, "1")
	stills := make(chan media.Still, 16)
	r := New(testConfig(t, p, func(s media.Still) { stills <- s }))
	r.On()
	t.Cleanup(r.Off)
	waitFor(t, stills, "still")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := r.Watch(ctx, Session{ID: "rs_1", Addr: m.addr()}); err != nil {
		t.Fatal(err)
	}
	return stills
}

func TestStillsComeWhileOnWithNobodyWatching(t *testing.T) {
	t.Setenv(fakeEnv, "1")
	stills := make(chan media.Still, 16)
	r := New(testConfig(t, newPKI(t), func(s media.Still) { stills <- s }))
	if err := r.Watch(t.Context(), Session{ID: "rs_1", Addr: "127.0.0.1:1"}); !errors.Is(err, ErrOff) {
		t.Fatalf("watch while off: %v", err)
	}
	r.On()
	defer r.Off()
	if s := waitFor(t, stills, "still"); s.Width != 2 || !bytes.Equal(s.JPEG, []byte{0xFF, 0xD8}) {
		t.Fatalf("still %+v", s)
	}
}

func TestWatchRefusesAMediaProcessOfAnotherWorkspace(t *testing.T) {
	t.Setenv(fakeEnv, "1")
	m := newFakeMedia(t, newPKI(t))
	r := New(testConfig(t, newPKI(t), nil))
	r.On()
	defer r.Off()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := r.Watch(ctx, Session{ID: "rs_1", Addr: m.addr()}); err == nil {
		t.Fatal("linked to a media process the workspace's CA did not sign")
	}
}

func TestControlAndInputReachTheHelper(t *testing.T) {
	p := newPKI(t)
	m := newFakeMedia(t, p)
	inputs := filepath.Join(t.TempDir(), "inputs")
	t.Setenv(fakeInputEnv, inputs)
	watching(t, p, m)
	ctl := waitFor(t, m.ctl, "control stream")
	waitFor(t, m.video, "video")
	for range 10 {
		waitFor(t, m.video, "video")
	}
	if err := media.Write(ctl, media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}}); err != nil {
		t.Fatal(err)
	}
	if err := media.Write(ctl, media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputMove, X: 4242}}); err != nil {
		t.Fatal(err)
	}
	f := waitFor(t, m.video, "video")
	for !f.Keyframe() {
		f = waitFor(t, m.video, "keyframe")
	}
	if f.Index%30 == 0 {
		t.Fatalf("frame %d is the helper's own keyframe: the ask never reached it", f.Index)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		b, _ := os.ReadFile(inputs)
		if strings.Contains(string(b), "4242") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the helper got inputs %q", b)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWhatTheDriverHeldIsLetGoWhenTheMediaProcessEndsTheSession(t *testing.T) {
	p := newPKI(t)
	m := newFakeMedia(t, p)
	inputs := filepath.Join(t.TempDir(), "inputs")
	t.Setenv(fakeInputEnv, inputs)
	watching(t, p, m)
	waitFor(t, m.video, "video")
	m.end()
	deadline := time.Now().Add(5 * time.Second)
	for {
		b, _ := os.ReadFile(inputs)
		if strings.Contains(string(b), "release") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the helper got inputs %q", b)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestAHelperThatExitsIsStartedAgainAndTheVideoGoesOn(t *testing.T) {
	t.Setenv(fakeExitEnv, "20")
	p := newPKI(t)
	m := newFakeMedia(t, p)
	stills := watching(t, p, m)
	restarts := 0
	for restarts < 2 {
		f := waitFor(t, m.video, "video")
		if f.Index == 1 {
			restarts++
		}
	}
	waitFor(t, stills, "a still")
}

// frameIn waits for video in codec, which the fake helper writes in each frame.
func frameIn(t *testing.T, m *fakeMedia, codec string) {
	t.Helper()
	for {
		if f := waitFor(t, m.video, codec+" video"); string(f.Payload) == codec {
			return
		}
	}
}

func TestAWatchInAnotherCodecStartsTheHelperInIt(t *testing.T) {
	stopped := filepath.Join(t.TempDir(), "stopped")
	t.Setenv(fakeEnv, "1")
	t.Setenv(fakeStoppedEnv, stopped)
	p := newPKI(t)
	first, second := newFakeMedia(t, p), newFakeMedia(t, p)
	r := New(testConfig(t, p, nil))
	r.On()
	t.Cleanup(r.Off)
	if err := r.Watch(t.Context(), Session{ID: "rs_1", Addr: first.addr()}); err != nil {
		t.Fatal(err)
	}
	frameIn(t, first, "h264")
	if err := r.Watch(t.Context(), Session{ID: "rs_2", Addr: second.addr(), Codec: "hevc"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, first.closed, "end of the first link")
	if f := waitFor(t, second.video, "video"); string(f.Payload) != "hevc" || !f.Keyframe() {
		t.Fatalf("the second session began with %q, keyframe %v", f.Payload, f.Keyframe())
	}
	if _, err := os.Stat(stopped); err != nil {
		t.Fatalf("the helper before it was killed, not told to stop: %v", err)
	}
	// The broker's end of the first session can arrive after the second one began.
	r.Leave("rs_1")
	for len(second.video) > 0 {
		<-second.video
	}
	for range 20 {
		frameIn(t, second, "hevc")
	}
	r.Leave("rs_2")
	waitFor(t, second.closed, "end of the second link")
}
