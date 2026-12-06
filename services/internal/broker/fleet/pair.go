package fleet

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
)

// PairHost is what pairing needs from the rest of the broker.
type PairHost interface {
	// RequestPair asks you to approve the computer (an Inbox item).
	RequestPair(ctx context.Context, m store.Machine)
	// computers.Facts are the facts stored for a joining computer, as JSON.
	Facts(role, description string, f *pb.Machine) []byte
}

// Pairing joins computers: a setup code, a proven key, your approval, then a certificate. It also knows the
// approved machine behind a client certificate.
type Pairing struct {
	q         *store.Queries
	ca        *pairing.CA
	daemonURL string
	host      PairHost
	waiters   sync.Map // machine id -> chan bool
}

func NewPairing(q *store.Queries, ca *pairing.CA, daemonURL string, host PairHost) *Pairing {
	return &Pairing{q: q, ca: ca, daemonURL: daemonURL, host: host}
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
				return nil, wire.Errf("bad_request", "bad public key")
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
			facts := s.host.Facts(sc.Role, sc.Description, f)
			m, err := s.q.CreateMachine(ctx, store.CreateMachineParams{
				ID: ids.New("m"), Name: name, Role: sc.Role, Env: sc.Env, Os: f.Os, Arch: f.Arch, Facts: facts, PublicKey: key,
			})
			if err != nil {
				// The key is known: an earlier pairing of this computer that was cut off before its certificate
				// arrived (the pair command stopped, or the wait ran out). It goes on from where it stopped, with
				// the name, role and environment it joined with; the key is proved below like any other. A
				// computer you removed stays out.
				old, gerr := s.q.GetMachineByKey(ctx, key)
				if gerr != nil || old.Status == "revoked" {
					return nil, wire.Errf("conflict", "this machine is already paired")
				}
				m = old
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
				return nil, wire.Errf("bad_request", "join first")
			}
			if err := pairing.Verify(pub, nonce, p.PairProve.Signature); err != nil {
				return nil, wire.Errf("unauthorized", "the signature does not match the key")
			}
			ch := make(chan bool, 1)
			s.waiters.Store(m.ID, ch)
			defer s.waiters.Delete(m.ID)
			// You may have approved it already, after an earlier pairing stopped waiting: then there is nothing to ask.
			if cur, err := s.q.GetMachine(ctx, m.ID); err != nil || cur.Status != "approved" {
				s.host.RequestPair(ctx, m)
				select {
				case ok := <-ch:
					if !ok {
						return nil, wire.Errf("forbidden", "pairing was denied")
					}
				case <-ctx.Done():
					return nil, wire.Errf("unavailable", "no approval in time; ask for a new setup code")
				}
			}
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
	if err != nil || m.ID != leaf.Subject.CommonName || m.Status != "approved" {
		return store.Machine{}, nil, http.StatusForbidden, "machine not approved"
	}
	return m, pub, 0, ""
}
