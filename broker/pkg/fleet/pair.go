package fleet

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// PairHost is what pairing needs from the rest of the broker.
type PairHost interface {
	// RequestPair asks you to approve the computer (an Inbox item).
	RequestPair(ctx context.Context, m store.Machine)
	// computers.Facts are the facts stored for a joining computer, as JSON.
	Facts(role, description string, f *pb.Machine) []byte
	// Emit tells the apps how a pairing goes (setup_code.updated) and about a computer that stopped waiting.
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	// ClearPairing resolves the Inbox item of a pairing that ended.
	ClearPairing(ctx context.Context, machine, status string)
}

// Pairing joins computers: a setup code, a proven key, your approval, then a certificate. It also knows the
// approved machine behind a client certificate.
type Pairing struct {
	q         *store.Queries
	ca        *pairing.CA
	daemonURL string
	host      PairHost
	waiters   sync.Map // machine id -> chan bool
	// holders: machine id -> the connection pairing it now, so a command stopped and run again at once is not
	// ended by the first one's leaving.
	holders sync.Map
	// Wait is how long a joining computer waits for your approval.
	Wait time.Duration
}

func NewPairing(q *store.Queries, ca *pairing.CA, daemonURL string, host PairHost) *Pairing {
	return &Pairing{q: q, ca: ca, daemonURL: daemonURL, host: host, Wait: 15 * time.Minute}
}

// certGrace lets a machine with a recently expired certificate reconnect; it still proves its key.
const certGrace = 30 * 24 * time.Hour

