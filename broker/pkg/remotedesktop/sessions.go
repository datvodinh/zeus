package remotedesktop

import (
	"context"
	"net/http"
	"slices"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// session is one computer's remote desktop as video: one media session however many apps watch it.
type session struct {
	id, machine, codec string
	viewers            map[string]string // viewer id -> its TURN username
	driver             string            // the viewer whose input reaches the computer, "" for none
}

// Open has an app watch a computer's remote desktop as video: the computer's session on the media process,
// opened and linked to the computer with its first viewer, and this app's offer with TURN credentials good for
// this watch only. An app that opens it again starts its peer connection afresh.
func (s *Service) Open(ctx context.Context, v Viewer, machine string, codecs []string) (*pb.ScreenLive, error) {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return nil, wire.Errf("not_found", "no such machine")
	}
	f := computers.FactsOf(m)
	switch {
	case !f.Remote:
		return nil, &wire.Error{Code: "unavailable", Message: m.Name + " has no remote desktop: its daemon runs without a capture helper", Reason: "helper"}
	case !f.RemoteOn:
		return nil, wire.Errf("conflict", "turn on the remote desktop of %s first", m.Name)
	case !s.Media.on():
		return nil, errNoMedia
	case s.online.Get(machine) == nil:
		return nil, &wire.Error{Code: "unavailable", Message: m.Name + " is offline", Reason: "away"}
	}
	defer s.host.Changed(ctx, machine)
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	ss := s.sessions[machine]
	if ss == nil {
		if ss, err = s.start(ctx, machine, pickCodec(codecs, f.RemoteCodecs)); err != nil {
			return nil, err
		}
	}
	vid := v.ViewerID()
	if _, ok := ss.viewers[vid]; ok {
		s.drop(ctx, ss, vid)
	}
	user, pass := randomID(), randomID()
	var offer struct {
		SDP string `json:"sdp"`
	}
	if _, err := s.Media.call(ctx, http.MethodPut, []string{"sessions", ss.id, "viewers", vid},
		map[string]string{"turn_username": user, "turn_password": pass}, &offer); err != nil {
		if len(ss.viewers) == 0 {
			s.close(ctx, ss)
		}
		return nil, err
	}
	ss.viewers[vid] = user
	return &pb.ScreenLive{
		Session: ss.id, Machine: machine, Offer: offer.SDP, Codec: ss.codec,
		IceServers: []*pb.IceServer{{Urls: []string{s.Media.turn()}, Username: user, Credential: pass}},
	}, nil
}

// start opens a computer's session on the media process and has the computer link to it.
func (s *Service) start(ctx context.Context, machine, codec string) (*session, error) {
	ss := &session{id: randomID(), machine: machine, codec: codec, viewers: map[string]string{}}
	if _, err := s.Media.call(ctx, http.MethodPut, []string{"sessions", ss.id},
		map[string]string{"machine": machine, "workspace": s.Workspace, "codec": codec}, nil); err != nil {
		return nil, err
	}
	s.sessions[machine] = ss
	s.tellWatch(ctx, ss, true)
	return ss, nil
}

// Answer passes an app's SDP answer to the session it opened.
func (s *Service) Answer(ctx context.Context, v Viewer, sessionID, sdp string) error {
	s.sessMu.Lock()
	var ss *session
	for _, c := range s.sessions {
		if _, ok := c.viewers[v.ViewerID()]; ok && c.id == sessionID {
			ss = c
		}
	}
	s.sessMu.Unlock()
	if ss == nil {
		return wire.Errf("not_found", "no such remote desktop session")
	}
	code, err := s.Media.call(ctx, http.MethodPut, []string{"sessions", ss.id, "viewers", v.ViewerID(), "answer"}, map[string]string{"sdp": sdp}, nil)
	if code == http.StatusNotFound {
		return wire.Errf("not_found", "the remote desktop session ended")
	}
	return err
}

// Drive has an app take over a computer's remote desktop it watches (your passkey in the last minutes), its input then
// reaching the computer, or hand it back. An app that does not drive has nothing to hand back.
func (s *Service) Drive(ctx context.Context, id who.Identity, v Viewer, machine string, take bool) error {
	if take && !s.auth.SteppedUp(ctx, id) {
		return &wire.Error{Code: "forbidden", Message: "confirm with your passkey to control this computer", Reason: "passkey"}
	}
	defer s.host.Changed(ctx, machine)
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	ss := s.sessions[machine]
	if ss == nil || ss.viewers[v.ViewerID()] == "" {
		return wire.Errf("conflict", "open the remote desktop before you drive it")
	}
	driver := ""
	if take {
		driver = v.ViewerID()
	} else if ss.driver != v.ViewerID() {
		return nil
	}
	if _, err := s.Media.call(ctx, http.MethodPut, []string{"sessions", ss.id, "driver"}, map[string]string{"viewer": driver}, nil); err != nil {
		return err
	}
	ss.driver = driver
	return nil
}

// Leave takes an app off a computer's remote desktop; the last one to leave closes the session.
func (s *Service) Leave(ctx context.Context, v Viewer, machine string) {
	defer s.host.Changed(ctx, machine)
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	ss := s.sessions[machine]
	if ss == nil {
		return
	}
	if _, ok := ss.viewers[v.ViewerID()]; !ok {
		return
	}
	s.drop(ctx, ss, v.ViewerID())
	if len(ss.viewers) == 0 {
		s.close(ctx, ss)
	}
}

func (s *Service) drop(ctx context.Context, ss *session, vid string) {
	_, _ = s.Media.call(ctx, http.MethodDelete, []string{"sessions", ss.id, "viewers", vid}, nil, nil)
	delete(ss.viewers, vid)
	if ss.driver == vid {
		ss.driver = ""
	}
}

// watching is how many apps watch a computer's remote desktop and whether one of them drives it.
func (s *Service) watching(machine string) (viewers int32, driven bool) {
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	if ss := s.sessions[machine]; ss != nil {
		return int32(len(ss.viewers)), ss.driver != ""
	}
	return 0, false
}

// leaveAll takes an app that disconnected off every remote desktop it watched.
func (s *Service) leaveAll(ctx context.Context, v Viewer) {
	s.sessMu.Lock()
	var machines []string
	for m, ss := range s.sessions {
		if _, ok := ss.viewers[v.ViewerID()]; ok {
			machines = append(machines, m)
		}
	}
	s.sessMu.Unlock()
	for _, m := range machines {
		s.Leave(ctx, v, m)
	}
}

// end closes a computer's session, if it has one: the switch went off or the computer went away.
func (s *Service) end(ctx context.Context, machine string) {
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	if ss := s.sessions[machine]; ss != nil {
		s.close(ctx, ss)
	}
}

func (s *Service) close(ctx context.Context, ss *session) {
	_, _ = s.Media.call(ctx, http.MethodDelete, []string{"sessions", ss.id}, nil, nil)
	delete(s.sessions, ss.machine)
	s.tellWatch(ctx, ss, false)
}

func (s *Service) tellWatch(ctx context.Context, ss *session, on bool) {
	if d := s.online.Get(ss.machine); d != nil {
		w := &pb.ScreenWatch{Desktop: Prefix + ss.machine, On: on, Session: ss.id, MediaAddr: s.Media.computers(), Codec: ss.codec}
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: w}})
	}
}

// pickCodec is the app's first codec the computer's encoder gives, else H.264, which every app decodes.
func pickCodec(app, computer []string) string {
	for _, c := range app {
		if slices.Contains(computer, c) {
			return c
		}
	}
	return "h264"
}
