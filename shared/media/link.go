package media

import (
	"fmt"
	"io"
)

// ALPN names the media link between a computer's daemon and the media process, on QUIC with the computer's machine
// certificate.
const ALPN = "media-link/1"

// StreamKind says what a stream on the link carries: the computer opens one of each for a session.
type StreamKind byte

const (
	// StreamControl runs both ways: the hello up, then control and input records down to the computer.
	StreamControl StreamKind = 1
	// StreamVideo and StreamAudio carry frame records up, each its own stream so sound never waits on a frame.
	StreamVideo StreamKind = 2
	StreamAudio StreamKind = 3
)

// MaxSession is the longest session id a hello carries.
const MaxSession = 128

const linkVersion = 1

// Hello opens every stream: the link's version, the stream's kind and the session the broker named.
type Hello struct {
	Stream  StreamKind
	Session string
}

// WriteHello writes h in one call.
func WriteHello(w io.Writer, h Hello) error {
	if h.Stream < StreamControl || h.Stream > StreamAudio || h.Session == "" || len(h.Session) > MaxSession {
		return fmt.Errorf("media: hello for stream %d, session of %d bytes", h.Stream, len(h.Session))
	}
	b := append([]byte{linkVersion, byte(h.Stream), byte(len(h.Session))}, h.Session...)
	_, err := w.Write(b)
	return err
}

// ReadHello reads a stream's hello; a version this end does not speak is an error, so the other end is told early.
func ReadHello(r io.Reader) (Hello, error) {
	var head [3]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return Hello{}, err
	}
	if head[0] != linkVersion {
		return Hello{}, fmt.Errorf("%w: link version %d", ErrFormat, head[0])
	}
	h := Hello{Stream: StreamKind(head[1])}
	if h.Stream < StreamControl || h.Stream > StreamAudio || head[2] == 0 {
		return Hello{}, fmt.Errorf("%w: hello for stream %d, session of %d bytes", ErrFormat, head[1], head[2])
	}
	s := make([]byte, head[2])
	if _, err := io.ReadFull(r, s); err != nil {
		return Hello{}, fmt.Errorf("%w: hello cut short", ErrFormat)
	}
	h.Session = string(s)
	return h, nil
}