// Serve: join with a setup code, prove the key, wait for your approval in the Inbox, get a certificate.
func (s *Pairing) Serve(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	conn := wire.New(ws)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), s.Wait)
	defer cancel()
	var (
		mu      sync.Mutex
		nonce   = pairing.NewNonce()
		pending store.Machine
		pub     ed25519.PublicKey
		// The setup code's id, once one was redeemed: the app that made it follows the pairing on it.
		code string
		self = new(byte)
	)
	conn.OnRequest = func(ctx context.Context, req *pb.Request) (*pb.Response, error) {
		switch p := req.Params.(type) {
		case *pb.Request_PairJoin:
			mu.Lock()
			defer mu.Unlock()
			key, err := pairing.DecodeKey(p.PairJoin.PublicKey)
			if err != nil || len(key) != ed25519.PublicKeySize {
				return nil, wire.Errf("bad_request", "bad public key")
			}
			// A removed computer joins again with this same code, under a key that is new.
			if old, err := s.q.GetMachineByKey(ctx, key); err == nil && old.Status == machineRemoved {
				return nil, &wire.Error{Code: "conflict", Message: removedWhy, Reason: "removed"}
			}
			raw := p.PairJoin.Code
			if i := strings.Index(raw, "#"); i >= 0 {
				raw = raw[:i]
			}
			sc, err := s.q.RedeemSetupCode(ctx, pairing.HashCode(raw))
			if err != nil {
				s.tried(ctx, pairing.HashCode(raw))
				return nil, wire.Errf("unauthorized", "that setup code is wrong, used or expired")
			}
			code = pgval.Text(sc.ID)
			pub = key
			f := p.PairJoin.Facts
			if f == nil {
				f = &pb.Machine{}
			}
			name := sc.Name
			if name == "" {
				name = f.Name
			}
			facts := s.host.Facts(sc.Role, sc.Description, f)
			m, err := s.q.CreateMachine(ctx, store.CreateMachineParams{
				ID: ids.New("m"), Name: name, Role: sc.Role, Os: f.Os, Arch: f.Arch, Facts: facts, PublicKey: key,
			})
			if err != nil {
				// The key is known: an earlier pairing cut off before its certificate arrived goes on from where
				// it stopped, with the name and role it joined with; the key is proved below like any other. A
				// computer you removed stays out.
				old, gerr := s.q.GetMachineByKey(ctx, key)
				if gerr != nil || old.Status == machineRemoved {
					s.move(ctx, code, pairState{State: stateFailed, Failure: failDenied}, old.ID)
					return nil, wire.Errf("conflict", "this machine is already paired")
				}
				if onRejoin(old.Status) != old.Status {
					if back, rerr := s.q.ReopenMachinePairing(ctx, old.ID); rerr == nil {
						old = back
					}
				}
				m = old
			}
			pending = m
			s.holders.Store(m.ID, self)
			s.move(ctx, code, pairState{State: stateJoining}, m.ID)
			go func() {
				_ = conn.Push(ctx, &pb.Event{Kind: &pb.Event_Challenge{Challenge: &pb.Challenge{Nonce: nonce}}})
			}()
			return nil, nil
		case *pb.Request_PairProve:
			mu.Lock()
			m, sc := pending, code
			mu.Unlock()
			if m.ID == "" {
				return nil, wire.Errf("bad_request", "join first")
			}
			if err := pairing.Verify(pub, nonce, p.PairProve.Signature); err != nil {
				s.fail(context.WithoutCancel(ctx), sc, m, self, failSignature)
				return nil, wire.Errf("unauthorized", "the signature does not match the key")
			}
			ch := make(chan bool, 1)
			s.waiters.Store(m.ID, ch)
			defer s.waiters.Delete(m.ID)
			// You may have approved it already, after an earlier pairing stopped waiting: then there is nothing to ask.
			if cur, err := s.q.GetMachine(ctx, m.ID); err != nil || cur.Status != "approved" {
				s.host.RequestPair(ctx, m)
				s.move(ctx, sc, pairState{State: stateAwaiting}, "")
				select {
				case ok := <-ch:
					if !ok {
						s.move(ctx, sc, pairState{State: stateFailed, Failure: failDenied}, "")
						return nil, wire.Errf("forbidden", "pairing was denied")
					}
				case <-ctx.Done():
					return nil, wire.Errf("unavailable", "no approval in time; ask for a new setup code")
				}
			}
			s.move(ctx, sc, pairState{State: stateApproved}, "")
			cert, err := s.ca.ClientCert(m.ID, pub)
			if err != nil {
				return nil, err
			}
			return &pb.Response{Result: &pb.Response_PairResult{PairResult: &pb.PairResult{
				MachineId: m.ID, CertPem: string(cert), CaPem: string(s.ca.CertPEM), DaemonUrl: s.daemonURL,
			}}}, nil
		}
		return nil, wire.Errf("bad_request", "pairing only")
	}
	_ = conn.Serve(ctx)
	// The socket closed: a pairing not yet approved or refused ended here, by the time running out or by the
	// computer going away. Steps the pairing is past change nothing.
	why := failStopped
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		why = failTimeout
	}
	mu.Lock()
	sc, m := code, pending
	mu.Unlock()
	if m.ID != "" && !s.holders.CompareAndDelete(m.ID, self) {
		m = store.Machine{}
	}
	s.ended(context.WithoutCancel(ctx), sc, m, why)
}

func (s *Pairing) Approved(id string) {
	if ch, ok := s.waiters.Load(id); ok {
		select {
		case ch.(chan bool) <- true:
		default:
		}
	}
}

func (s *Pairing) Denied(id string) {
	if ch, ok := s.waiters.Load(id); ok {
		select {
		case ch.(chan bool) <- false:
		default:
		}
	}
}

// CertMachine is the approved machine behind the request's client certificate (a lapsed one within the grace
// period still counts, so a machine can come back and renew it).
func (s *Pairing) CertMachine(r *http.Request) (store.Machine, ed25519.PublicKey, int, string) {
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
	switch {
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return store.Machine{}, nil, http.StatusServiceUnavailable, "the server's database does not answer"
	case err == nil && m.ID == leaf.Subject.CommonName && m.Status == machineRemoved:
		// Only this status says so: a computer that hears it unpairs itself for good.
		return store.Machine{}, nil, http.StatusGone, removedWhy
	case err != nil || m.ID != leaf.Subject.CommonName || m.Status != machineApproved:
		return store.Machine{}, nil, http.StatusForbidden, "machine not approved"
	}
	return m, pub, 0, ""
}
