package broker

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// daemonSess is one connected, approved machine.
type daemonSess struct {
	id       string
	name     string
	conn     *wire.Conn
	lastSeen time.Time
	// connected is when this session said hello.
	connected time.Time
	mu        sync.Mutex
}

// certGrace lets a machine with a recently expired certificate reconnect; it still proves its key.
const certGrace = 30 * 24 * time.Hour

var pairWaiters sync.Map // machine id -> chan bool

func tsz(t time.Time) pgtype.Timestamptz { return pgval.Tsz(t) }

// servePair: join with a setup code, prove the key, wait for your approval in the Inbox, get a certificate.
func (s *Server) servePair(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	conn := wire.New(ws)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 15*time.Minute)
	defer cancel()
	var (
		mu      sync.Mutex
		nonce   = pairing.NewNonce()
		pending store.Machine
		pub     ed25519.PublicKey
	)
	conn.OnRequest = func(ctx context.Context, req *pb.Request) (*pb.Response, error) {
		switch p := req.Params.(type) {
		case *pb.Request_PairJoin:
			mu.Lock()
			defer mu.Unlock()
			key, err := pairing.DecodeKey(p.PairJoin.PublicKey)
			if err != nil || len(key) != ed25519.PublicKeySize {
				return nil, bad("bad public key")
			}
			code := p.PairJoin.Code
			if i := strings.Index(code, "#"); i >= 0 {
				code = code[:i]
			}
			sc, err := s.q.RedeemSetupCode(ctx, pairing.HashCode(code))
			if err != nil {
				return nil, wire.Errf("unauthorized", "that setup code is wrong, used or expired")
			}
			pub = key
			f := p.PairJoin.Facts
			if f == nil {
				f = &pb.Machine{}
			}
			name := sc.Name
			if name == "" {
				name = f.Name
			}
			facts, _ := json.Marshal(machineFacts{Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(), HostScreen: f.GetScreen().GetHost(), Commands: checkedCommands(sc.Role, f.Commands)})
			m, err := s.q.CreateMachine(ctx, store.CreateMachineParams{
				ID: ids.New("m"), Name: name, Role: sc.Role, Env: sc.Env, Os: f.Os, Arch: f.Arch, Facts: facts, PublicKey: key,
			})
			if err != nil {
				return nil, wire.Errf("conflict", "this machine is already paired")
			}
			pending = m
			go func() {
				_ = conn.Push(ctx, &pb.Event{Kind: &pb.Event_Challenge{Challenge: &pb.Challenge{Nonce: nonce}}})
			}()
			return nil, nil
		case *pb.Request_PairProve:
			mu.Lock()
			m := pending
			mu.Unlock()
			if m.ID == "" {
				return nil, bad("join first")
			}
			if err := pairing.Verify(pub, nonce, p.PairProve.Signature); err != nil {
				return nil, wire.Errf("unauthorized", "the signature does not match the key")
			}
			ch := make(chan bool, 1)
			pairWaiters.Store(m.ID, ch)
			defer pairWaiters.Delete(m.ID)
			s.requestPairApproval(ctx, m)
			select {
			case ok := <-ch:
				if !ok {
					return nil, wire.Errf("forbidden", "pairing was denied")
				}
			case <-ctx.Done():
				return nil, wire.Errf("unavailable", "no approval in time; ask for a new setup code")
			}
			cert, err := s.ca.ClientCert(m.ID, pub)
			if err != nil {
				return nil, err
			}
			return &pb.Response{Result: &pb.Response_PairResult{PairResult: &pb.PairResult{
				MachineId: m.ID, CertPem: string(cert), CaPem: string(s.ca.CertPEM), DaemonUrl: s.cfg.DaemonURL,
			}}}, nil
		}
		return nil, bad("pairing only")
	}
	_ = conn.Serve(ctx)
}

func (s *Server) notifyPairApproved(id string) {
	if ch, ok := pairWaiters.Load(id); ok {
		select {
		case ch.(chan bool) <- true:
		default:
		}
	}
}

func (s *Server) notifyPairDenied(id string) {
	if ch, ok := pairWaiters.Load(id); ok {
		select {
		case ch.(chan bool) <- false:
		default:
		}
	}
}

// serveDaemon: mutual TLS, then the nonce signed with the same key, then the session.
// certMachine is the approved machine behind the request's client certificate (a lapsed one within the grace
// period still counts, so a machine can come back and renew it).
func (s *Server) certMachine(r *http.Request) (store.Machine, ed25519.PublicKey, int, string) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return store.Machine{}, nil, http.StatusUnauthorized, "client certificate required"
	}
	leaf := r.TLS.PeerCertificates[0]
	at := time.Now()
	if at.After(leaf.NotAfter) && at.Sub(leaf.NotAfter) < certGrace {
		at = leaf.NotAfter.Add(-time.Minute)
	}
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: s.ca.Pool(), CurrentTime: at, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		return store.Machine{}, nil, http.StatusUnauthorized, "certificate not from this broker"
	}
	pub, ok := leaf.PublicKey.(ed25519.PublicKey)
	if !ok {
		return store.Machine{}, nil, http.StatusUnauthorized, "machine keys are Ed25519"
	}
	m, err := s.q.GetMachineByKey(r.Context(), pub)
	if err != nil || m.ID != leaf.Subject.CommonName || m.Status != "approved" {
		return store.Machine{}, nil, http.StatusForbidden, "machine not approved"
	}
	return m, pub, 0, ""
}

