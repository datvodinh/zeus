package desktops

import (
	"context"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/common/wire"
)

// watch is an app watching a screen: the LiveKit room token when the broker has LiveKit (full view, not thumbnails),
// else JPEG frames over the socket.
func (s *Service) Watch(ctx context.Context, a Viewer, w *pb.ScreenWatch) (*pb.Response, error) {
	key := screenKey(w.Desktop, w.Run)
	if _, _, err := s.deskWhere(ctx, key); err != nil {
		return nil, err
	}
	phys := s.PhysKey(key)
	if w.On {
		if err := s.hostReady(ctx, phys); err != nil {
			return nil, err
		}
	}
	s.mu.Lock()
	ws := s.watchers[key]
	if ws == nil {
		ws = map[Viewer]watchMode{}
		s.watchers[key] = ws
	}
	if w.On {
		ws[a] = watchMode{frames: !w.Thumb && (w.Frames || !s.liveKit()), thumb: w.Thumb}
	} else {
		delete(ws, a)
	}
	s.mu.Unlock()
	s.UpdateWatch(ctx, phys)
	if !w.On || w.Thumb || w.Frames || !s.liveKit() {
		return nil, nil
	}
	tok, err := s.roomToken(phys, "viewer-"+a.ViewerID(), false)
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_ScreenLive{ScreenLive: &pb.ScreenLive{Url: s.cfg.LiveKitURL, Token: tok, Room: roomOf(phys)}}}, nil
}

// updateScreenWatch tells the desktop's daemon what its watchers want now. The real screen also counts those who
// watch it by the run it is lent to.
func (s *Service) UpdateWatch(ctx context.Context, key string) {
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return
	}
	s.mu.Lock()
	on, frames, thumb := false, false, false
	groups := []map[Viewer]watchMode{s.watchers[key]}
	if strings.HasPrefix(key, "host:") && run != "" {
		groups = append(groups, s.watchers["run:"+run])
	}
	for _, g := range groups {
		for _, m := range g {
			if m.thumb {
				thumb = true
				continue
			}
			on, frames = true, frames || m.frames
		}
	}
	s.mu.Unlock()
	d := s.online.Get(machine)
	if d == nil {
		return
	}
	w := &pb.ScreenWatch{Run: run, Desktop: key, On: on, Frames: frames, Thumb: thumb}
	if on && s.liveKit() {
		if tok, err := s.roomToken(key, "computer-"+machine, true); err == nil {
			w.LivekitUrl, w.LivekitToken = s.cfg.LiveKitURL, tok
		}
	}
	_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: w}})
}

// relayFrame hands a daemon's frame to the apps watching that desktop: thumbnails to thumbnail watchers, full frames
// to the rest. A cover still becomes the thread's cover.
func (s *Service) RelayFrame(ctx context.Context, f *pb.ScreenFrame) {
	if f.Cover {
		s.host.KeepCover(ctx, f)
		return
	}
	key := screenKey(f.Desktop, f.Run)
	s.mu.Lock()
	var to, byRun []Viewer
	for a, m := range s.watchers[key] {
		if m.thumb == f.Thumb {
			to = append(to, a)
		}
	}
	if strings.HasPrefix(key, "host:") && f.Run != "" {
		for a, m := range s.watchers["run:"+f.Run] {
			if m.thumb == f.Thumb {
				byRun = append(byRun, a)
			}
		}
	}
	s.mu.Unlock()
	for _, a := range to {
		_ = a.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: f}})
	}
	if len(byRun) > 0 {
		g := proto.CloneOf(f)
		g.Desktop = ""
		for _, a := range byRun {
			_ = a.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: g}})
		}
	}
}

// screenControl makes you the driver (an agent's actions wait until you hand back) or hands back. background starts
// the 120 s hand-back. Taking over the real screen takes your passkey.
func (s *Service) Control(ctx context.Context, a Viewer, c *pb.ScreenControl) error {
	key := s.PhysKey(screenKey(c.Desktop, c.Run))
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return err
	}
	if c.TakeOver && strings.HasPrefix(key, "host:") {
		if err := s.hostReady(ctx, key); err != nil {
			return err
		}
		if !s.auth.SteppedUp(ctx, a.Who()) {
			return &wire.Error{Code: "forbidden", Message: "confirm with your passkey to control the real screen", Reason: "passkey"}
		}
	}
	d := s.online.Get(machine)
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	if c.Background {
		s.mu.Lock()
		_, yours := s.driving[key]
		s.mu.Unlock()
		if yours {
			s.StartHandBack(key)
		}
		return nil
	}
	s.mu.Lock()
	if t := s.handBack[key]; t != nil {
		t.Stop()
		delete(s.handBack, key)
	}
	_, was := s.driving[key]
	if c.TakeOver {
		s.driving[key] = a
	} else {
		delete(s.driving, key)
	}
	s.mu.Unlock()
	return s.drive(ctx, d, key, run, machine, c.TakeOver, was != c.TakeOver, "driver")
}

// drive tells the daemon and everyone watching who drives a desktop now.
func (s *Service) drive(ctx context.Context, d *fleet.Machine, key, run, machine string, you, changed bool, reason string) error {
	if run != "" {
		if r, err := s.q.GetRun(ctx, run); err == nil {
			driving := "agent"
			if you {
				driving = "you"
			}
			s.host.Emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{Run: run, Live: true, Driving: driving}}})
		}
	}
	if changed {
		s.desktopChanged(ctx, s.deskOf(key, machine, run), reason)
	}
	return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run, Desktop: key, Action: map[bool]string{true: "take_over", false: "hand_back"}[you]}}})
}

// startHandBack hands a desktop back after handBackAfter unless you take it again first.
func (s *Service) StartHandBack(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.handBack[key] != nil {
		return
	}
	s.handBack[key] = time.AfterFunc(s.cfg.HandBack, func() {
		ctx := context.Background()
		s.mu.Lock()
		delete(s.handBack, key)
		_, yours := s.driving[key]
		delete(s.driving, key)
		s.mu.Unlock()
		if !yours {
			return
		}
		machine, run, err := s.deskWhere(ctx, key)
		if err != nil {
			return
		}
		if d := s.online.Get(machine); d != nil {
			_ = s.drive(ctx, d, key, run, machine, false, true, "timeout")
		}
	})
}

// screenInput is your input while you drive.
func (s *Service) Input(ctx context.Context, a Viewer, in *pb.ScreenInput) error {
	key := s.PhysKey(screenKey(in.Desktop, in.Run))
	s.mu.Lock()
	_, driving := s.driving[key]
	s.mu.Unlock()
	if !driving {
		return wire.Errf("conflict", "take over first")
	}
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return err
	}
	d := s.online.Get(machine)
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	in.Desktop, in.Run = key, run
	return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: in}})
}
