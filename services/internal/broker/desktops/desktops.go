package desktops

import (
	"context"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/common/wire"
)

// Desktops (contract section 14): every computer that runs sandbox desktops has a standing one (sandbox:<machine>)
// you open from Machines, and each agent on it gets its own (run:<run>), booted at its first computer_* call. A
// computer whose daemon can show its real screen also lists host:<machine>, which opens only once you turn it on with
// your passkey; with a second switch, a computer thread there drives it instead of a sandbox, and run:<run> then
// names the real screen. Screens are watched, taken over and driven by desktop id; a run id still names its own.

// watchMode is what one app watches a screen for: the LiveKit track (neither), JPEG frames, or 1 fps thumbnails.
type watchMode struct{ frames, thumb bool }

func standingID(machine string) string { return "sandbox:" + machine }
func HostID(machine string) string     { return "host:" + machine }

// physKey is the desktop a key really is: the run lent the real screen watches and drives host:<machine>.
func (s *Service) PhysKey(key string) string {
	run, ok := strings.CutPrefix(key, "run:")
	if !ok {
		return key
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, d := range s.desks {
		if d.Kind == "host" && d.Run == run {
			return id
		}
	}
	return key
}

// hostReady refuses the real screen while it is off for its computer.
func (s *Service) hostReady(ctx context.Context, key string) error {
	machine, ok := strings.CutPrefix(key, "host:")
	if !ok {
		return nil
	}
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return wire.Errf("not_found", "no such computer")
	}
	if !s.host.Facts(m).HostOn {
		return &wire.Error{Code: "forbidden", Message: "turn on the real screen for " + m.Name + " in Machines first", Reason: "host_off"}
	}
	return nil
}

// lendHost gives a computer thread's run the real screen when you let agents use it and no other agent has it.
func (s *Service) LendHost(ctx context.Context, machine, run string) string {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil || !s.host.Facts(m).AgentsOnHost {
		return ""
	}
	key := HostID(machine)
	s.mu.Lock()
	cur := s.desks[key]
	other := ""
	if cur != nil && cur.Run != run {
		other = cur.Run
	}
	s.mu.Unlock()
	if other != "" {
		if r, err := s.q.GetRun(ctx, other); err == nil && (r.State == "running" || r.State == "starting") {
			return ""
		}
	}
	s.mu.Lock()
	lent := &pb.Desktop{Id: key, Machine: machine, Kind: "host", Standing: true, State: "off", Run: run}
	if cur := s.desks[key]; cur != nil {
		lent = proto.CloneOf(cur)
		lent.Run = run
	}
	s.desks[key] = lent
	s.mu.Unlock()
	s.desktopChanged(ctx, lent, "driver")
	s.UpdateWatch(ctx, key)
	return key
}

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
func (s *Service) deskWhere(ctx context.Context, key string) (machine, run string, err error) {
	kind, id, _ := strings.Cut(key, ":")
	switch kind {
	case "run":
		r, err := s.q.GetRun(ctx, id)
		if err != nil {
			return "", "", wire.Errf("not_found", "no such run")
		}
		return pgval.Text(r.MachineID), r.ID, nil
	case "sandbox", "host":
		if _, err := s.q.GetMachine(ctx, id); err != nil {
			return "", "", wire.Errf("not_found", "no such computer")
		}
		if kind == "host" {
			s.mu.Lock()
			if d := s.desks[key]; d != nil {
				run = d.Run
			}
			s.mu.Unlock()
		}
		return id, run, nil
	}
	return "", "", wire.Errf("not_found", "no such desktop")
}

// desktopView is a desktop with who drives it now and the thread on it.
func (s *Service) desktopView(ctx context.Context, d *pb.Desktop) *pb.Desktop {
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
// the computer runs desktops, its real screen where its daemon can show it, and the agents' own.
func (s *Service) List(ctx context.Context, machine string) ([]*pb.Desktop, error) {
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
		standing, host := s.desks[standingID(m.ID)], s.desks[HostID(m.ID)]
		s.mu.Unlock()
		f := s.host.Facts(m)
		if standing == nil && f.Desktops {
			mine = append(mine, &pb.Desktop{Id: standingID(m.ID), Machine: m.ID, Kind: "sandbox", Standing: true, State: "off"})
		}
		if host == nil && f.HostScreen {
			mine = append(mine, &pb.Desktop{Id: HostID(m.ID), Machine: m.ID, Kind: "host", Standing: true, State: "off"})
		}
		rank := func(d *pb.Desktop) int {
			switch {
			case d.Kind == "host":
				return 1
			case d.Standing:
				return 0
			}
			return 2
		}
		slices.SortFunc(mine, func(a, b *pb.Desktop) int {
			if ra, rb := rank(a), rank(b); ra != rb {
				return ra - rb
			}
			return strings.Compare(a.Id, b.Id)
		})
		for _, d := range mine {
			out = append(out, s.desktopView(ctx, d))
		}
	}
	return out, nil
}

