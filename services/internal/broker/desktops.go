package broker

import (
	"context"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// Desktops (contract section 14): every computer that runs sandbox desktops has a standing one (sandbox:<machine>)
// you open from Machines, and each agent on it gets its own (run:<run>), booted at its first computer_* call. Screens
// are watched, taken over and driven by desktop id; a run id still names its own desktop.

// watchMode is what one app watches a screen for: the LiveKit track (neither), JPEG frames, or 1 fps thumbnails.
type watchMode struct{ frames, thumb bool }

func standingID(machine string) string { return "sandbox:" + machine }

// screenKey is the desktop a screen message is about: its desktop, else its run's own.
func screenKey(desktop, run string) string {
	if desktop != "" {
		return desktop
	}
	if run == "" {
		return ""
	}
	return "run:" + run
}

// deskWhere finds a desktop's computer, and its run for an agent's desktop.
func (s *Server) deskWhere(ctx context.Context, key string) (machine, run string, err error) {
	kind, id, _ := strings.Cut(key, ":")
	switch kind {
	case "run":
		r, err := s.q.GetRun(ctx, id)
		if err != nil {
			return "", "", wire.Errf("not_found", "no such run")
		}
		return text(r.MachineID), r.ID, nil
	case "sandbox", "host":
		if _, err := s.q.GetMachine(ctx, id); err != nil {
			return "", "", wire.Errf("not_found", "no such computer")
		}
		return id, "", nil
	}
	return "", "", wire.Errf("not_found", "no such desktop")
}

// desktopView is a desktop with who drives it now and the thread on it.
func (s *Server) desktopView(ctx context.Context, d *pb.Desktop) *pb.Desktop {
	out := &pb.Desktop{Id: d.Id, Machine: d.Machine, Kind: d.Kind, Standing: d.Standing, State: d.State, Run: d.Run, Width: d.Width, Height: d.Height, Title: d.Title}
	if out.State == "" {
		out.State = "off"
	}
	if out.Kind == "" {
		out.Kind = "sandbox"
	}
	s.mu.Lock()
	_, you := s.driving[d.Id]
	s.mu.Unlock()
	out.Driver = "none"
	if d.Run != "" {
		if r, err := s.q.GetRun(ctx, d.Run); err == nil {
			out.Thread = r.ThreadID
			out.DriverHarness = r.Harness
			if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
				out.ThreadTitle, out.Title = t.Title, t.Title
			}
			if out.State != "off" && (r.State == "running" || r.State == "starting") {
				out.Driver = "agent"
			}
		}
	}
	if you {
		out.Driver, out.DriverHarness = "you", ""
	}
	if out.Title == "" {
		out.Title = map[string]string{"host": "Real screen"}[out.Kind]
		if out.Title == "" {
			out.Title = "Sandbox"
		}
	}
	return out
}

// desktopList is every desktop of one computer, or of every computer: the standing sandbox (off until opened) where
// the computer runs desktops, and the agents' own.
func (s *Server) desktopList(ctx context.Context, machine string) ([]*pb.Desktop, error) {
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	var out []*pb.Desktop
	for _, m := range ms {
		if (machine != "" && m.ID != machine) || m.Status != "approved" {
			continue
		}
		s.mu.Lock()
		var mine []*pb.Desktop
		for _, d := range s.desks {
			if d.Machine == m.ID {
				mine = append(mine, d)
			}
		}
		standing := s.desks[standingID(m.ID)]
		s.mu.Unlock()
		if standing == nil && factsOf(m).Desktops {
			out = append(out, s.desktopView(ctx, &pb.Desktop{Id: standingID(m.ID), Machine: m.ID, Kind: "sandbox", Standing: true, State: "off"}))
		}
		slices.SortFunc(mine, func(a, b *pb.Desktop) int {
			if a.Standing != b.Standing {
				if a.Standing {
					return -1
				}
				return 1
			}
			return strings.Compare(a.Id, b.Id)
		})
		for _, d := range mine {
			out = append(out, s.desktopView(ctx, d))
		}
	}
	return out, nil
}

