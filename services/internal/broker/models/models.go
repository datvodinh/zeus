// Package models is the model catalog: each harness's models as its own CLI lists them on a machine.
package models

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/common/wire"
)

// Host is what models needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	// MachineWith is an online, approved machine that has the harness (that machine only, when set).
	MachineWith(ctx context.Context, harness, only string) *fleet.Machine
	// Keeper is the computer that keeps the harness's shared sign-in, or "".
	Keeper(ctx context.Context, harness string) string
	// ProviderOf is the provider a harness's model comes from.
	ProviderOf(harness, model string) string
}

// Service keeps the catalog and the probes running.
type Service struct {
	q      *store.Queries
	lease  *lease.Leaser
	logger *slog.Logger
	host   Host

	mu sync.Mutex
	// probes are the model-list probes running, by harness, since when.
	probes map[string]time.Time
}

func New(q *store.Queries, leaser *lease.Leaser, logger *slog.Logger, host Host) *Service {
	return &Service{q: q, lease: leaser, logger: logger, host: host, probes: map[string]time.Time{}}
}

var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

func bad(format string, a ...any) error { return wire.Errf("bad_request", format, a...) }

// The model catalog: each harness's models as its own CLI lists them on a machine, signed in as runs are. Nothing
// here names a model. The broker keeps the last list per harness, asks a machine again when a picker finds it
// missing or old or you ask, and says on the fleet stream when it changed (models.updated), so pickers update in
// place.

// Harnesses are the harnesses whose CLI lists models.
var Harnesses = []string{"claude-code", "codex", "opencode", "gemini-cli", "grok-build"}

const (
	// modelsFresh is how long a list is shown without asking the CLI again.
	modelsFresh = time.Hour
	// probeWait is how long a probe may run before another machine is asked.
	probeWait = 3 * time.Minute
)

func modelsKey(h string) string { return "models:" + h }

// catalog is the stored list for a harness, or nil.
func (s *Service) catalog(ctx context.Context, h string) *pb.Models {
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

// List answers models.list: the stored list at once (refreshing when a probe runs), probing when it is old,
// missing or you asked. With no list and no computer to ask, error is "offline".
func (s *Service) List(ctx context.Context, h string, refresh bool) (*pb.Models, error) {
	if !slices.Contains(Harnesses, h) {
		return nil, bad("%q has no model list", h)
	}
	m := s.catalog(ctx, h)
	if m == nil {
		m = &pb.Models{Harness: h}
	}
	// A failed probe is shown with its reason until you ask again (Retry) or it is old.
	if refresh || (len(m.Models) == 0 && m.Error == "") || time.Since(time.UnixMilli(m.FetchedMs)) > modelsFresh {
		if s.Probe(ctx, h, "") {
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

func (s *Service) probeRunning(h string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.probes[h]
	return ok && time.Since(at) < probeWait
}

// Probe asks one online machine with the harness to list its models; only (when set) that machine. It
// reports whether a probe is running.
func (s *Service) Probe(ctx context.Context, h, only string) bool {
	if s.probeRunning(h) {
		return true
	}
	var d *fleet.Machine
	if keeper := s.host.Keeper(ctx, h); only == "" && keeper != "" {
		// The computer that keeps the harness's sign-in lists signed in as runs are.
		d = s.host.MachineWith(ctx, h, keeper)
	}
	if d == nil {
		d = s.host.MachineWith(ctx, h, only)
	}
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
	s.probes[h] = time.Now()
	s.mu.Unlock()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_ModelsProbe{ModelsProbe: &pb.ModelsProbe{Harness: h, Login: g.Login, Env: env}}}); err != nil {
		s.probeDone(h)
		return false
	}
	s.host.Audit(ctx, d.ID, "models.probe", map[string]string{"harness": h, "login": g.Login})
	return true
}

func (s *Service) probeDone(h string) {
	s.mu.Lock()
	delete(s.probes, h)
	s.mu.Unlock()
}

// Report stores what a machine's CLI listed and says so on the fleet stream when the list changed. A failed
// probe keeps the last good list and only records why.
func (s *Service) Report(ctx context.Context, d *fleet.Machine, r *pb.ModelsReport) error {
	nu := r.GetModels()
	if nu == nil || !slices.Contains(Harnesses, nu.Harness) {
		return bad("models report without a harness")
	}
	s.probeDone(nu.Harness)
	nu.MachineName, nu.Refreshing = d.Name, false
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

func (s *Service) putCatalog(ctx context.Context, m *pb.Models, changed bool) error {
	b, err := jsonOut.Marshal(m)
	if err != nil {
		return err
	}
	if err := s.q.PutSetting(ctx, store.PutSettingParams{Key: modelsKey(m.Harness), Value: b}); err != nil {
		return err
	}
	if changed {
		s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{
			Id: "models:" + m.Harness, Kind: "models.updated",
			Body: &pb.StreamEvent_ModelsUpdated{ModelsUpdated: &pb.ModelsUpdated{Harness: m.Harness}},
		})
	}
	return nil
}

// Lists says whether the harness's last list has the model.
func (s *Service) Lists(ctx context.Context, h, id string) bool {
	m := s.catalog(ctx, h)
	return m != nil && slices.ContainsFunc(m.Models, func(x *pb.ModelInfo) bool { return x.Id == id })
}

// Fits says whether a running thread can move to the model: one its harness's CLI lists (when it has listed),
// and for a harness that takes any provider, one of the thread's provider.
func (s *Service) Fits(ctx context.Context, h, provider, id string) bool {
	if h == "opencode" && provider != "" && s.host.ProviderOf(h, id) != provider {
		return false
	}
	if m := s.catalog(ctx, h); m != nil && len(m.Models) > 0 {
		return s.Lists(ctx, h, id)
	}
	return true
}

// ForRun is the model a run starts on: the thread's, unless its harness's CLI no longer lists it; then the CLI's
// default, said once in the thread's Details.
func (s *Service) ForRun(ctx context.Context, t store.Thread, h string) string {
	if t.Model == "" || s.Fits(ctx, h, "", t.Model) {
		return t.Model
	}
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{
		Id: "retired:" + t.ID + ":" + t.Model, Visibility: "details",
		Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: t.Model + " is no longer listed; running on the default"}},
	})
	return ""
}
