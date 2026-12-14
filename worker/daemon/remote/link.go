package remote

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/app/shared/media"
)

const (
	videoQueueSize = 30
	audioQueueSize = 50
	keepAlive      = 5 * time.Second
	idleTimeout    = 20 * time.Second
)

// link is one session's QUIC connection to the media process: video and sound up, each on its own stream, and
// control and input down on the control stream.
type link struct {
	conn  *quic.Conn
	video *videoQueue
	audio chan media.Frame
	once  sync.Once
	done  chan struct{}
	err   error
}

func dial(ctx context.Context, s Session, base *tls.Config, toHelper func(media.Record)) (*link, error) {
	tc := base.Clone()
	tc.NextProtos = []string{media.ALPN}
	conn, err := quic.DialAddr(ctx, s.Addr, tc, &quic.Config{KeepAlivePeriod: keepAlive, MaxIdleTimeout: idleTimeout})
	if err != nil {
		return nil, fmt.Errorf("remote: reach the media process: %w", err)
	}
	rateControlled(conn)
	l := &link{conn: conn, audio: make(chan media.Frame, audioQueueSize), done: make(chan struct{})}
	l.video = newVideoQueue(videoQueueSize, func() {
		toHelper(media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}})
	})
	ctl, err := conn.OpenStreamSync(ctx)
	if err == nil {
		err = media.WriteHello(ctl, media.Hello{Stream: media.StreamControl, Session: s.ID})
	}
	var vs, as *quic.SendStream
	if err == nil {
		vs, err = openUp(ctx, conn, media.StreamVideo, s.ID)
	}
	if err == nil {
		as, err = openUp(ctx, conn, media.StreamAudio, s.ID)
	}
	if err != nil {
		_ = conn.CloseWithError(0, "")
		return nil, fmt.Errorf("remote: open the session's streams: %w", err)
	}
	go l.sendVideo(vs)
	go l.sendAudio(as)
	go l.readControl(ctl, toHelper)
	go func() {
		<-conn.Context().Done()
		l.fail(context.Cause(conn.Context()))
	}()
	return l, nil
}

// rateControlled is where the patched quic-go's Conn.SetRateControlled(true) goes once it is in this repository
// (plan, S4): stock quic-go reads loss as congestion and falls behind without bound at 1% loss.
func rateControlled(*quic.Conn) {}

func openUp(ctx context.Context, conn *quic.Conn, kind media.StreamKind, session string) (*quic.SendStream, error) {
	s, err := conn.OpenUniStreamSync(ctx)
	if err != nil {
		return nil, err
	}
	return s, media.WriteHello(s, media.Hello{Stream: kind, Session: session})
}

func (l *link) fail(err error) {
	l.once.Do(func() {
		l.err = err
		close(l.done)
		_ = l.conn.CloseWithError(0, "")
	})
}

func (l *link) close() { l.fail(errors.New("remote: closed")) }

// frame hands a frame from the helper to its stream; sound that the link cannot take at once is dropped.
func (l *link) frame(r media.Record) {
	switch r.Kind {
	case media.KindVideo:
		l.video.push(r.Frame)
	case media.KindAudio:
		select {
		case l.audio <- r.Frame:
		default:
		}
	case media.KindControl, media.KindInput, media.KindStill:
	}
}

func (l *link) sendVideo(w io.Writer) {
	for {
		select {
		case <-l.done:
			return
		case <-l.video.ready:
		}
		for f, ok := l.video.take(); ok; f, ok = l.video.take() {
			if err := media.Write(w, media.Record{Kind: media.KindVideo, Frame: f}); err != nil {
				l.fail(err)
				return
			}
		}
	}
}

func (l *link) sendAudio(w io.Writer) {
	for {
		select {
		case <-l.done:
			return
		case f := <-l.audio:
			if err := media.Write(w, media.Record{Kind: media.KindAudio, Frame: f}); err != nil {
				l.fail(err)
				return
			}
		}
	}
}

// readControl passes the media process's keyframe and bitrate asks and the driver's input to the helper; starting
// and stopping the video is the daemon's to say, not the media process's.
func (l *link) readControl(r io.Reader, toHelper func(media.Record)) {
	rd := media.NewReader(r)
	for {
		rec, err := rd.Next()
		if err != nil {
			l.fail(err)
			return
		}
		switch {
		case rec.Kind == media.KindInput:
			toHelper(rec)
		case rec.Kind == media.KindControl && (rec.Control.Op == media.OpKeyframe || rec.Control.Op == media.OpBitrateKbps):
			toHelper(rec)
		}
	}
}