// desktopOpen boots a computer's standing sandbox. Its real screen waits for the host-screen switch.
func (s *Server) desktopOpen(ctx context.Context, who auth.Identity, machine, kind string) (*pb.Desktop, error) {
	if kind == "" {
		kind = "sandbox"
	}
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil || m.Status != "approved" {
		return nil, wire.Errf("not_found", "no such computer")
	}
	if kind == "host" {
		return nil, wire.Errf("forbidden", "turn on the real screen for %s in Machines first", m.Name)
	}
	if kind != "sandbox" {
		return nil, bad("kind is sandbox or host")
	}
	if !factsOf(m).Desktops {
		return nil, wire.Errf("unavailable", "%s does not run desktops: it needs Docker or Podman and the sandbox", m.Name)
	}
	d := s.daemonFor(m.ID)
	if d == nil {
		return nil, wire.Errf("unavailable", "the computer is offline")
	}
	id := standingID(m.ID)
	s.mu.Lock()
	cur := s.desks[id]
	if cur == nil || cur.State == "off" {
		cur = &pb.Desktop{Id: id, Machine: m.ID, Kind: "sandbox", Standing: true, State: "booting"}
		s.desks[id] = cur
	}
	s.mu.Unlock()
	if err := d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: m.ID, Kind: kind, Desktop: id}}}); err != nil {
		return nil, wire.Errf("unavailable", "the computer is offline")
	}
	s.audit(ctx, who.UserID, "desktop.open", map[string]string{"desktop": id, "machine": m.Name})
	v := s.desktopView(ctx, cur)
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "desktop:" + id, Kind: "desktop.changed", Body: &pb.StreamEvent_DesktopChanged{DesktopChanged: &pb.DesktopChanged{Desktop: v, Reason: "opened"}}})
	return v, nil
}

// desktopClose stops a desktop now: the standing one keeps its home for the next open.
func (s *Server) desktopClose(ctx context.Context, who auth.Identity, id string) error {
	machine, _, err := s.deskWhere(ctx, id)
	if err != nil {
		return err
	}
	d := s.daemonFor(machine)
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	s.audit(ctx, who.UserID, "desktop.close", map[string]string{"desktop": id})
	return d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_DesktopClose{DesktopClose: &pb.DesktopClose{Desktop: id}}})
}

// desktopReport is a daemon telling where one of its desktops stands. An off agent desktop is dropped.
func (s *Server) desktopReport(ctx context.Context, d *daemonSess, in *pb.Desktop) {
	if in == nil || in.Id == "" {
		return
	}
	machine, _, err := s.deskWhere(ctx, in.Id)
	if err != nil || machine != d.id {
		return
	}
	in.Machine = machine
	s.mu.Lock()
	prev := s.desks[in.Id]
	if in.State == "off" && !in.Standing {
		delete(s.desks, in.Id)
	} else {
		s.desks[in.Id] = in
	}
	var released bool
	if in.State == "off" {
		_, released = s.driving[in.Id]
		delete(s.driving, in.Id)
		if t := s.handBack[in.Id]; t != nil {
			t.Stop()
			delete(s.handBack, in.Id)
		}
	}
	s.mu.Unlock()
	reason := ""
	switch {
	case in.State == "off":
		reason = "closed"
	case prev == nil || prev.State == "off":
		reason = "opened"
	case prev.State != in.State || prev.Width != in.Width || prev.Height != in.Height:
		reason = "opened"
	}
	if reason == "" && !released {
		return
	}
	if reason == "" {
		reason = "driver"
	}
	s.desktopChanged(ctx, in, reason)
}

func (s *Server) desktopChanged(ctx context.Context, d *pb.Desktop, reason string) {
	v := s.desktopView(ctx, d)
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "desktop:" + d.Id, Kind: "desktop.changed", Body: &pb.StreamEvent_DesktopChanged{DesktopChanged: &pb.DesktopChanged{Desktop: v, Reason: reason}}})
}

// deskOf is the desktop a key names, as last reported (or a stand-in for an agent's that has not reported yet).
func (s *Server) deskOf(key, machine, run string) *pb.Desktop {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.desks[key]; d != nil {
		return d
	}
	return &pb.Desktop{Id: key, Machine: machine, Kind: "sandbox", Standing: strings.HasPrefix(key, "sandbox:"), Run: run, State: "off"}
}

// watch is an app watching a screen: the LiveKit room token when the broker has LiveKit (full view, not thumbnails),
// else JPEG frames over the socket.
func (a *appSess) watch(ctx context.Context, w *pb.ScreenWatch) (*pb.Response, error) {
	s := a.s
	key := screenKey(w.Desktop, w.Run)
	if _, _, err := s.deskWhere(ctx, key); err != nil {
		return nil, err
	}
	s.mu.Lock()
	ws := s.watchers[key]
	if ws == nil {
		ws = map[*appSess]watchMode{}
		s.watchers[key] = ws
	}
	if w.On {
		ws[a] = watchMode{frames: !w.Thumb && (w.Frames || !s.liveKit()), thumb: w.Thumb}
	} else {
		delete(ws, a)
	}
	s.mu.Unlock()
	s.updateScreenWatch(ctx, key)
	if !w.On || w.Thumb || w.Frames || !s.liveKit() {
		return nil, nil
	}
	tok, err := s.roomToken(key, "viewer-"+a.id, false)
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_ScreenLive{ScreenLive: &pb.ScreenLive{Url: s.cfg.LiveKitURL, Token: tok, Room: roomOf(key)}}}, nil
}

