package remote

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"example.com/app/shared/media"
)

// stopWait is how long a helper told to stop has before it is killed.
const stopWait = 3 * time.Second

// helper runs the capture helper while the remote desktop is on and starts it again when it exits. The helper
// starts with its video off, so started is called after each start for the caller to ask again.
type helper struct {
	cfg      Config
	codec    string
	onRecord func(media.Record)
	started  func()
	// done closes once run has ended and the process is gone.
	done  chan struct{}
	mu    sync.Mutex
	stdin io.WriteCloser
}

func (h *helper) args() []string {
	a := []string{"-sunshine", h.cfg.Sunshine, "-codec", h.codec}
	if h.cfg.Display != "" {
		a = append(a, "-display", h.cfg.Display)
	}
	if h.cfg.StillEvery > 0 {
		a = append(a, "-still-every", h.cfg.StillEvery.String())
	}
	return a
}

// run keeps the helper running until ctx ends.
func (h *helper) run(ctx context.Context) {
	defer close(h.done)
	backoff := h.cfg.MinBackoff
	for ctx.Err() == nil {
		began := time.Now()
		err := h.once(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(began) > time.Minute {
			backoff = h.cfg.MinBackoff
		}
		h.cfg.Log.Warn("remote: the capture helper stopped; starting it again", "err", err, "after", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (h *helper) once(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, h.cfg.Helper, h.args()...)
	// Set here, not left nil: a helper started under another token would otherwise get that user's environment.
	cmd.Env = os.Environ()
	cmd.Stderr = logLines{h.cfg}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	// Its input closing has the helper stop the encoder first: one killed outright would leave it capturing.
	cmd.Cancel = stdin.Close
	cmd.WaitDelay = stopWait
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	h.mu.Lock()
	h.stdin = stdin
	h.mu.Unlock()
	h.started()
	rd := media.NewReader(bufio.NewReaderSize(stdout, 1<<16))
	for {
		r, err := rd.Next()
		if err != nil {
			break
		}
		if r.Kind == media.KindVideo || r.Kind == media.KindAudio {
			r.Frame.Payload = append([]byte(nil), r.Frame.Payload...)
		}
		if r.Kind == media.KindStill {
			r.Still.JPEG = append([]byte(nil), r.Still.JPEG...)
		}
		h.onRecord(r)
	}
	h.mu.Lock()
	h.stdin = nil
	h.mu.Unlock()
	_ = stdin.Close()
	return cmd.Wait()
}

// send writes one record to the running helper; with none running it is dropped, as the helper starts afresh.
func (h *helper) send(r media.Record) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stdin != nil {
		if err := media.Write(h.stdin, r); err != nil {
			h.cfg.Log.Debug("remote: write to the capture helper", "err", err)
		}
	}
}

func (h *helper) control(op media.Op) {
	h.send(media.Record{Kind: media.KindControl, Control: media.Control{Op: op}})
}

// unwatched stops the video once a link has ended, and lets go of what its driver held: the media process cannot say so
// on a link that is gone.
func (h *helper) unwatched() {
	h.send(media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputReleaseAll}})
	h.control(media.OpVideoStop)
}

// logLines logs what the helper prints, a line a record.
type logLines struct{ cfg Config }

func (l logLines) Write(p []byte) (int, error) {
	s := bufio.NewScanner(bytes.NewReader(p))
	for s.Scan() {
		l.cfg.Log.Info("capture helper", "line", s.Text())
	}
	return len(p), nil
}
