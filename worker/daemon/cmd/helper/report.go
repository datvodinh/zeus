package main

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"example.com/app/shared/media"
	"example.com/app/worker/daemon/capture"
)

// runReport starts the video and captures for d, asks for a keyframe and moves the pointer every 3 seconds in turn, and prints the frame
// rate, bitrate, gaps, how long each keyframe took to come, and how long after each move the next frame came.
func runReport(ctx context.Context, o capture.Options, d time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	outR, outW := io.Pipe()
	inR, inW := io.Pipe()
	go func() {
		err := capture.Run(ctx, o, outW, inR)
		_ = outW.CloseWithError(err)
	}()
	go func() {
		<-ctx.Done()
		_ = inW.Close()
	}()
	start := time.Now()
	var first, last, asked time.Time
	var gaps, waits, moves []time.Duration
	var moved time.Time
	turn := 0
	send := func(r media.Record) { go func() { _ = media.Write(inW, r) }() }
	send(media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpVideoStart}})
	var stills []string
	frames, keyframes, audio, bytes := 0, 0, 0, 0
	ask := time.NewTicker(3 * time.Second)
	defer ask.Stop()
	rd := media.NewReader(outR)
	for {
		select {
		case <-ask.C:
			turn++
			switch {
			case turn%2 == 0 && moved.IsZero():
				moved = time.Now()
				x := uint16(16384 + turn*3000%32768)
				send(media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputMove, X: x, Y: x}})
			case turn%2 == 1 && asked.IsZero():
				asked = time.Now()
				send(media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}})
			}
		default:
		}
		r, err := rd.Next()
		if err != nil {
			break
		}
		now := time.Now()
		switch r.Kind {
		case media.KindAudio:
			audio++
			continue
		case media.KindStill:
			stills = append(stills, fmt.Sprintf("%dx%d %d KB", r.Still.Width, r.Still.Height, len(r.Still.JPEG)>>10))
			continue
		case media.KindVideo, media.KindControl, media.KindInput:
		}
		if first.IsZero() {
			first = now
		} else {
			gaps = append(gaps, now.Sub(last))
		}
		last = now
		frames++
		if !moved.IsZero() {
			moves = append(moves, now.Sub(moved))
			moved = time.Time{}
		}
		bytes += len(r.Frame.Payload)
		if r.Frame.Keyframe() {
			keyframes++
			if !asked.IsZero() {
				waits = append(waits, now.Sub(asked))
				asked = time.Time{}
			}
		}
	}
	if frames < 2 {
		return fmt.Errorf("the fork delivered %d frames", frames)
	}
	span := last.Sub(first).Seconds()
	slices.Sort(gaps)
	fmt.Printf("first frame %v after start\n", first.Sub(start).Round(time.Millisecond))
	fmt.Printf("%d frames, %.1f fps, %.2f Mb/s, %d keyframes, %d audio packets\n",
		frames, float64(frames-1)/span, float64(bytes*8)/span/1e6, keyframes, audio)
	fmt.Printf("frame gap p50 %v p99 %v max %v\n", gaps[len(gaps)/2], gaps[len(gaps)*99/100], gaps[len(gaps)-1])
	fmt.Printf("keyframe ask to keyframe %v\n", waits)
	fmt.Printf("pointer move to next frame %v\n", moves)
	fmt.Printf("stills %v\n", stills)
	return nil
}
