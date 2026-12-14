package media

import (
	"errors"

	"example.com/app/shared/media"
)

// Errors the internal API answers with.
var (
	ErrNoSession = errors.New("media: no such session")
	ErrNoViewer  = errors.New("media: no such viewer")
	ErrViewer    = errors.New("media: the viewer is in the session already")
	// ErrOpenElsewhere is a session opened again for another computer or codec.
	ErrOpenElsewhere = errors.New("media: the session is open for another computer")
)

func (s *session) viewersNow() []*viewer {
	s.mu.Lock()
	defer s.mu.Unlock()
	vs := make([]*viewer, 0, len(s.viewers))
	for _, v := range s.viewers {
		vs = append(vs, v)
	}
	return vs
}

// video sends one frame to every viewer: one encoder, however many watch.
func (s *session) video(f media.Frame) {
	s.mu.Lock()
	s.frames++
	if f.Keyframe() {
		s.asks.keyframe()
	}
	s.mu.Unlock()
	for _, v := range s.viewersNow() {
		v.sendVideo(f)
	}
}

func (s *session) audio(f media.Frame) {
	for _, v := range s.viewersNow() {
		v.sendAudio(f)
	}
}

func (s *session) join(v *viewer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrNoSession
	}
	if _, ok := s.viewers[v.id]; ok {
		return ErrViewer
	}
	s.viewers[v.id] = v
	return nil
}

func (s *session) viewer(id string) (*viewer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.viewers[id]
	if !ok {
		return nil, ErrNoViewer
	}
	return v, nil
}

// leave takes a viewer out; if it drove, what it held is let go.
func (s *session) leave(id string) *viewer {
	s.mu.Lock()
	v := s.viewers[id]
	delete(s.viewers, id)
	s.mu.Unlock()
	if v != nil {
		v.close()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.driver == id && id != "" {
		s.sendLocked(media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputReleaseAll}})
		s.driver = ""
	}
	return v
}

// close ends the session: every viewer's connection and the computer's link.
func (s *session) close() []*viewer {
	s.mu.Lock()
	s.closed = true
	if s.askTimer != nil {
		s.askTimer.Stop()
	}
	vs := make([]*viewer, 0, len(s.viewers))
	for _, v := range s.viewers {
		vs = append(vs, v)
	}
	s.viewers = map[string]*viewer{}
	if s.comp != nil {
		s.comp.drop(codeClosed, "session closed")
		s.comp = nil
	}
	s.mu.Unlock()
	for _, v := range vs {
		v.close()
	}
	return vs
}

// Status is what the broker can ask of a session, to say why a remote desktop cannot be reached.
type Status struct {
	Computer bool   `json:"computer"`
	Viewers  int    `json:"viewers"`
	Frames   uint64 `json:"frames"`
}

func (s *session) status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{Computer: s.comp != nil, Viewers: len(s.viewers), Frames: s.frames}
}
