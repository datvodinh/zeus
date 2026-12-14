package capture

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"example.com/app/shared/media"
	"example.com/app/worker/daemon/capture/input"
)

// ErrUnsupported is returned on a platform the remote desktop does not cover.
var ErrUnsupported = errors.New("capture: no remote desktop on this platform")

// Options say which fork to start and how.
type Options struct {
	Sunshine string
	// Display is the fork's name for one display (a CGDirectDisplayID on macOS, \\.\DISPLAYn on Windows); empty
	// captures the first.
	Display string
	Codec   Codec
	ForceHW bool
	// MinBackoff and MaxBackoff bound the wait before the fork is started again; a locked Windows desktop makes it
	// exit every few seconds until the person signs back in.
	MinBackoff, MaxBackoff time.Duration
	Log                    *slog.Logger
}

const (
	inputQueue = 256
	wakeBound  = 50 * time.Millisecond
	steadyRun  = time.Minute
	defaultMin = time.Second
	defaultMax = 30 * time.Second
)

// host is a platform's segment and wakes, created once and handed to every start of the fork.
type host interface {
	memory() []byte
	waitOutput(d time.Duration)
	ringControl()
	command(bin string, args []string, display bool) *exec.Cmd
	close()
}

// Run captures until ctx ends or in closes: frame records go to out, control records come from in.
func Run(ctx context.Context, o Options, out io.Writer, in io.Reader) error {
	o = o.withDefaults()
	h, err := newHost()
	if err != nil {
		return err
	}
	defer h.close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	controls := make(chan media.Control, ringSlots)
	inputs := make(chan media.Input, inputQueue)
	go readControls(in, controls, inputs, cancel)
	go applyInput(o, inputs)
	seg := NewSegment(h.memory())
	backoff := o.MinBackoff
	for ctx.Err() == nil {
		started := time.Now()
		err := runOnce(ctx, o, h, seg, out, controls)
		if ctx.Err() != nil {
			return nil
		}
		if we, ok := errors.AsType[writeError](err); ok {
			return we.err
		}
		if time.Since(started) > steadyRun {
			backoff = o.MinBackoff
		}
		o.Log.Warn("capture: the fork stopped; starting it again", "err", err, "after", backoff)
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, o.MaxBackoff)
	}
	return nil
}

func (o Options) withDefaults() Options {
	if o.MinBackoff <= 0 {
		o.MinBackoff = defaultMin
	}
	if o.MaxBackoff < o.MinBackoff {
		o.MaxBackoff = max(defaultMax, o.MinBackoff)
	}
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	return o
}

type writeError struct{ err error }

func (e writeError) Error() string { return e.err.Error() }

func readControls(in io.Reader, out chan<- media.Control, inputs chan<- media.Input, done func()) {
	defer done()
	defer close(inputs)
	rd := media.NewReader(in)
	for {
		r, err := rd.Next()
		if err != nil {
			return
		}
		switch r.Kind {
		case media.KindControl:
			out <- r.Control
		case media.KindInput:
			inputs <- r.Input
		case media.KindVideo, media.KindAudio:
		}
	}
}

// applyInput puts input onto the display until the daemon closes the stream, then lets go of whatever is held. If
// input cannot be opened it is dropped; a missing Accessibility grant is only logged, since macOS drops the events.
func applyInput(o Options, inputs <-chan media.Input) {
	j, err := input.New(o.Display, o.Log)
	if err != nil {
		o.Log.Warn("capture: no input on this display", "err", err)
		for range inputs {
		}
		return
	}
	defer j.ReleaseAll()
	for in := range inputs {
		j.Apply(in)
	}
}

// runOnce starts the fork on a freshly reset segment and pumps its rings until it exits.
func runOnce(ctx context.Context, o Options, h host, seg *Segment, out io.Writer, controls <-chan media.Control) error {
	seg.Reset(o.Codec)
	cmd := h.command(o.Sunshine, o.args(), o.Display != "")
	cmd.Dir = filepath.Dir(o.Sunshine)
	logw := &lineLog{log: o.Log}
	cmd.Stdout, cmd.Stderr = logw, logw
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", o.Sunshine, err)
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
	video, audio, ctl := seg.Video(0), seg.Audio(), seg.Control(0)
	var werr error
	emit := func(k media.Kind) func(media.Frame) {
		return func(f media.Frame) {
			if werr == nil {
				werr = media.Write(out, media.Record{Kind: k, Frame: f})
			}
		}
	}
	vf, af := emit(media.KindVideo), emit(media.KindAudio)
	for {
		select {
		case <-ctx.Done():
			stop()
			reap()
			return ctx.Err()
		case err := <-exited:
			video.Drain(vf)
			audio.Drain(af)
			return fmt.Errorf("the fork exited: %w", err)
		case c := <-controls:
			ctl.Send(c)
			h.ringControl()
		default:
			h.waitOutput(wakeBound)
		}
		video.Drain(vf)
		audio.Drain(af)
		if werr != nil {
			stop()
			reap()
			return writeError{werr}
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
