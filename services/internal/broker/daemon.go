package broker

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/common/wire"
)

// daemonSess is one connected, approved machine.
type daemonSess = fleet.Machine

func tsz(t time.Time) pgtype.Timestamptz { return pgval.Tsz(t) }

// serveDaemon: mutual TLS, then the nonce signed with the same key, then the session.
func (s *Server) serveDaemon(w http.ResponseWriter, r *http.Request) {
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
	d := fleet.NewMachine(m.ID, m.Name, conn)
	nonce := pairing.NewNonce()
	helloed := make(chan struct{})
	var once sync.Once
	conn.OnRequest = func(ctx context.Context, req *pb.Request) (*pb.Response, error) {
		if h, ok := req.Params.(*pb.Request_DaemonHello); ok {
			if err := pairing.Verify(pub, nonce, h.DaemonHello.Signature); err != nil {
				conn.Close("bad signature")
				return nil, wire.Errf("unauthorized", "bad signature")
			}
			res, err := s.daemonHello(ctx, d, pub, h.DaemonHello)
			once.Do(func() { close(helloed) })
			return res, err
		}
		select {
		case <-helloed:
		default:
			return nil, wire.Errf("unauthorized", "hello first")
		}
		return s.handleDaemon(ctx, d, req)
	}
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		_ = conn.Push(sctx, &pb.Event{Kind: &pb.Event_Challenge{Challenge: &pb.Challenge{Nonce: nonce}}})
	}()
	_ = conn.Serve(sctx)
	s.daemonGone(context.Background(), d)
}

func (s *Server) daemonHello(ctx context.Context, d *daemonSess, pub ed25519.PublicKey, h *pb.DaemonHello) (*pb.Response, error) {
	f := h.Facts
	if f == nil {
		f = &pb.Machine{}
	}
	m, err := s.q.GetMachine(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	old := factsOf(m)
	facts, _ := json.Marshal(machineFacts{Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Secrets: old.Secrets, Capacity: old.Capacity,
		Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(), HostScripts: old.HostScripts, HostScreen: f.GetScreen().GetHost(), HostOn: old.HostOn,
		AgentsOnHost: old.AgentsOnHost, Commands: checkedCommands(m.Role, f.Commands)})
	_ = s.q.TouchMachine(ctx, store.TouchMachineParams{ID: d.ID, Version: h.Version, Facts: facts, Os: f.Os, Arch: f.Arch})
	if prev := s.online.Add(d); prev != nil {
		prev.Conn.Close("replaced")
	}
	cert, err := s.ca.ClientCert(d.ID, pub)
	if err != nil {
		return nil, err
	}
	m, _ = s.q.GetMachine(ctx, d.ID)
	view := s.machineView(ctx, m)
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.joined", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: view}}})
	s.logger.Info("machine online", "machine", d.ID, "name", d.Name)
	go func() {
		bg := context.WithoutCancel(ctx)
		s.installs.OfferUpdate(bg, d, h.Version)
		s.logins.OfferClaudeSetup(bg, d, f.Harnesses)
		s.hub.ResumeRunsOn(bg, d)
		s.hub.ReplacePaused(bg)
	}()
	return &pb.Response{Result: &pb.Response_Hello{Hello: &pb.HelloResult{Machine: view, CertPem: string(cert), HeartbeatS: int32(s.cfg.HeartbeatEvery / time.Second)}}}, nil
}

func (s *Server) daemonGone(ctx context.Context, d *daemonSess) {
	if !s.online.Remove(d) {
		return
	}
	if m, err := s.q.GetMachine(ctx, d.ID); err == nil {
		s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.offline", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.machineView(ctx, m)}}})
	}
	s.logger.Info("machine offline", "machine", d.ID)
	s.logins.EndClaudeSetup(ctx, d.ID)
	s.desktops.MachineGone(ctx, d.ID)
	// Runs on it move after MoveAfter unless it comes back.
	go func() {
		time.Sleep(s.cfg.MoveAfter)
		if !s.online.Is(d.ID) {
			s.hub.MoveRunsOff(context.Background(), d.ID, "the computer went offline")
		}
	}()
}

func (s *Server) checkHeartbeats(ctx context.Context) {
	var stale []*daemonSess
	for _, d := range s.online.All() {
		if time.Since(d.LastSeen()) > s.cfg.OfflineAfter {
			stale = append(stale, d)
		}
	}
	for _, d := range stale {
		d.Conn.Close("missed heartbeats")
	}
}

func (s *Server) handleDaemon(ctx context.Context, d *daemonSess, req *pb.Request) (*pb.Response, error) {
	d.Seen()
	switch p := req.Params.(type) {
	case *pb.Request_Heartbeat:
		_ = s.q.SeenMachine(ctx, d.ID)
		s.hub.ReconcileRuns(ctx, d, p.Heartbeat.Runs)
		return nil, nil
	case *pb.Request_RunAccept:
		return nil, s.hub.RunAccepted(ctx, d, p.RunAccept)
	case *pb.Request_RunEvents:
		upto, err := s.hub.RunEvents(ctx, d, p.RunEvents)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_RunEventsAck{RunEventsAck: &pb.RunEventsAck{UptoDseq: upto}}}, nil
	case *pb.Request_RunFinish:
		return nil, s.hub.RunFinished(ctx, d, p.RunFinish)
	case *pb.Request_ScreenFrame:
		s.desktops.RelayFrame(ctx, p.ScreenFrame)
		return nil, nil
	case *pb.Request_DesktopReport:
		s.desktops.Report(ctx, d, p.DesktopReport.GetDesktop())
		return nil, nil
	case *pb.Request_LeaseGet:
		l, err := s.hub.RunLease(ctx, d, p.LeaseGet)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Lease{Lease: l}}, nil
	case *pb.Request_ApprovalAsk:
		dec, err := s.inbox.Ask(ctx, d, p.ApprovalAsk)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: dec}}, nil
	case *pb.Request_UsageReport:
		s.hub.UsageReport(ctx, p.UsageReport)
		return nil, nil
	case *pb.Request_LoginReport:
		if p.LoginReport.LoginId != "" {
			return nil, s.logins.SigninReport(ctx, d, p.LoginReport)
		}
		return nil, s.logins.Report(ctx, d, p.LoginReport)
	case *pb.Request_LoginFileChanged:
		return nil, s.logins.FileChanged(ctx, d, p.LoginFileChanged)
	case *pb.Request_ModelsReport:
		return nil, s.models.Report(ctx, d, p.ModelsReport)
	case *pb.Request_CapabilityResult:
		s.nodes.Result(d, p.CapabilityResult)
		return nil, nil
	case *pb.Request_GitCredentialGet:
		c, err := s.forge.GitCredential(ctx, d, p.GitCredentialGet)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: c}}, nil
	case *pb.Request_AgentTool:
		res, err := s.hub.AgentTool(ctx, d, p.AgentTool)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: res}}}, nil
	}
	return nil, wire.Errf("forbidden", "%s is not a daemon method", req.Method)
}

// ownRun checks a run belongs to this machine.
func (s *Server) ownRun(ctx context.Context, d *daemonSess, runID string) (store.Run, error) {
	r, err := s.q.GetRun(ctx, runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, wire.Errf("not_found", "no such run")
	} else if err != nil {
		return r, err
	}
	if text(r.MachineID) != d.ID {
		return r, wire.Errf("forbidden", "not your run")
	}
	return r, nil
}

func (s *Server) daemonFor(machine string) *daemonSess {
	return s.online.Get(machine)
}
