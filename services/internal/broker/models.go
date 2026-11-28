package broker

import (
	"context"
	"errors"
	"slices"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/lease"
	"google.golang.org/protobuf/proto"
)

// The model catalog: each harness's models as its own CLI lists them on a machine, signed in as runs are. Nothing
// here names a model. The broker keeps the last list per harness, asks a machine again when a picker finds it
// missing or old or you ask, and says on the fleet stream when it changed (models.updated), so pickers update in
// place.

// modelHarnesses are the harnesses whose CLI lists models.
var modelHarnesses = []string{"claude-code", "codex", "opencode", "gemini-cli", "grok-build"}

const (
	// modelsFresh is how long a list is shown without asking the CLI again.
	modelsFresh = time.Hour
	// probeWait is how long a probe may run before another machine is asked.
	probeWait = 3 * time.Minute
)

func modelsKey(h string) string { return "models:" + h }

// catalog is the stored list for a harness, or nil.
func (s *Server) catalog(ctx context.Context, h string) *pb.Models {
	b, err := s.q.GetSetting(ctx, modelsKey(h))
	if err != nil {
		return nil
	}
	m := &pb.Models{}
	if jsonIn.Unmarshal(b, m) != nil {
		return nil
	}
	return m
}

// modelsList answers models.list: the stored list at once (refreshing when a probe runs), probing when it is old,
// missing or you asked. With no list and no computer to ask, error is "offline".
func (s *Server) modelsList(ctx context.Context, h string, refresh bool) (*pb.Models, error) {
	if !slices.Contains(modelHarnesses, h) {
		return nil, bad("%q has no model list", h)
	}
	m := s.catalog(ctx, h)
	if m == nil {
		m = &pb.Models{Harness: h}
	}
	// A failed probe is shown with its reason until you ask again (Retry) or it is old.
	if refresh || (len(m.Models) == 0 && m.Error == "") || time.Since(time.UnixMilli(m.FetchedMs)) > modelsFresh {
		if s.probeModels(ctx, h, "") {
			m.Refreshing = true
		} else if len(m.Models) == 0 && m.Error == "" {
			m.Error = "offline"
		}
	}
	if s.probeRunning(h) {
		m.Refreshing = true
	}
	return m, nil
}

func (s *Server) probeRunning(h string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.modelProbes[h]
	return ok && time.Since(at) < probeWait
}

// probeModels asks one online machine with the harness to list its models; only (when set) that machine. It
// reports whether a probe is running.
func (s *Server) probeModels(ctx context.Context, h, only string) bool {
	if s.probeRunning(h) {
		return true
	}
	d := s.machineWith(ctx, h, only)
	if d == nil {
		return false
	}
	g, err := s.lease.ModelLogin(ctx, h, "", false)
	if err != nil && !errors.Is(err, lease.ErrNoLogin) {
		s.logger.Warn("models probe login", "harness", h, "err", err)
		return false
	}
	env := g.Env
	if h == "claude-code" && g.Login == "api_key" {
		// Claude Code takes the key only through its key helper; the list does not need it.
		env = nil
	}
	if h == "opencode" {
		env = s.lease.ProviderKeys(ctx)
	}
	s.mu.Lock()
	if s.modelProbes == nil {
		s.modelProbes = map[string]time.Time{}
	}
	s.modelProbes[h] = time.Now()
	s.mu.Unlock()
	if err := d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_ModelsProbe{ModelsProbe: &pb.ModelsProbe{Harness: h, Login: g.Login, Env: env}}}); err != nil {
		s.probeDone(h)
		return false
	}
	s.audit(ctx, d.id, "models.probe", map[string]string{"harness": h, "login": g.Login})
	return true
}

func (s *Server) probeDone(h string) {
	s.mu.Lock()
	delete(s.modelProbes, h)
	s.mu.Unlock()
}

// machineWith is an online machine that has the harness (that machine only, when set).
func (s *Server) machineWith(ctx context.Context, h, only string) *daemonSess {
	s.mu.Lock()
	var ds []*daemonSess
	for id, d := range s.daemons {
		if only == "" || id == only {
			ds = append(ds, d)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(ds, func(a, b *daemonSess) int {
		if a.id < b.id {
			return -1
		}
		return 1
	})
	for _, d := range ds {
		m, err := s.q.GetMachine(ctx, d.id)
		if err != nil || m.Status != "approved" {
			continue
		}
		if slices.Contains(usableHarnesses(m, factsOf(m).Harnesses, nil), h) {
			return d
		}
	}
	return nil
}

// modelsReport stores what a machine's CLI listed and says so on the fleet stream when the list changed. A failed
// probe keeps the last good list and only records why.
func (s *Server) modelsReport(ctx context.Context, d *daemonSess, r *pb.ModelsReport) error {
	nu := r.GetModels()
	if nu == nil || !slices.Contains(modelHarnesses, nu.Harness) {
		return bad("models report without a harness")
	}
	s.probeDone(nu.Harness)
	nu.MachineName, nu.Refreshing = d.name, false
	old := s.catalog(ctx, nu.Harness)
	if nu.Error != "" && old != nil && len(old.Models) > 0 {
		old.Error, old.Refreshing = nu.Error, false
		nu = old
	}
	if old != nil && proto.Equal(&pb.Models{Models: old.Models, Error: old.Error, CliVersion: old.CliVersion, Login: old.Login},
		&pb.Models{Models: nu.Models, Error: nu.Error, CliVersion: nu.CliVersion, Login: nu.Login}) {
		old.FetchedMs, old.MachineName = nu.FetchedMs, nu.MachineName
		nu = old
		return s.putCatalog(ctx, nu, false)
	}
	return s.putCatalog(ctx, nu, true)
}

func (s *Server) putCatalog(ctx context.Context, m *pb.Models, changed bool) error {
	b, err := jsonOut.Marshal(m)
	if err != nil {
		return err
	}
	if err := s.q.PutSetting(ctx, store.PutSettingParams{Key: modelsKey(m.Harness), Value: b}); err != nil {
		return err
	}
	if changed {
		s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "models:" + m.Harness, Kind: "models.updated",
			Body: &pb.StreamEvent_ModelsUpdated{ModelsUpdated: &pb.ModelsUpdated{Harness: m.Harness}}})
	}
	return nil
}

// listsModel says whether the harness's last list has the model.
func (s *Server) listsModel(ctx context.Context, h, id string) bool {
	m := s.catalog(ctx, h)
	return m != nil && slices.ContainsFunc(m.Models, func(x *pb.ModelInfo) bool { return x.Id == id })
}

// modelFits says whether a running thread can move to the model: one its harness's CLI lists (when it has listed),
// and for a harness that takes any provider, one of the thread's provider.
func (s *Server) modelFits(ctx context.Context, h, provider, id string) bool {
	if h == "opencode" && provider != "" && providerOf(h, id) != provider {
		return false
	}
	if m := s.catalog(ctx, h); m != nil && len(m.Models) > 0 {
		return s.listsModel(ctx, h, id)
	}
	return true
}

// runModel is the model a run starts on: the thread's, unless its harness's CLI no longer lists it; then the CLI's
// default, said once in the thread's Details.
func (s *Server) runModel(ctx context.Context, t store.Thread, h string) string {
	if t.Model == "" || s.modelFits(ctx, h, "", t.Model) {
		return t.Model
	}
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "retired:" + t.ID + ":" + t.Model, Visibility: "details",
		Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: t.Model + " is no longer listed; running on the default"}}})
	return ""
}
