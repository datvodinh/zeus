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

// runReport captures for d, asks for a keyframe every 3 seconds, and prints the frame rate, bitrate, gaps and how
// long each keyframe took to come.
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
	var gaps, waits []time.Duration
	frames, keyframes, audio, bytes := 0, 0, 0, 0
	ask := time.NewTicker(3 * time.Second)
	defer ask.Stop()
	rd := media.NewReader(outR)
	for {
		select {
		case <-ask.C:
			if asked.IsZero() {
				asked = time.Now()
				go func() {
					_ = media.Write(inW, media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}})
				}()
			}
		default:
		}
		r, err := rd.Next()
		if err != nil {
			break
		}
		now := time.Now()
		if r.Kind == media.KindAudio {
			audio++
			continue
		}
		if first.IsZero() {
			first = now
		} else {
			gaps = append(gaps, now.Sub(last))
		}
		last = now
		frames++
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
	return nil
}
