package capture

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"example.com/app/shared/media"
)

// ending is how one run of the fork ended.
type ending int

const (
	// endExited is the fork exiting by itself, or failing to start; it is started again.
	endExited ending = iota
	// endStopped is OpVideoStop or ctx ending; the fork was stopped.
	endStopped
	// endWrite is out failing: the daemon stopped reading.
	endWrite
)

// runOnce starts the fork on a freshly reset segment and pumps its rings until it ends; the error says why.
func runOnce(
	ctx context.Context, o Options, h host, seg *Segment, w *lockedWriter, controls <-chan media.Control,
) (ending, error) {
	seg.Reset(o.Codec)
	cmd := h.command(o.Sunshine, o.args(), o.Display != "")
	cmd.Dir = filepath.Dir(o.Sunshine)
	logw := &lineLog{log: o.Log}
	cmd.Stdout, cmd.Stderr = logw, logw
	if err := cmd.Start(); err != nil {
		return endExited, fmt.Errorf("start %s: %w", o.Sunshine, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	var once sync.Once
	stop := func() { once.Do(func() { _ = cmd.Process.Kill() }) }
	defer stop()
	reap := func() {
		if err := <-exited; err != nil {
			o.Log.Debug("capture: the fork was stopped", "err", err)
		}
	}
	vid, audio, ctl := seg.Video(0), seg.Audio(), seg.Control(0)
	var werr error
	emit := func(k media.Kind) func(media.Frame) {
		return func(f media.Frame) {
			if werr == nil {
				werr = w.write(media.Record{Kind: k, Frame: f})
			}
		}
	}
	vf, af := emit(media.KindVideo), emit(media.KindAudio)
	for {
		select {
		case <-ctx.Done():
			stop()
			reap()
			return endStopped, ctx.Err()
		case err := <-exited:
			vid.Drain(vf)
			audio.Drain(af)
			return endExited, fmt.Errorf("the fork exited: %w", err)
		case c := <-controls:
			switch c.Op {
			case media.OpVideoStop:
				stop()
				reap()
				return endStopped, nil
			case media.OpKeyframe, media.OpBitrateKbps:
				ctl.Send(c)
				h.ringControl()
			case media.OpVideoStart:
			}
		default:
			h.waitOutput(wakeBound)
		}
		vid.Drain(vf)
		audio.Drain(af)
		if werr != nil {
			stop()
			reap()
			return endWrite, werr
		}
	}
}

func (o Options) args() []string {
	var a []string
	if o.Display != "" {
		a = append(a, "--capture-display", o.Display)
	}
	if o.ForceHW {
		a = append(a, "--force-hw")
	}
	return a
}
