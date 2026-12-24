package desktops

import (
	"context"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// watch is an app watching a screen as JPEG frames over the socket, or as thumbnails.
func (s *Service) Watch(ctx context.Context, a Viewer, w *pb.ScreenWatch) error {
	key := screenKey(w.Desktop, w.Run)
	if _, _, err := s.deskWhere(ctx, key); err != nil {
		return err
	}
	phys := s.PhysKey(key)
	if w.On {
		if err := s.hostReady(ctx, phys); err != nil {
			return err
		}
	}
	s.mu.Lock()
	ws := s.watchers[key]
	if ws == nil {
		ws = map[Viewer]watchMode{}
		s.watchers[key] = ws
	}
	if w.On {
		ws[a] = watchMode{thumb: w.Thumb}
	} else {
		delete(ws, a)
	}
	s.mu.Unlock()
	s.UpdateWatch(ctx, phys)
	return nil
}

// UpdateWatch tells the desktop's daemon what its watchers want now. Of two at once the older one may arrive last, so
// each looks again after it has spoken.
func (s *Service) UpdateWatch(ctx context.Context, key string) {
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return
	}
	for told := (*pb.ScreenWatch)(nil); ; {
		w := s.wanted(key, run)
		d := s.online.Get(machine)
		if d == nil || told != nil && proto.Equal(told, w) {
			return
		}
		if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: w}}); err != nil {
			return
		}
		told = w
	}
}

// wanted is what the watchers of a desktop want now. The real screen also counts those who watch it by the run it is
// lent to.
func (s *Service) wanted(key, run string) *pb.ScreenWatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	groups := []map[Viewer]watchMode{s.watchers[key]}
	if strings.HasPrefix(key, "host:") {
		run = s.desks[key].GetRun()
		if run != "" {
			groups = append(groups, s.watchers["run:"+run])
		}
	}
	w := &pb.ScreenWatch{Run: run, Desktop: key}
	for _, g := range groups {
		for _, m := range g {
			if m.thumb {
				w.Thumb = true
			} else {
				w.On, w.Frames = true, true
			}
		}
	}
	return w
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

// screenControl makes you the driver of a real screen (an agent lent it waits until you hand back) or hands back.
// background starts the 120 s hand-back. Taking over takes your passkey; an agent's own desktop is never driven.
func (s *Service) Control(ctx context.Context, a Viewer, c *pb.ScreenControl) error {
	key := s.PhysKey(screenKey(c.Desktop, c.Run))
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(key, "host:") {
		return agentDesktop()
	}
	if c.TakeOver {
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
func (s *Service) drive(ctx context.Context, d *computers.Machine, key, run, machine string, you, changed bool, reason string) error {
	if run != "" {
		if r, _, err := s.host.Run(ctx, run); err == nil {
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

// screenInput is your input while you drive a real screen.
func (s *Service) Input(ctx context.Context, _ Viewer, in *pb.ScreenInput) error {
	key := s.PhysKey(screenKey(in.Desktop, in.Run))
	if !strings.HasPrefix(key, "host:") {
		return agentDesktop()
	}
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
