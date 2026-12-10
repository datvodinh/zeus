package desktops

import (
	"context"
	"slices"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// coverEvery is how often an agent's desktop sends a still of its screen for the thread's cover.
const coverEvery = 30 * time.Second

// frames carries the screen while someone watches: JPEG frames over the socket (about 3 per second), and 320 px
// thumbnails once a second for lists. An agent's desktop also sends a still every 30 seconds for its thread's cover.
func (k *Desktop) frames(ctx context.Context, stop chan struct{}) {
	k.mu.Lock()
	w := k.watch
	ch := k.watchCh
	k.mu.Unlock()
	if w == nil {
		w = &pb.ScreenWatch{}
	}
	var covered, thumbed time.Time
	t := time.NewTicker(330 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case w = <-ch:
		case <-t.C:
		}
		k.mu.Lock()
		sc, run, cover := k.sc, k.run, k.cover
		k.mu.Unlock()
		if sc == nil {
			continue
		}
		if cover && time.Since(covered) >= coverEvery {
			covered = time.Now()
			if jpg, fw, fh, err := sc.Screenshot(ctx, 55, 640); err == nil {
				_, _ = k.d.link.Call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: run, Desktop: k.id, Jpeg: jpg, Width: int32(fw), Height: int32(fh), Cover: true}}})
			}
		}
		if w.Thumb && time.Since(thumbed) >= time.Second {
			thumbed = time.Now()
			if jpg, fw, fh, err := sc.Screenshot(ctx, 55, 320); err == nil {
				_, _ = k.d.link.Call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: run, Desktop: k.id, Jpeg: jpg, Width: int32(fw), Height: int32(fh), Thumb: true}}})
			}
		}
		if !w.On {
			continue
		}
		jpg, fw, fh, err := sc.Screenshot(ctx, 60, 1280)
		if err != nil {
			continue
		}
		k.frame++
		_, _ = k.d.link.Call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: run, Desktop: k.id, Jpeg: jpg, Width: int32(fw), Height: int32(fh), Frame: k.frame}}})
	}
}

// keyNames maps the apps' key bar and modifier names to the sandbox's.
var keyNames = map[string]string{"esc": "escape", "option": "alt", "cmd": "super", "pageup": "pageup", "pagedown": "pagedown"}

func keyName(k string) string {
	if v, ok := keyNames[strings.ToLower(k)]; ok {
		return v
	}
	return k
}

// Input is you driving the real screen: take over, hand back, or an input event. An agent's desktop is only watched,
// so a person's input to one is dropped.
func (k *Desktop) Input(in *pb.ScreenInput) {
	if k.kind != "host" {
		k.d.log.Warn("dropped a person's input to an agent's desktop", "desktop", k.id, "action", in.Action)
		return
	}
	switch in.Action {
	case "take_over", "hand_back":
		k.mu.Lock()
		k.driving = in.Action == "take_over"
		k.used = time.Now()
		k.mu.Unlock()
		return
	case "release":
		k.Release("")
		return
	}
	ctx := context.Background()
	sc, err := k.Client(ctx)
	if err != nil {
		return
	}
	btn := in.Button
	if btn == "" {
		btn = "left"
	}
	var mods []string
	for _, m := range in.Mods {
		mods = append(mods, keyName(m))
	}
	held := func(key string) string { return strings.Join(append(slices.Clone(mods), keyName(key)), "+") }
	switch in.Action {
	case "click":
		_ = sc.Call(ctx, "click", map[string]any{"x": in.X, "y": in.Y, "button": btn}, nil)
	case "double":
		_ = sc.Call(ctx, "click", map[string]any{"x": in.X, "y": in.Y, "button": "double"}, nil)
	case "move":
		_ = sc.Call(ctx, "move", map[string]any{"x": in.X, "y": in.Y}, nil)
	case "drag":
		_ = sc.Call(ctx, "drag", map[string]any{"x": in.X, "y": in.Y, "to_x": in.ToX, "to_y": in.ToY, "button": btn}, nil)
	case "type":
		_ = sc.Call(ctx, "type", map[string]any{"text": in.Text}, nil)
	case "paste":
		_ = sc.Call(ctx, "paste", map[string]any{"text": in.Text}, nil)
	case "key":
		_ = sc.Call(ctx, "key", map[string]any{"keys": held(in.Text)}, nil)
	case "scroll":
		_ = sc.Call(ctx, "scroll", map[string]any{"x": in.X, "y": in.Y, "dy": in.Dy}, nil)
	}
}
