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

func watching(t *testing.T, p *pki, m *fakeMedia) (*Remote, chan media.Still) {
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
	return r, stills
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

func TestMediaLinkUsesTheMachineCertificate(t *testing.T) {
	p := newPKI(t)
	m := newFakeMedia(t, p)
	watching(t, p, m)
	if f := waitFor(t, m.video, "video"); !f.Keyframe() {
		t.Fatalf("the first frame the media process got is not a keyframe: %+v", f)
	}
	waitFor(t, m.audio, "sound")
	m.mu.Lock()
	defer m.mu.Unlock()
	if !bytes.Equal(m.peer.Raw, p.machine.Certificate[0]) {
		t.Fatal("the link did not present the machine certificate")
	}
	kinds := map[media.StreamKind]string{}
	for _, h := range m.hellos {
		kinds[h.Stream] = h.Session
	}
	if len(kinds) != 3 || kinds[media.StreamControl] != "rs_1" || kinds[media.StreamVideo] != "rs_1" || kinds[media.StreamAudio] != "rs_1" {
		t.Fatalf("hellos %+v", m.hellos)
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

func TestUnwatchClosesTheLinkAndStillsGoOn(t *testing.T) {
	p := newPKI(t)
	m := newFakeMedia(t, p)
	r, stills := watching(t, p, m)
	waitFor(t, m.video, "video")
	r.Unwatch()
	waitFor(t, m.closed, "the link closing")
	for len(stills) > 0 {
		<-stills
	}
	waitFor(t, stills, "a still after the watch ended")
}

func TestAHelperThatExitsIsStartedAgainAndTheVideoGoesOn(t *testing.T) {
	t.Setenv(fakeExitEnv, "20")
	p := newPKI(t)
	m := newFakeMedia(t, p)
	_, stills := watching(t, p, m)
	restarts := 0
	for restarts < 2 {
		f := waitFor(t, m.video, "video")
		if f.Index == 1 {
			restarts++
		}
	}
	waitFor(t, stills, "a still")
}
