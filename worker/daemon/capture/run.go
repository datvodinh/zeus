package capture

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"sync"
	"time"

	"example.com/app/shared/media"
	"example.com/app/worker/daemon/capture/input"
	"example.com/app/worker/daemon/capture/still"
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
	// StillEvery is how often a still is taken, the first at start; Still takes it (still.Take unless a test says).
	StillEvery time.Duration
	Still      func(display string) (media.Still, error)
	Log        *slog.Logger
}

const (
	inputQueue   = 256
	wakeBound    = 50 * time.Millisecond
	steadyRun    = time.Minute
	defaultMin   = time.Second
	defaultMax   = 30 * time.Second
	defaultStill = 30 * time.Second
)

// host is a platform's segment and wakes, created once and handed to every start of the fork.
type host interface {
	memory() []byte
	waitOutput(d time.Duration)
	ringControl()
	command(bin string, args []string, display bool) *exec.Cmd
	close()
}

// Run serves the remote desktop until ctx ends or in closes: stills from the start, and video from OpVideoStart to
// OpVideoStop. Records go to out; control and input records come from in.
func Run(ctx context.Context, o Options, out io.Writer, in io.Reader) error {
	o = o.withDefaults()
	h, err := newHost()
	if err != nil {
		return err
	}
	defer h.close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	w := &lockedWriter{w: out}
	controls := make(chan media.Control, ringSlots)
	inputs := make(chan media.Input, inputQueue)
	go readControls(in, controls, inputs, cancel)
	applied := make(chan struct{})
	go func() {
		defer close(applied)
		applyInput(o, inputs)
	}()
	// What is held is let go before the process ends; the wait has an end for a daemon that keeps its side open.
	defer func() {
		select {
		case <-applied:
		case <-time.After(releaseWait):
		}
	}()
	go takeStills(ctx, o, w, cancel)
	seg := NewSegment(h.memory())
	for ctx.Err() == nil {
		if !waitForVideo(ctx, controls) {
			return w.failed()
		}
		if err := video(ctx, o, h, seg, w, controls); err != nil {
			return err
		}
	}
	return w.failed()
}

func (o Options) withDefaults() Options {
	if o.MinBackoff <= 0 {
		o.MinBackoff = defaultMin
	}
	if o.MaxBackoff < o.MinBackoff {
		o.MaxBackoff = max(defaultMax, o.MinBackoff)
	}
	if o.StillEvery <= 0 {
		o.StillEvery = defaultStill
	}
	if o.Still == nil {
		o.Still = still.Take
	}
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	return o
}

// waitForVideo drops controls until OpVideoStart; there is no fork to give them to.
func waitForVideo(ctx context.Context, controls <-chan media.Control) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case c := <-controls:
			if c.Op == media.OpVideoStart {
				return true
			}
		}
	}
}

// video runs the fork, starting it again with a back-off when it exits, until OpVideoStop or ctx ends, or out
// fails, the one error it returns.
func video(ctx context.Context, o Options, h host, seg *Segment, w *lockedWriter, controls <-chan media.Control) error {
	backoff := o.MinBackoff
	for ctx.Err() == nil {
		started := time.Now()
		end, err := runOnce(ctx, o, h, seg, w, controls)
		switch end {
		case endWrite:
			return err
		case endStopped:
			return nil
		case endExited:
		}
		if time.Since(started) > steadyRun {
			backoff = o.MinBackoff
		}
		o.Log.Warn("capture: the fork stopped; starting it again", "err", err, "after", backoff)
		if stopped := sleepOrStop(ctx, backoff, controls); stopped {
			return nil
		}
		backoff = min(backoff*2, o.MaxBackoff)
	}
	return nil
}

func sleepOrStop(ctx context.Context, d time.Duration, controls <-chan media.Control) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return true
		case <-t.C:
			return false
		case c := <-controls:
			if c.Op == media.OpVideoStop {
				return true
			}
		}
	}
}

// takeStills takes a still at start and every o.StillEvery. A still that fails (a locked desktop, no grant) is
// skipped; a change in why is logged.
func takeStills(ctx context.Context, o Options, w *lockedWriter, failed func()) {
	t := time.NewTicker(o.StillEvery)
	defer t.Stop()
	last := ""
	for {
		s, err := o.Still(o.Display)
		switch {
		case err != nil && err.Error() != last:
			last = err.Error()
			o.Log.Warn("capture: no still", "err", err)
		case err == nil:
			last = ""
			if w.write(media.Record{Kind: media.KindStill, Still: s}) != nil {
				failed()
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// releaseWait is how long Run waits for the last input when it ends.
const releaseWait = time.Second

var errWrite = errors.New("capture: the daemon stopped reading")

// lockedWriter keeps records from the video and still loops whole; after a failed write it refuses every other.
type lockedWriter struct {
	mu  sync.Mutex
	w   io.Writer
	err error
}

func (l *lockedWriter) write(r media.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err == nil {
		if err := media.Write(l.w, r); err != nil {
			l.err = fmt.Errorf("%w: %w", errWrite, err)
		}
	}
	return l.err
}

func (l *lockedWriter) failed() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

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
		case media.KindVideo, media.KindAudio, media.KindStill:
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
