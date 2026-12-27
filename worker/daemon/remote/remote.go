// Package remote is the daemon's side of the remote desktop: it runs the capture helper while the remote desktop is
// on, hands its stills to the broker, and while someone watches links the helper to the media process over QUIC.
package remote

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"sync"
	"time"

	"example.com/app/shared/media"
)

// Config says where the helper and the fork are and how to reach the media process.
type Config struct {
	Helper, Sunshine string
	// Display is the fork's name for the display; empty is the main one.
	Display    string
	StillEvery time.Duration
	MinBackoff time.Duration
	// TLS is the machine certificate's configuration, the same the daemon dials its broker with.
	TLS     func() (*tls.Config, error)
	OnStill func(media.Still)
	Log     *slog.Logger
}

// Session is what the broker says when someone opens the remote desktop: its id, the media process's address and
// the video's codec, h264 (also when empty) or hevc.
type Session struct {
	ID, Addr, Codec string
}

const codecH264 = "h264"

// ErrOff is a watch asked for while the remote desktop is off.
var ErrOff = errors.New("remote: the remote desktop is off")

// Remote is one computer's remote desktop.
type Remote struct {
	cfg Config
	// watching has one Watch at a time.
	watching sync.Mutex

	mu     sync.Mutex
	cancel context.CancelFunc
	helper *helper
	link   *link
	sess   Session
}

// New makes the remote desktop, off.
func New(cfg Config) *Remote {
	if cfg.MinBackoff <= 0 {
		cfg.MinBackoff = time.Second
	}
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.DiscardHandler)
	}
	if cfg.OnStill == nil {
		cfg.OnStill = func(media.Still) {}
	}
	return &Remote{cfg: cfg}
}

// On starts the helper; stills begin at once. It does nothing when already on.
func (r *Remote) On() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel == nil {
		r.startLocked(codecH264)
	}
}

// startLocked runs a helper that encodes codec in place of the one running, once that one is gone: the codec is
// fixed for as long as a helper runs.
func (r *Remote) startLocked(codec string) {
	before := r.helper
	if r.cancel != nil {
		r.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	h := &helper{cfg: r.cfg, codec: codec, done: make(chan struct{})}
	h.onRecord = func(rec media.Record) { r.record(h, rec) }
	h.started = func() { r.helperStarted(h) }
	r.cancel, r.helper = cancel, h
	go func() {
		if before != nil {
			<-before.done
		}
		h.run(ctx)
	}()
}

// Off closes any watch and stops the helper.
func (r *Remote) Off() {
	r.Unwatch()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
		r.cancel, r.helper = nil, nil
	}
}

// Watch links the helper to the media process for s and starts the video, in s's codec. Watching the session already
// linked does nothing; another session replaces it.
func (r *Remote) Watch(ctx context.Context, s Session) error {
	r.watching.Lock()
	defer r.watching.Unlock()
	s.Codec = cmp.Or(s.Codec, codecH264)
	r.mu.Lock()
	if r.helper == nil {
		r.mu.Unlock()
		return ErrOff
	}
	if r.link != nil && r.sess == s {
		r.mu.Unlock()
		return nil
	}
	r.mu.Unlock()
	r.Unwatch()
	tc, err := r.cfg.TLS()
	if err != nil {
		return err
	}
	r.mu.Lock()
	if r.helper == nil {
		r.mu.Unlock()
		return ErrOff
	}
	if r.helper.codec != s.Codec {
		r.startLocked(s.Codec)
	}
	h := r.helper
	r.mu.Unlock()
	l, err := dial(ctx, s, tc, h.send)
	if err != nil {
		return err
	}
	r.mu.Lock()
	if r.helper != h {
		r.mu.Unlock()
		l.close()
		return ErrOff
	}
	r.link, r.sess = l, s
	r.mu.Unlock()
	h.control(media.OpVideoStart)
	go r.watchEnds(l)
	return nil
}

func (r *Remote) watchEnds(l *link) {
	<-l.done
	r.mu.Lock()
	mine := r.link == l
	if mine {
		r.link, r.sess = nil, Session{}
	}
	h := r.helper
	r.mu.Unlock()
	if mine && h != nil {
		r.cfg.Log.Info("remote: the media link ended", "err", l.err)
		h.control(media.OpVideoStop)
	}
}

// Leave ends the watch of session. One that another session has already replaced is left alone: the broker's word on
// the old one may come after the new one's.
func (r *Remote) Leave(session string) {
	r.mu.Lock()
	mine := r.sess.ID == session
	r.mu.Unlock()
	if mine {
		r.Unwatch()
	}
}

// Unwatch closes the link and stops the video; stills go on while the remote desktop is on.
func (r *Remote) Unwatch() {
	r.mu.Lock()
	l, h := r.link, r.helper
	r.link, r.sess = nil, Session{}
	r.mu.Unlock()
	if l != nil {
		l.close()
		if h != nil {
			h.control(media.OpVideoStop)
		}
	}
}

func (r *Remote) helperStarted(h *helper) {
	r.mu.Lock()
	watched := r.link != nil && r.helper == h
	r.mu.Unlock()
	if watched {
		h.control(media.OpVideoStart)
	}
}

// record passes on what h captured; a helper that was replaced or stopped has nothing more to say, since its frames
// may be in another codec than the link's.
func (r *Remote) record(h *helper, rec media.Record) {
	r.mu.Lock()
	l, current := r.link, r.helper == h
	r.mu.Unlock()
	switch {
	case !current:
	case rec.Kind == media.KindStill:
		r.cfg.OnStill(rec.Still)
	case l != nil:
		l.frame(rec)
	}
}
