// Command capture stands in for the remote desktop's capture helper: it writes a still record at start and every
// 200 ms, and while the daemon has the video on, a video frame every 50 ms, the first a keyframe and another on each
// ask. It ends when the daemon closes its stdin.
package main

import (
	"bufio"
	"os"
	"sync"
	"time"

	"example.com/app/shared/media"
)

func main() {
	out := bufio.NewWriter(os.Stdout)
	var mu sync.Mutex
	write := func(r media.Record) {
		mu.Lock()
		defer mu.Unlock()
		_ = media.Write(out, r)
		_ = out.Flush()
	}
	still := func() {
		write(media.Record{Kind: media.KindStill, Still: media.Still{Width: 4, Height: 3, JPEG: []byte{0xFF, 0xD8, 0xFF, 0xD9}}})
	}
	still()
	go func() {
		for range time.Tick(200 * time.Millisecond) {
			still()
		}
	}()
	var state sync.Mutex
	on, key := false, false
	go func() {
		var index uint64
		for range time.Tick(50 * time.Millisecond) {
			state.Lock()
			send, k := on, key
			key = false
			state.Unlock()
			if !send {
				continue
			}
			index++
			f := media.Frame{Index: index, Duration: 4500, Payload: []byte{0, 0, 0, 1, 0x65, 0x88}}
			if k {
				f.Flags = media.FlagKeyframe
			}
			write(media.Record{Kind: media.KindVideo, Frame: f})
		}
	}()
	rd := media.NewReader(os.Stdin)
	for {
		r, err := rd.Next()
		if err != nil {
			return
		}
		if r.Kind != media.KindControl {
			continue
		}
		state.Lock()
		switch r.Control.Op {
		case media.OpVideoStart:
			on, key = true, true
		case media.OpVideoStop:
			on = false
		case media.OpKeyframe:
			key = true
		case media.OpBitrateKbps:
		}
		state.Unlock()
	}
}
