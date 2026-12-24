package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"encoding/pem"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/common/sealbox"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Daemons serves the daemon socket: a paired computer's hello, its heartbeats and its requests, routed to the features.
type Daemons struct {
	cfg      DaemonConfig
	q        *store.Queries
	ca       *pairing.CA
	online   *computers.Online
	pairing  *fleet.Pairing
	installs *fleet.Installs
	logger   *slog.Logger
	host     DaemonHost
	Parts
}

type DaemonConfig struct {
	HeartbeatEvery time.Duration
	OfflineAfter   time.Duration
	// MoveAfter is how long a computer may be gone before its runs move.
	MoveAfter time.Duration
}

// DaemonHost is what the daemon socket needs from the rest of the broker.
type DaemonHost interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
	Audit(ctx context.Context, actor, action string, detail any)
}

func NewDaemons(cfg DaemonConfig, q *store.Queries, ca *pairing.CA, online *computers.Online, pair *fleet.Pairing, installs *fleet.Installs, logger *slog.Logger,
	parts Parts, host DaemonHost,
) *Daemons {
	return &Daemons{cfg: cfg, q: q, ca: ca, online: online, pairing: pair, installs: installs, logger: logger, host: host, Parts: parts}
}

// Serve: mutual TLS, then the nonce signed with the same key, then the session.
func (s *Daemons) Serve(w http.ResponseWriter, r *http.Request) {
	m, pub, code, why := s.pairing.CertMachine(r)
	if code != 0 {
		metrics.HelloRefused("certificate")
		http.Error(w, why, code)
		return
	}
	ctx := context.WithoutCancel(r.Context())
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	conn := wire.New(ws)
	d := computers.NewMachine(m.ID, m.Name, conn)
	nonce := pairing.NewNonce()
	// What a computer's project side sends through the tunnel keeps the order it was sent in: a message for a run
	// never passes the assignment that starts the run.
	conn.InOrder = func(req *pb.Request) bool { return req.GetHostFrame() != nil }
	conn.OnRequest = func(ctx context.Context, req *pb.Request) (*pb.Response, error) {
		if h, ok := req.Params.(*pb.Request_DaemonHello); ok {
			if err := pairing.Verify(pub, nonce, h.DaemonHello.Signature); err != nil {
				metrics.HelloRefused("signature")
				conn.Close("bad signature")
				return nil, wire.Errf("unauthorized", "bad signature")
			}
			res, err := s.hello(ctx, d, pub, h.DaemonHello)
			if err != nil {
				metrics.HelloRefused("error")
			}
			return res, err
		}
		// From the moment a computer is connected it can be asked, so from then on its answers are taken.
		if s.online.Get(d.ID) != d {
			return nil, wire.Errf("unauthorized", "hello first")
		}
		return s.handle(ctx, d, req)
	}
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		_ = conn.Push(sctx, &pb.Event{Kind: &pb.Event_Challenge{Challenge: &pb.Challenge{Nonce: nonce}}})
	}()
	_ = conn.Serve(sctx)
	s.gone(context.Background(), d)
}

