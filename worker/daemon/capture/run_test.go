//go:build darwin || windows

package capture

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"example.com/app/shared/media"
)

func fakeStill(string) (media.Still, error) {
	return media.Still{Width: 2, Height: 1, JPEG: []byte{0xFF, 0xD8, 0xFF, 0xD9}}, nil
}

type harness struct {
	t    *testing.T
	recs chan media.Record
	in   *io.PipeWriter
	done chan error
}

func start(t *testing.T, o Options) *harness {
	t.Helper()
	t.Setenv(fakeEnv, "1")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	o.Sunshine, o.Display, o.MinBackoff, o.Still = self, "1", 10*time.Millisecond, fakeStill
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	outR, outW := io.Pipe()
	inR, inW := io.Pipe()
	h := &harness{t: t, recs: make(chan media.Record, 1024), in: inW, done: make(chan error, 1)}
	go func() {
		h.done <- Run(ctx, o, outW, inR)
		_ = outW.Close()
	}()
	go func() {
		defer close(h.recs)
		rd := media.NewReader(outR)
		for {
			r, err := rd.Next()
			if err != nil {
				return
			}
			r.Frame.Payload = append([]byte(nil), r.Frame.Payload...)
			h.recs <- r
		}
	}()
	return h
}

func (h *harness) control(op media.Op) {
	h.t.Helper()
	if err := media.Write(h.in, media.Record{Kind: media.KindControl, Control: media.Control{Op: op}}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) next() media.Record {
	h.t.Helper()
	select {
	case r, ok := <-h.recs:
		if !ok {
			h.t.Fatal("Run stopped writing")
		}
		return r
	case <-time.After(10 * time.Second):
		h.t.Fatal("no record in 10 s")
	}
	return media.Record{}
}

// quiet drains for d and reports whether anything came in the d after that.
func (h *harness) quiet(d time.Duration) bool {
	settle := time.After(d)
	for {
		select {
		case <-h.recs:
		case <-settle:
			select {
			case <-h.recs:
				return false
			case <-time.After(d):
				return true
			}
		}
	}
}

func (h *harness) close() {
	h.t.Helper()
	_ = h.in.Close()
	if err := <-h.done; err != nil {
		h.t.Fatalf("Run: %v", err)
	}
}

func TestStillsComeWithoutVideo(t *testing.T) {
	h := start(t, Options{StillEvery: 20 * time.Millisecond})
	for range 3 {
		if r := h.next(); r.Kind != media.KindStill || r.Still.Width != 2 {
			t.Fatalf("got %+v before any video was asked for", r)
		}
	}
	h.close()
}

// TestRunCapturesAndRestarts starts this test binary as the fork: the segment and both wakes cross into another
// process, a keyframe ask comes back as a keyframe, audio flows, and a fork that exits is started again.
func TestRunCapturesAndRestarts(t *testing.T) {
	h := start(t, Options{Codec: CodecHEVC, StillEvery: time.Hour})
	if r := h.next(); r.Kind != media.KindStill {
		t.Fatalf("first record %+v, want the still taken at start", r)
	}
	h.control(media.OpVideoStart)
	starts, audio, asked, answered := 0, 0, false, false
	for starts < 2 || !answered {
		r := h.next()
		switch {
		case r.Kind == media.KindAudio:
			audio++
		case r.Frame.Index == 1:
			starts++
			if string(r.Frame.Payload) != "idr" {
				t.Fatalf("first frame %q", r.Frame.Payload)
			}
		case r.Frame.Index == 3 && !asked:
			if string(r.Frame.Payload) != "codec 1" {
				t.Fatalf("the fork saw %q, want codec 1", r.Frame.Payload)
			}
			asked = true
			h.control(media.OpKeyframe)
		case asked && r.Frame.Keyframe():
			answered = true
		}
	}
	if audio == 0 {
		t.Fatal("no audio packets")
	}
	h.close()
}

func TestVideoStopsAndStartsAgain(t *testing.T) {
	h := start(t, Options{StillEvery: time.Hour})
	h.next()
	for round := range 2 {
		h.control(media.OpVideoStart)
		for video := false; !video; {
			video = h.next().Kind == media.KindVideo
		}
		h.control(media.OpVideoStop)
		h.control(media.OpKeyframe)
		if !h.quiet(300 * time.Millisecond) {
			t.Fatalf("round %d: records still came after the stop", round)
		}
	}
	h.close()
}

func TestRunEndsWhenTheDaemonStopsReading(t *testing.T) {
	t.Parallel()
	outR, outW := io.Pipe()
	_ = outR.Close()
	inR, inW := io.Pipe()
	defer func() { _ = inW.Close() }()
	o := Options{Sunshine: "/nonexistent", Still: fakeStill, StillEvery: 10 * time.Millisecond}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := Run(ctx, o, outW, inR); !errors.Is(err, errWrite) {
		t.Fatalf("Run: %v, want errWrite", err)
	}
}
