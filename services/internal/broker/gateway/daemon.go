package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"encoding/pem"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/common/sealbox"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/chat"
	"example.com/app/services/internal/project/forge"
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
	Forge       *forge.Service
	Coordinator *chat.Coordinator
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
}

func NewDaemons(cfg DaemonConfig, q *store.Queries, ca *pairing.CA, online *computers.Online, pair *fleet.Pairing, installs *fleet.Installs, logger *slog.Logger,
	parts Parts, fg *forge.Service, coord *chat.Coordinator, host DaemonHost,
) *Daemons {
	return &Daemons{cfg: cfg, q: q, ca: ca, online: online, pairing: pair, installs: installs, logger: logger, host: host, Parts: parts, Forge: fg, Coordinator: coord}
}

// Serve: mutual TLS, then the nonce signed with the same key, then the session.
func (s *Daemons) Serve(w http.ResponseWriter, r *http.Request) {
	m, pub, code, why := s.pairing.CertMachine(r)
	if code != 0 {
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
	helloed := make(chan struct{})
	var once sync.Once
	conn.OnRequest = func(ctx context.Context, req *pb.Request) (*pb.Response, error) {
		if h, ok := req.Params.(*pb.Request_DaemonHello); ok {
			if err := pairing.Verify(pub, nonce, h.DaemonHello.Signature); err != nil {
				conn.Close("bad signature")
				return nil, wire.Errf("unauthorized", "bad signature")
			}
			res, err := s.hello(ctx, d, pub, h.DaemonHello)
			once.Do(func() { close(helloed) })
			return res, err
		}
		select {
		case <-helloed:
		default:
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
	})
	_ = s.q.TouchMachine(ctx, store.TouchMachineParams{ID: d.ID, Version: h.Version, Facts: facts, Os: f.Os, Arch: f.Arch})
	cert, err := s.ca.ClientCert(d.ID, pub)
	if err != nil {
		return nil, err
	}
	if blk, _ := pem.Decode(cert); blk != nil && sealbox.CheckSig(pub, h.BoxKey, h.BoxSig) == nil {
		d.Box = &pb.BoxKey{Machine: d.ID, Cert: blk.Bytes, Key: h.BoxKey, Sig: h.BoxSig}
	}
	if prev := s.online.Add(d); prev != nil {
		prev.Conn.Close("replaced")
	}
	m, _ = s.q.GetMachine(ctx, d.ID)
	view := s.host.MachineView(ctx, m)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.joined", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: view}}})
	s.logger.Info("machine online", "machine", d.ID, "name", d.Name)
	go func() {
		bg := context.WithoutCancel(ctx)
		s.installs.OfferUpdate(bg, d, h.Version)
		if m.Role != computers.RoleCoordinator {
			s.Logins.OfferClaudeSetup(bg, d, f.Harnesses)
		}
		s.Logins.MachineOnline(bg, d)
		s.Hub.ResumeRunsOn(bg, d)
		s.Hub.ReplacePaused(bg)
		s.Coordinator.MachineOnline(bg, d.ID)
	}()
	return &pb.Response{Result: &pb.Response_Hello{Hello: &pb.HelloResult{Machine: view, CertPem: string(cert), HeartbeatS: int32(s.cfg.HeartbeatEvery / time.Second)}}}, nil
}

func (s *Daemons) gone(ctx context.Context, d *computers.Machine) {
	if !s.online.Remove(d) {
		return
	}
	if m, err := s.q.GetMachine(ctx, d.ID); err == nil {
		s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.offline", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.host.MachineView(ctx, m)}}})
	}
	s.logger.Info("machine offline", "machine", d.ID)
	s.Logins.EndClaudeSetup(ctx, d.ID)
	s.Logins.MachineGone(ctx, d.ID)
	s.Desktops.MachineGone(ctx, d.ID)
	s.Coordinator.MachineGone(ctx, d.ID)
	// Runs on it move once it has been away for MoveAfter without a break. A computer that came back and left again
	// meanwhile is waited for from its latest leaving, by that leaving's own timer.
	go func() { //nolint:gosec // G118: outlives the connection that ended, so it cannot use its context
		time.Sleep(s.cfg.MoveAfter)
		if away, ok := s.online.AwayFor(d.ID); ok && away >= s.cfg.MoveAfter {
			s.Hub.MoveRunsOff(context.Background(), d.ID, "the computer went offline")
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
	switch p := req.Params.(type) {
	case *pb.Request_Heartbeat:
		_ = s.q.SeenMachine(ctx, d.ID)
		s.Hub.ReconcileRuns(ctx, d, p.Heartbeat.Runs)
		return nil, nil
	case *pb.Request_RunAccept:
		return nil, s.Hub.RunAccepted(ctx, d, p.RunAccept)
	case *pb.Request_RunEvents:
		upto, err := s.Hub.RunEvents(ctx, d, p.RunEvents)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_RunEventsAck{RunEventsAck: &pb.RunEventsAck{UptoDseq: upto}}}, nil
	case *pb.Request_RunFinish:
		return nil, s.Hub.RunFinished(ctx, d, p.RunFinish)
	case *pb.Request_ScreenFrame:
		s.Desktops.RelayFrame(ctx, p.ScreenFrame)
		return nil, nil
	case *pb.Request_DesktopReport:
		s.Desktops.Report(ctx, d, p.DesktopReport.GetDesktop())
		return nil, nil
	case *pb.Request_RelayReply:
		return nil, s.Relay.Reply(d.ID, p.RelayReply)
	case *pb.Request_WakeDone, *pb.Request_CoordTool, *pb.Request_CoordEvents:
		return s.Coordinator.FromMachine(ctx, d, req)
	case *pb.Request_LeaseGet:
		if p.LeaseGet.Run == "" {
			// No run: the coordinator host's model login, for the computer that runs a wake.
			return s.Coordinator.FromMachine(ctx, d, req)
		}
		l, err := s.Hub.RunLease(ctx, d, p.LeaseGet)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Lease{Lease: l}}, nil
	case *pb.Request_ApprovalAsk:
		dec, err := s.Inbox.Ask(ctx, d, p.ApprovalAsk)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: dec}}, nil
	case *pb.Request_UsageReport:
		s.Hub.UsageReport(ctx, p.UsageReport)
		return nil, nil
	case *pb.Request_LoginReport:
		if chat.IsWake(p.LoginReport.Run) {
			return s.Coordinator.FromMachine(ctx, d, req)
		}
		if p.LoginReport.LoginId != "" {
			return nil, s.Logins.SigninReport(ctx, d, p.LoginReport)
		}
		return nil, s.Logins.Report(ctx, d, p.LoginReport)
	case *pb.Request_LoginFileChanged:
		return nil, s.Logins.FileChanged(ctx, d, p.LoginFileChanged)
	case *pb.Request_LoginSealed:
		return nil, s.Logins.Sealed(d, p.LoginSealed)
	case *pb.Request_ModelsReport:
		return nil, s.Models.Report(ctx, d, p.ModelsReport)
	case *pb.Request_CapabilityResult:
		s.Nodes.Result(d, p.CapabilityResult)
		return nil, nil
	case *pb.Request_GitCredentialGet:
		c, err := s.Forge.GitCredential(ctx, d, p.GitCredentialGet)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: c}}, nil
	case *pb.Request_AgentTool:
		res, err := s.Hub.AgentTool(ctx, d, p.AgentTool)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: res}}}, nil
	}
	return nil, wire.Errf("forbidden", "%s is not a daemon method", req.Method)
}
