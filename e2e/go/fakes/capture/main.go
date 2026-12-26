// Command capture stands in for the capture helper on its stdin and stdout: a still of a 160x96 screen, H.264 frames
// of one color (green while a mouse button is held, else blue) while video runs, no sound, and every input it is
// sent as a line of $FAKE_STATE/remote-inputs.
package main

import (
	"bufio"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sync"
	"time"

	"example.com/app/shared/media"
)

var (
	idle = color.YCbCr{Y: 80, Cb: 200, Cr: 100}
	held = color.YCbCr{Y: 150, Cb: 60, Cr: 50}
)

// screen is what the stand-in computer shows and whether it is asked for video.
type screen struct {
	mu    sync.Mutex
	on    bool
	color color.YCbCr
}

func (s *screen) now() (bool, color.YCbCr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.on, s.color
}

func (s *screen) control(op media.Op) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch op {
	case media.OpVideoStart:
		s.on = true
	case media.OpVideoStop:
		s.on = false
	case media.OpKeyframe, media.OpBitrateKbps:
	}
}

func (s *screen) input(op media.InputOp) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch op {
	case media.InputButtonDown:
		s.color = held
	case media.InputButtonUp, media.InputReleaseAll:
		s.color = idle
	case media.InputMove, media.InputKeyDown, media.InputKeyUp, media.InputWheel, media.InputText:
	}
}

func main() {
	out := bufio.NewWriter(os.Stdout)
	var mu sync.Mutex
	write := func(r media.Record) {
		mu.Lock()
		defer mu.Unlock()
		_ = media.Write(out, r)
		_ = out.Flush()
	}
	s := &screen{color: idle}
	still := func() {
		_, c := s.now()
		write(media.Record{Kind: media.KindStill, Still: media.Still{Width: width, Height: height, JPEG: stillOf(c)}})
	}
	still()
	go func() {
		for range time.Tick(200 * time.Millisecond) {
			still()
		}
	}()
	go func() {
		index := uint32(0)
		for range time.Tick(50 * time.Millisecond) {
			on, c := s.now()
			if !on {
				continue
			}
			index++
			write(media.Record{Kind: media.KindVideo, Frame: media.Frame{
				Index: uint64(index), Duration: 4500, Flags: media.FlagKeyframe, Payload: keyframe(c, index),
			}})
		}
	}()
	rd := media.NewReader(os.Stdin)
	for {
		r, err := rd.Next()
		if err != nil {
			return
		}
		switch r.Kind {
		case media.KindControl:
			s.control(r.Control.Op)
		case media.KindInput:
			s.input(r.Input.Op)
			note(r.Input)
		case media.KindVideo, media.KindAudio, media.KindStill:
		}
	}
}

func note(in media.Input) {
	dir := os.Getenv("FAKE_STATE")
	if dir == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "remote-inputs"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	switch in.Op {
	case media.InputMove:
		_, _ = fmt.Fprintf(f, "move %d %d\n", in.X, in.Y)
	case media.InputButtonDown:
		_, _ = fmt.Fprintf(f, "button down %d\n", in.Button)
	case media.InputButtonUp:
		_, _ = fmt.Fprintf(f, "button up %d\n", in.Button)
	case media.InputKeyDown:
		_, _ = fmt.Fprintf(f, "key down %d\n", in.Key)
	case media.InputKeyUp:
		_, _ = fmt.Fprintf(f, "key up %d\n", in.Key)
	case media.InputWheel:
		_, _ = fmt.Fprintf(f, "wheel %d %d\n", in.DX, in.DY)
	case media.InputText:
		_, _ = fmt.Fprintf(f, "text %s\n", in.Text)
	case media.InputReleaseAll:
		_, _ = fmt.Fprintln(f, "release all")
	}
}
