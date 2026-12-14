package media

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/app/shared/media"
)

// channel is which of a viewer's data channels an input record came on.
type channel int

const (
	// channelMoves is unordered with no retransmits: a late move is worth nothing.
	channelMoves channel = iota
	// channelKeys is ordered and reliable: buttons, keys, wheel, text and the release.
	channelKeys
)

// session is one watched computer: the computer's link once it dials in, every viewer, and the driver the broker
// named.
type session struct {
	id, machine, workspace string
	codec                  string
	log                    *slog.Logger

	mu       sync.Mutex
	viewers  map[string]*viewer
	driver   string
	comp     *computer
	asks     asks
	askTimer *time.Timer
	frames   uint64
	closed   bool
}

// computer is a computer's link to its session; conn is nil in tests that only read what it is sent.
type computer struct {
	conn *quic.Conn
	box  *outbox
}

func newSession(id, machine, workspace, codec string, log *slog.Logger) *session {
	return &session{
		id: id, machine: machine, workspace: workspace, codec: codec, viewers: map[string]*viewer{},
		log: log.With("session", id),
	}
}

func (c *computer) drop(code quic.ApplicationErrorCode, why string) {
	c.box.close()
	if c.conn != nil {
		_ = c.conn.CloseWithError(code, why)
	}
}

// attach makes c the session's computer; a computer that dials in again replaces its old link.
func (s *session) attach(c *computer) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	if s.comp != nil {
		s.comp.drop(codeReplaced, "replaced by a newer link")
	}
	s.comp = c
	return true
}

func (s *session) detach(c *computer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.comp == c {
		s.comp = nil
	}
}

// sendLocked queues r for the computer; a link too far behind to take a key is dropped, and the daemon dials again.
func (s *session) sendLocked(r media.Record) {
	if s.comp == nil {
		return
	}
	if !s.comp.box.put(r) {
		s.log.Warn("media: the computer's link fell behind; dropping it")
		s.comp.drop(codeBehind, "too far behind")
		s.comp = nil
	}
}

// wantKeyframe asks the computer for a keyframe, at most once a second; a wish inside the second goes at its end.
func (s *session) wantKeyframe() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.asks.want(time.Now()) {
		s.sendLocked(media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}})
		return
	}
	if s.askTimer == nil && !s.closed {
		s.askTimer = time.AfterFunc(time.Until(s.asks.due()), s.askLater)
	}
}

func (s *session) askLater() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.askTimer = nil
	if s.closed {
		return
	}
	if s.asks.tick(time.Now()) {
		s.sendLocked(media.Record{Kind: media.KindControl, Control: media.Control{Op: media.OpKeyframe}})
	} else if due := s.asks.due(); !due.IsZero() {
		s.askTimer = time.AfterFunc(time.Until(due), s.askLater)
	}
}

// drive names the viewer whose input reaches the computer, "" for none; whatever the last driver held is let go.
func (s *session) drive(viewer string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if viewer == s.driver {
		return
	}
	if s.driver != "" {
		s.sendLocked(media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputReleaseAll}})
	}
	s.driver = viewer
}

// errNotOne is a data channel message that is not exactly one input record.
var errNotOne = errors.New("media: a data channel message is one input record")

func parseInput(data []byte) (media.Input, error) {
	rd := media.NewReader(bytes.NewReader(data))
	r, err := rd.Next()
	if err != nil {
		return media.Input{}, err
	}
	if r.Kind != media.KindInput {
		return media.Input{}, errNotOne
	}
	if _, err := rd.Next(); !errors.Is(err, io.EOF) {
		return media.Input{}, errNotOne
	}
	return r.Input, nil
}

// input passes a viewer's input to the computer when the viewer drives and it came on the right channel: moves on
// the unreliable one, everything else on the reliable one, so a key is never sent where it could be lost.
func (s *session) input(viewer string, ch channel, data []byte) {
	in, err := parseInput(data)
	if err != nil || (in.Op == media.InputMove) != (ch == channelMoves) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if viewer == "" || viewer != s.driver {
		return
	}
	s.sendLocked(media.Record{Kind: media.KindInput, Input: in})
}