// desktopOpen boots a computer's standing sandbox, or shows its real screen once you turned that on.
func (s *Service) Open(ctx context.Context, who auth.Identity, machine, kind string) (*pb.Desktop, error) {
	if kind == "" {
		kind = "sandbox"
	}
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil || m.Status != "approved" {
		return nil, wire.Errf("not_found", "no such computer")
	}
	f := s.host.Facts(m)
	id := standingID(m.ID)
	switch kind {
	case "host":
		if !f.HostScreen {
			return nil, wire.Errf("unavailable", "%s cannot show its real screen: its daemon runs without -host-screen", m.Name)
		}
		id = HostID(m.ID)
		if err := s.hostReady(ctx, id); err != nil {
			return nil, err
		}
	case "sandbox":
		if !f.Desktops {
			return nil, wire.Errf("unavailable", "%s does not run desktops: it needs Docker or Podman and the sandbox", m.Name)
		}
	default:
		return nil, bad("kind is sandbox or host")
	}
	d := s.online.Get(m.ID)
	if d == nil {
		return nil, wire.Errf("unavailable", "the computer is offline")
	}
	s.mu.Lock()
	cur := s.desks[id]
	if cur == nil || cur.State == "off" {
		run := ""
		if cur != nil {
			run = cur.Run
		}
		cur = &pb.Desktop{Id: id, Machine: m.ID, Kind: kind, Standing: true, State: "booting", Run: run}
		s.desks[id] = cur
	}
	s.mu.Unlock()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: m.ID, Kind: kind, Desktop: id}}}); err != nil {
		return nil, wire.Errf("unavailable", "the computer is offline")
	}
	s.host.Audit(ctx, who.UserID, "desktop.open", map[string]string{"desktop": id, "machine": m.Name})
	v := s.desktopView(ctx, cur)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "desktop:" + id, Kind: "desktop.changed", Body: &pb.StreamEvent_DesktopChanged{DesktopChanged: &pb.DesktopChanged{Desktop: v, Reason: "opened"}}})
	return v, nil
}

// desktopClose stops a desktop now: the standing one keeps its home for the next open.
func (s *Service) Close(ctx context.Context, who auth.Identity, id string) error {
	machine, _, err := s.deskWhere(ctx, id)
	if err != nil {
		return err
	}
	d := s.online.Get(machine)
	if d == nil {
		return wire.Errf("unavailable", "the computer is offline")
	}
	s.host.Audit(ctx, who.UserID, "desktop.close", map[string]string{"desktop": id})
	return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DesktopClose{DesktopClose: &pb.DesktopClose{Desktop: id}}})
}

// desktopReport is a daemon telling where one of its desktops stands. An off agent desktop is dropped.
func (s *Service) Report(ctx context.Context, d *fleet.Machine, in *pb.Desktop) {
	if in == nil || in.Id == "" {
		return
	}
	machine, _, err := s.deskWhere(ctx, in.Id)
	if err != nil || machine != d.ID {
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
	if in.Kind == "host" && (prev == nil || prev.Run != in.Run) {
		go s.UpdateWatch(context.WithoutCancel(ctx), in.Id)
	}
	reason := ""
	switch {
	case prev != nil && prev.Run != in.Run && in.State != "off":
		reason = "driver"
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

func (s *Service) desktopChanged(ctx context.Context, d *pb.Desktop, reason string) {
	v := s.desktopView(ctx, d)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "desktop:" + d.Id, Kind: "desktop.changed", Body: &pb.StreamEvent_DesktopChanged{DesktopChanged: &pb.DesktopChanged{Desktop: v, Reason: reason}}})
}

// deskOf is the desktop a key names, as last reported (or a stand-in for an agent's that has not reported yet).
func (s *Service) deskOf(key, machine, run string) *pb.Desktop {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.desks[key]; d != nil {
		return d
	}
	kind := "sandbox"
	if strings.HasPrefix(key, "host:") {
		kind = "host"
	}
	return &pb.Desktop{Id: key, Machine: machine, Kind: kind, Standing: kind == "host" || strings.HasPrefix(key, "sandbox:"), Run: run, State: "off"}
}

// desktopsGone: a computer went offline, so its desktops are off until it reports them again.
func (s *Service) MachineGone(ctx context.Context, machine string) {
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
