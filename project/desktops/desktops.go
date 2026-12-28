package desktops

import (
	"context"
	"slices"
	"strings"

	"example.com/app/shared/common/who"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Desktops (contract section 14, docs/product/infrastructure/desktops.md): an agent's own desktop (run:<run>) is only
// watched by a person; the real screen (host:<machine>) is the only one a person takes over, since an agent's sandbox
// is its working state and the remote desktop is where a person drives a worker.

// watchMode is what one app watches a screen for: JPEG frames, or 1 fps thumbnails.
type watchMode struct{ thumb bool }

func HostID(machine string) string { return "host:" + machine }

// agentDesktop refuses a person's control of a screen that is an agent's sandbox, not a real screen.
func agentDesktop() error {
	return &wire.Error{Code: "forbidden", Message: "an agent's desktop is only watched; take control of a machine's real screen instead", Reason: "agent_desktop"}
}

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
		return wire.Missing(err, "no such machine")
	}
	if !s.host.Facts(m).HostOn {
		return &wire.Error{Code: "forbidden", Message: "turn on the real screen for " + m.Name + " in Machines first", Reason: "host_off"}
	}
	return nil
}

// LendHost gives a computer thread's run the real screen where agents may use it and no other agent has it: when the task
// needs it, or when the machine can give the agent no desktop of its own.
func (s *Service) LendHost(ctx context.Context, machine, run string, needed bool) string {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return ""
	}
	if f := s.host.Facts(m); !f.AgentsOnHost || f.Desktops && !needed {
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
		if r, _, err := s.host.Run(ctx, other); err == nil && (r.State == "running" || r.State == "starting") {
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

// deskWhere finds a desktop's computer, and its run for an agent's desktop. Only for one that has not reported yet it
// asks the project, which may be away.
func (s *Service) deskWhere(ctx context.Context, key string) (machine, run string, err error) {
	kind, id, _ := strings.Cut(key, ":")
	s.mu.Lock()
	d := s.desks[key]
	s.mu.Unlock()
	switch kind {
	case "run":
		if d != nil {
			return d.Machine, id, nil
		}
		r, _, err := s.host.Run(ctx, id)
		if err != nil {
			return "", "", wire.Missing(err, "no such run")
		}
		return pgval.Text(r.MachineID), r.ID, nil
	case "host":
		if _, err := s.q.GetMachine(ctx, id); err != nil {
			return "", "", wire.Missing(err, "no such machine")
		}
		return id, d.GetRun(), nil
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
		if r, t, err := s.host.Run(ctx, d.Run); err == nil {
			out.Thread = r.ThreadID
			out.DriverHarness = r.Harness
			if t.ID != "" {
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

// desktopList is every desktop of one computer, or of every computer: its real screen where its daemon can show it,
// then the agents' own.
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
		host := s.desks[HostID(m.ID)]
		s.mu.Unlock()
		if host == nil && s.host.Facts(m).HostScreen {
			mine = append(mine, &pb.Desktop{Id: HostID(m.ID), Machine: m.ID, Kind: "host", Standing: true, State: "off"})
		}
		rank := func(d *pb.Desktop) int {
			if d.Kind == "host" {
				return 0
			}
			return 1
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

// desktopOpen shows a computer's real screen once you turned it on. There is no standing sandbox to open: an agent's
// boots at its first computer call.
func (s *Service) Open(ctx context.Context, who who.Identity, machine, kind string) (*pb.Desktop, error) {
	if kind == "" {
		kind = "host"
	}
	if kind != "host" {
		return nil, bad("kind is host: an agent's sandbox opens at its first computer call")
	}
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil || m.Status != "approved" {
		return nil, wire.Missing(err, "no such machine")
	}
	if !s.host.Facts(m).HostScreen {
		return nil, wire.Errf("unavailable", "%s cannot show its real screen: it was started without -host-screen", m.Name)
	}
	id := HostID(m.ID)
	if err := s.hostReady(ctx, id); err != nil {
		return nil, err
	}
	d := s.online.Get(m.ID)
	if d == nil {
		return nil, wire.Errf("unavailable", "the machine is offline")
	}
	s.mu.Lock()
	was := s.desks[id]
	cur := was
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
		s.unbook(id, cur, was)
		return nil, wire.Errf("unavailable", "the machine is offline")
	}
	s.host.Audit(ctx, who.UserID, "desktop.open", map[string]string{"desktop": id, "machine": m.Name})
	return s.desktopChanged(ctx, cur, "opened"), nil
}

// unbook puts a desk back as it was when the open that marked it booting never reached its computer.
func (s *Service) unbook(id string, booting, was *pb.Desktop) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.desks[id] != booting || booting == was {
		return
	}
	if was == nil {
		delete(s.desks, id)
		return
	}
	s.desks[id] = was
}

// desktopClose stops a desktop now.
func (s *Service) Close(ctx context.Context, who who.Identity, id string) error {
	machine, _, err := s.deskWhere(ctx, id)
	if err != nil {
		return err
	}
	d := s.online.Get(machine)
	if d == nil {
		return wire.Errf("unavailable", "the machine is offline")
	}
	s.host.Audit(ctx, who.UserID, "desktop.close", map[string]string{"desktop": id})
	return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_DesktopClose{DesktopClose: &pb.DesktopClose{Desktop: id}}})
}

// Report is a daemon telling where one of its desktops stands. An off agent desktop is dropped. It fails while the
// project of the run on it is away, and the daemon says it again.
func (s *Service) Report(ctx context.Context, d *computers.Machine, in *pb.Desktop) error {
	if in == nil || in.Id == "" {
		return nil
	}
	machine, _, err := s.deskWhere(ctx, in.Id)
	if err != nil || machine != d.ID {
		return err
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
	case prev != nil && prev.Run != in.Run && in.State != "off":
		reason = "driver"
	case in.State == "off":
		reason = "closed"
	case prev == nil || prev.State == "off":
		reason = "opened"
	case prev.State != in.State || prev.Width != in.Width || prev.Height != in.Height:
		reason = "opened"
	}
	if reason == "" && released {
		reason = "driver"
	}
	if reason != "" {
		s.desktopChanged(ctx, in, reason)
	}
	if in.State != "off" {
		// Whoever watches it may have come before it, or its daemon may be another than the one that was told.
		s.UpdateWatch(ctx, in.Id)
	}
	return nil
}

// desktopChanged tells every app where a desk stands now, and a desk the broker no longer holds is off: a daemon's
// report may have landed since d was read, and an older copy sent last would leave apps showing it for good.
func (s *Service) desktopChanged(ctx context.Context, d *pb.Desktop, reason string) *pb.Desktop {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()
	s.mu.Lock()
	if now := s.desks[d.Id]; now != nil {
		d = now
	} else if d.State != "off" {
		d = proto.CloneOf(d)
		d.State = "off"
	}
	s.mu.Unlock()
	v := s.desktopView(ctx, d)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "desktop:" + d.Id, Kind: "desktop.changed", Body: &pb.StreamEvent_DesktopChanged{DesktopChanged: &pb.DesktopChanged{Desktop: v, Reason: reason}}})
	return v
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
	return &pb.Desktop{Id: key, Machine: machine, Kind: kind, Standing: kind == "host", Run: run, State: "off"}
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