func (s *Daemons) hello(ctx context.Context, d *computers.Machine, pub ed25519.PublicKey, h *pb.DaemonHello) (*pb.Response, error) {
	f := h.Facts
	if f == nil {
		f = &pb.Machine{}
	}
	m, err := s.q.GetMachine(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	old := computers.FactsOf(m)
	facts, _ := json.Marshal(computers.Facts{
		Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Secrets: old.Secrets, Capacity: old.Capacity,
		Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(), HostScripts: old.HostScripts, HostScreen: f.GetScreen().GetHost(), HostOn: old.HostOn,
		AgentsOnHost: old.AgentsOnHost, Commands: computers.CheckedCommands(m.Role, f.Commands),
		Hardware: computers.CheckedHardware(f.Hardware), Description: old.Description, Labels: old.Labels, Editor: f.Editor, Agents: f.Agents, Coordinators: f.Coordinators, SignIns: old.SignIns,
		SettingsSaid: computers.CheckedSettings(f.Settings),
		Remote:       f.GetScreen().GetRemote() != nil, RemoteCodecs: checkedCodecs(f.GetScreen().GetRemote().GetCodecs()), RemoteOn: old.RemoteOn,
		Snapshots: f.GetScreen().GetSnapshots().GetState() == "off", SnapshotsWhy: snapshotsWhy(f.GetScreen().GetSnapshots()), SnapshotsOn: old.SnapshotsOn, SnapshotsStillMs: old.SnapshotsStillMs,
	})
	_ = s.q.TouchMachine(ctx, store.TouchMachineParams{ID: d.ID, Version: h.Version, Facts: facts, Os: f.Os, Arch: f.Arch})
	cert, err := s.ca.ClientCert(d.ID, pub)
	if err != nil {
		return nil, err
	}
	if blk, _ := pem.Decode(cert); blk != nil && sealbox.CheckSig(pub, h.BoxKey, h.BoxSig) == nil {
		d.Box = &pb.BoxKey{Machine: d.ID, Cert: blk.Bytes, Key: h.BoxKey, Sig: h.BoxSig}
	}
	d.SetSetup(checkedSetup(f.Setup))
	if prev := s.online.Add(d); prev != nil {
		// A line that died without a word takes many seconds to end.
		go prev.Conn.Close("replaced")
	} else {
		metrics.ComputerOnline()
	}
	m, _ = s.q.GetMachine(ctx, d.ID)
	view := s.host.MachineView(ctx, m)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.joined", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: view}}})
	s.logger.Info("machine online", "machine", d.ID, "name", d.Name())
	go func() {
		bg := context.WithoutCancel(ctx)
		s.pairing.Online(bg, d.ID)
		s.installs.OfferUpdate(bg, d, h.Version)
		s.Project.MachineOnline(bg, d)
		s.Homes.Sync(bg)
	}()
	return &pb.Response{Result: &pb.Response_Hello{Hello: &pb.HelloResult{Machine: view, CertPem: string(cert), HeartbeatS: int32(s.cfg.HeartbeatEvery / time.Second)}}}, nil
}

func (s *Daemons) gone(ctx context.Context, d *computers.Machine) {
	if !s.online.Remove(d) {
		return
	}
	metrics.ComputerOffline()
	if m, err := s.q.GetMachine(ctx, d.ID); err == nil {
		s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.offline", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.host.MachineView(ctx, m)}}})
	}
	s.logger.Info("machine offline", "machine", d.ID)
	s.Editor.MachineGone(d.ID)
	s.Project.MachineGone(ctx, d.ID)
	s.Homes.MachineGone(ctx, d)
	go s.Homes.Sync(context.WithoutCancel(ctx))
	// Runs on it move once it has been away for MoveAfter without a break, by the timer of its latest leaving. The mirror
	// names it from then on too, for whoever is not here in that moment (homes.snapshot): this is for the project sides
	// that do not read that yet.
	go func() { //nolint:gosec // G118: outlives the connection that ended, so it cannot use its context
		time.Sleep(s.cfg.MoveAfter)
		if away, ok := s.online.AwayFor(d.ID); ok && away >= s.cfg.MoveAfter {
			s.Project.MachineLost(context.Background(), d.ID, "the computer went offline")
		}
	}()
}

func (s *Daemons) CheckHeartbeats(_ context.Context) {
	var stale []*computers.Machine
	for _, d := range s.online.All() {
		if time.Since(d.LastSeen()) > s.cfg.OfflineAfter {
			stale = append(stale, d)
		}
	}
	for _, d := range stale {
		d.Conn.Close("missed heartbeats")
	}
}

func (s *Daemons) handle(ctx context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, error) {
	d.Seen()
	if hb, ok := req.Params.(*pb.Request_Heartbeat); ok {
		_ = s.q.SeenMachine(ctx, d.ID)
		d.SetLoad(hb.Heartbeat.GetLoad())
		s.signIns(ctx, d, hb.Heartbeat.GetSignIns())
		s.setup(ctx, d, hb.Heartbeat.GetSetup())
	}
	if g := req.GetGitCredentialGet(); g != nil && g.EditorSession != "" && !s.editorCredential(ctx, d, g) {
		return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: &pb.GitCredential{}}}, nil
	}
	if res, ok, err := s.Project.FromMachine(ctx, d, req); ok {
		return res, err
	}
	switch p := req.Params.(type) {
	case *pb.Request_RelayReply:
		return nil, s.Relay.Reply(d.ID, p.RelayReply)
	case *pb.Request_HostFrame:
		s.Homes.FromHost(ctx, d, p.HostFrame)
		return nil, nil
	case *pb.Request_LoginReport:
		return nil, s.Logins.Report(ctx, d, p.LoginReport)
	case *pb.Request_EditorReport:
		s.Editor.Report(d.ID, p.EditorReport)
		return nil, nil
	case *pb.Request_ModelsReport:
		return nil, s.Models.Report(ctx, d, p.ModelsReport)
	}
	return nil, wire.Errf("forbidden", "%s is not a daemon method", req.Method)
}