// updateScreenWatch tells the desktop's daemon what its watchers want now.
func (s *Server) updateScreenWatch(ctx context.Context, key string) {
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return
	}
	s.mu.Lock()
	on, frames, thumb := false, false, false
	for _, m := range s.watchers[key] {
		if m.thumb {
			thumb = true
			continue
		}
		on, frames = true, frames || m.frames
	}
	s.mu.Unlock()
	d := s.daemonFor(machine)
	if d == nil {
		return
	}
	w := &pb.ScreenWatch{Run: run, Desktop: key, On: on, Frames: frames, Thumb: thumb}
	if on && s.liveKit() {
		if tok, err := s.roomToken(key, "computer-"+machine, true); err == nil {
			w.LivekitUrl, w.LivekitToken = s.cfg.LiveKitURL, tok
		}
	}
	_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: w}})
}

// relayFrame hands a daemon's frame to the apps watching that desktop: thumbnails to thumbnail watchers, full frames
// to the rest. A cover still becomes the thread's cover.
func (s *Server) relayFrame(ctx context.Context, f *pb.ScreenFrame) {
	if f.Cover {
		s.keepCover(ctx, f)
		return
	}
	key := screenKey(f.Desktop, f.Run)
	s.mu.Lock()
	var to []*appSess
	for a, m := range s.watchers[key] {
		if m.thumb == f.Thumb {
			to = append(to, a)
		}
	}
	s.mu.Unlock()
	for _, a := range to {
		_ = a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenFrame{ScreenFrame: f}})
	}
}

// screenControl makes you the driver (an agent's actions wait until you hand back) or hands back. background starts
// the 120 s hand-back.
func (s *Server) screenControl(ctx context.Context, a *appSess, c *pb.ScreenControl) error {
	key := screenKey(c.Desktop, c.Run)
	machine, run, err := s.deskWhere(ctx, key)
	if err != nil {
		return err
	}
	d := s.daemonFor(machine)
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	if c.Background {
		s.mu.Lock()
		_, yours := s.driving[key]
		s.mu.Unlock()
		if yours {
			s.startHandBack(key)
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
func (s *Server) drive(ctx context.Context, d *daemonSess, key, run, machine string, you, changed bool, reason string) error {
	if run != "" {
		if r, err := s.q.GetRun(ctx, run); err == nil {
			driving := "agent"
			if you {
				driving = "you"
			}
			s.emit(ctx, eventlog.ThreadStream(r.ThreadID), &pb.StreamEvent{Id: r.ID + ":screen", Body: &pb.StreamEvent_Screen{Screen: &pb.ScreenInfo{Run: run, Live: true, Driving: driving}}})
		}
	}
	if changed {
		s.desktopChanged(ctx, s.deskOf(key, machine, run), reason)
	}
	return d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run, Desktop: key, Action: map[bool]string{true: "take_over", false: "hand_back"}[you]}}})
}

// startHandBack hands a desktop back after handBackAfter unless you take it again first.
func (s *Server) startHandBack(key string) {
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
		if d := s.daemonFor(machine); d != nil {
			_ = s.drive(ctx, d, key, run, machine, false, true, "timeout")
		}
	})
}

// screenInput is your input while you drive.
func (s *Server) screenInput(ctx context.Context, a *appSess, in *pb.ScreenInput) error {
	key := screenKey(in.Desktop, in.Run)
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
	d := s.daemonFor(machine)
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	in.Desktop, in.Run = key, run
	return d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ScreenInput{ScreenInput: in}})
}

// desktopsGone: a computer went offline, so its desktops are off until it reports them again.
func (s *Server) desktopsGone(ctx context.Context, machine string) {
	s.mu.Lock()
	var gone []*pb.Desktop
	for id, d := range s.desks {
		if d.Machine != machine {
			continue
		}
		delete(s.desks, id)
		delete(s.driving, id)
		if t := s.handBack[id]; t != nil {
			t.Stop()
			delete(s.handBack, id)
		}
		off := &pb.Desktop{Id: d.Id, Machine: d.Machine, Kind: d.Kind, Standing: d.Standing, Run: d.Run, State: "off"}
		gone = append(gone, off)
	}
	s.mu.Unlock()
	for _, d := range gone {
		s.desktopChanged(ctx, d, "closed")
	}
}
