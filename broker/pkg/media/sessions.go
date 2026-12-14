package media

import (
	"errors"
	"fmt"
)

// MaxID is the longest session or viewer id the broker may name.
const MaxID = 128

var errID = errors.New("media: an id is 1 to 128 bytes")

func checkID(ids ...string) error {
	for _, id := range ids {
		if id == "" || len(id) > MaxID {
			return errID
		}
	}
	return nil
}

// Open starts a session for a computer: only machine, with a certificate from the workspace whose CA fingerprint is
// workspace, may link to it, and its video is in codec. Opening an open session again changes nothing.
func (m *Server) Open(id, machine, workspace, codec string) error {
	if err := checkID(id, machine, workspace); err != nil {
		return err
	}
	if _, ok := m.apis[codec]; !ok {
		return fmt.Errorf("media: no codec %q", codec)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok {
		if s.machine != machine || s.workspace != workspace || s.codec != codec {
			return ErrOpenElsewhere
		}
		return nil
	}
	m.sessions[id] = newSession(id, machine, workspace, codec, m.log)
	return nil
}

// Close ends a session: its viewers' connections, its computer's link and its TURN credentials.
func (m *Server) Close(id string) {
	m.mu.Lock()
	s := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if s == nil {
		return
	}
	for _, v := range s.close() {
		m.relay.forget(v.turnUser)
	}
}

// Offer adds a viewer to a session and returns its SDP offer. The TURN credentials are the ones the broker gave
// this viewer, good on the relay until the viewer leaves.
func (m *Server) Offer(id, viewerID, turnUser, turnPassword string) (string, error) {
	if err := checkID(id, viewerID); err != nil {
		return "", err
	}
	s := m.session(id)
	if s == nil {
		return "", ErrNoSession
	}
	if _, err := s.viewer(viewerID); err == nil {
		return "", ErrViewer
	}
	if err := m.relay.allow(id+"/"+viewerID, turnUser, turnPassword); err != nil {
		return "", err
	}
	v, sdp, err := newViewer(m.apis[s.codec], s, viewerID)
	if err == nil {
		v.turnUser = turnUser
		err = s.join(v)
		if err != nil {
			v.close()
		}
	}
	if err != nil {
		if !errors.Is(err, ErrViewer) {
			m.relay.forget(turnUser)
		}
		return "", err
	}
	return sdp, nil
}

// Answer takes a viewer's SDP answer.
func (m *Server) Answer(id, viewerID, sdp string) error {
	s := m.session(id)
	if s == nil {
		return ErrNoSession
	}
	v, err := s.viewer(viewerID)
	if err != nil {
		return err
	}
	return v.answer(sdp)
}

// Leave takes a viewer out of a session; the session stays open until the broker closes it.
func (m *Server) Leave(id, viewerID string) {
	if s := m.session(id); s != nil {
		if v := s.leave(viewerID); v != nil {
			m.relay.forget(v.turnUser)
		}
	}
}

// Drive names the viewer whose input reaches the computer, "" for none.
func (m *Server) Drive(id, viewerID string) error {
	s := m.session(id)
	if s == nil {
		return ErrNoSession
	}
	s.drive(viewerID)
	return nil
}

// State says whether the session's computer is linked, how many watch and how many frames came.
func (m *Server) State(id string) (Status, error) {
	s := m.session(id)
	if s == nil {
		return Status{}, ErrNoSession
	}
	return s.status(), nil
}