func (s *Server) serveDaemon(w http.ResponseWriter, r *http.Request) {
	m, pub, code, why := s.certMachine(r)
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
	d := &daemonSess{id: m.ID, name: m.Name, conn: conn, lastSeen: time.Now(), connected: time.Now()}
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
	m, err := s.q.GetMachine(ctx, d.id)
	if err != nil {
		return nil, err
	}
	old := factsOf(m)
	facts, _ := json.Marshal(machineFacts{Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Secrets: old.Secrets, Capacity: old.Capacity,
		Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(), HostScripts: old.HostScripts, HostScreen: f.GetScreen().GetHost(), HostOn: old.HostOn,
		AgentsOnHost: old.AgentsOnHost, Commands: checkedCommands(m.Role, f.Commands)})
	_ = s.q.TouchMachine(ctx, store.TouchMachineParams{ID: d.id, Version: h.Version, Facts: facts, Os: f.Os, Arch: f.Arch})
	s.mu.Lock()
	if prev := s.daemons[d.id]; prev != nil && prev != d {
		prev.conn.Close("replaced")
	}
	s.daemons[d.id] = d
	s.mu.Unlock()
	cert, err := s.ca.ClientCert(d.id, pub)
	if err != nil {
		return nil, err
	}
	m, _ = s.q.GetMachine(ctx, d.id)
	view := s.machineView(ctx, m)
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.id, Kind: "computer.joined", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: view}}})
	s.logger.Info("machine online", "machine", d.id, "name", d.name)
	go func() {
		bg := context.WithoutCancel(ctx)
		s.offerUpdate(bg, d, h.Version)
		s.offerClaudeSetup(bg, d, f.Harnesses)
		s.resumeRunsOn(bg, d)
		s.replacePaused(bg)
	}()
	return &pb.Response{Result: &pb.Response_Hello{Hello: &pb.HelloResult{Machine: view, CertPem: string(cert), HeartbeatS: int32(s.cfg.HeartbeatEvery / time.Second)}}}, nil
}

func (s *Server) daemonGone(ctx context.Context, d *daemonSess) {
	s.mu.Lock()
	if s.daemons[d.id] == d {
		delete(s.daemons, d.id)
	} else {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	if m, err := s.q.GetMachine(ctx, d.id); err == nil {
		s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.id, Kind: "computer.offline", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.machineView(ctx, m)}}})
	}
	s.logger.Info("machine offline", "machine", d.id)
	s.endClaudeSetup(ctx, d.id)
	s.desktopsGone(ctx, d.id)
	// Runs on it move after MoveAfter unless it comes back.
	go func() {
		time.Sleep(s.cfg.MoveAfter)
		s.mu.Lock()
		_, back := s.daemons[d.id]
		s.mu.Unlock()
		if !back {
			s.moveRunsOff(context.Background(), d.id, "the computer went offline")
		}
	}()
}

func (s *Server) checkHeartbeats(ctx context.Context) {
	s.mu.Lock()
	var stale []*daemonSess
	for _, d := range s.daemons {
		d.mu.Lock()
		if time.Since(d.lastSeen) > s.cfg.OfflineAfter {
			stale = append(stale, d)
		}
		d.mu.Unlock()
	}
	s.mu.Unlock()
	for _, d := range stale {
		d.conn.Close("missed heartbeats")
	}
}

func (s *Server) handleDaemon(ctx context.Context, d *daemonSess, req *pb.Request) (*pb.Response, error) {
	d.mu.Lock()
	d.lastSeen = time.Now()
	d.mu.Unlock()
	switch p := req.Params.(type) {
	case *pb.Request_Heartbeat:
		_ = s.q.SeenMachine(ctx, d.id)
		s.reconcileRuns(ctx, d, p.Heartbeat.Runs)
		return nil, nil
	case *pb.Request_RunAccept:
		return nil, s.runAccepted(ctx, d, p.RunAccept)
	case *pb.Request_RunEvents:
		upto, err := s.runEvents(ctx, d, p.RunEvents)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_RunEventsAck{RunEventsAck: &pb.RunEventsAck{UptoDseq: upto}}}, nil
	case *pb.Request_RunFinish:
		return nil, s.runFinished(ctx, d, p.RunFinish)
	case *pb.Request_ScreenFrame:
		s.relayFrame(ctx, p.ScreenFrame)
		return nil, nil
	case *pb.Request_DesktopReport:
		s.desktopReport(ctx, d, p.DesktopReport.GetDesktop())
		return nil, nil
	case *pb.Request_LeaseGet:
		l, err := s.runLease(ctx, d, p.LeaseGet)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Lease{Lease: l}}, nil
	case *pb.Request_ApprovalAsk:
		dec, err := s.askApproval(ctx, d, p.ApprovalAsk)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: dec}}, nil
	case *pb.Request_UsageReport:
		s.usageReport(ctx, p.UsageReport)
		return nil, nil
	case *pb.Request_LoginReport:
		if p.LoginReport.LoginId != "" {
			return nil, s.signinReport(ctx, d, p.LoginReport)
		}
		return nil, s.loginReport(ctx, d, p.LoginReport)
	case *pb.Request_LoginFileChanged:
		return nil, s.loginFileChanged(ctx, d, p.LoginFileChanged)
	case *pb.Request_ModelsReport:
		return nil, s.modelsReport(ctx, d, p.ModelsReport)
	case *pb.Request_CapabilityResult:
		s.capabilityResult(d, p.CapabilityResult)
		return nil, nil
	case *pb.Request_GitCredentialGet:
		c, err := s.gitCredential(ctx, d, p.GitCredentialGet)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_GitCredential{GitCredential: c}}, nil
	case *pb.Request_AgentTool:
		res, err := s.agentTool(ctx, d, p.AgentTool)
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
	if text(r.MachineID) != d.id {
		return r, wire.Errf("forbidden", "not your run")
	}
	return r, nil
}

func (s *Server) daemonFor(machine string) *daemonSess {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.daemons[machine]
}
