//go:build darwin || windows

package capture

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	"example.com/app/shared/media"
)

// TestRunCapturesAndRestarts starts this test binary as the fork: the segment and both wakes cross into another
// process, a keyframe ask comes back as a keyframe, audio flows, and a fork that exits is started again.
func TestRunCapturesAndRestarts(t *testing.T) {
	t.Setenv(fakeEnv, "1")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	outR, outW := io.Pipe()
	inR, inW := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Options{Sunshine: self, Display: "1", Codec: CodecHEVC, MinBackoff: 10 * time.Millisecond}, outW, inR)
		_ = outW.Close()
	}()
	rd := media.NewReader(outR)
	starts, audio, asked, answered := 0, 0, false, false
	for starts < 2 || !answered {
		r, err := rd.Next()
		if err != nil {
			t.Fatalf("after %d starts, %d audio packets: %v", starts, audio, err)
		}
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
			if err := media.Write(inW, media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}}); err != nil {
				t.Fatal(err)
			}
		case asked && r.Frame.Keyframe():
			answered = true
		}
	}
	if audio == 0 {
		t.Fatal("no audio packets")
	}
	_ = inW.Close()
	go func() { _, _ = io.Copy(io.Discard, outR) }()
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestRunStopsWhenTheForkCannotStart(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	err := Run(ctx, Options{Sunshine: "/nonexistent/sunshine", MinBackoff: 10 * time.Millisecond}, io.Discard, blockingReader{ctx})
	if err != nil {
		t.Fatalf("Run kept retrying and should end with ctx: %v", err)
	}
}

type blockingReader struct{ ctx context.Context }

func (b blockingReader) Read([]byte) (int, error) {
	<-b.ctx.Done()
	return 0, io.EOF
}
