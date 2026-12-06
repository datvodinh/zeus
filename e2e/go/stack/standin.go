package stack

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/services/gen/protocolv1"
)

// StandIn takes the broker's place on the daemon port, with the broker's own CA: the test speaks to real daemons
// as a broker would, to check what a computer does with what a broker (or someone on the road) sends it.
type StandIn struct {
	t   interface{ Fatalf(string, ...any) }
	key ed25519.PrivateKey
	srv *http.Server
	mu  sync.Mutex
	ws  *websocket.Conn
	// Joined gets a value each time a daemon says hello.
	Joined chan struct{}
	// Replies are the relay answers daemons sent; Sealed their answers to LoginSeal; Hellos what each said at hello.
	Replies chan *pb.RelayReply
	Sealed  chan *pb.LoginSealed
	Hellos  chan *pb.DaemonHello
}

// RelayClaims are a relay token's claims, written from the contract (docs/product/security.md, Relay tokens).
type RelayClaims struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Machine string `json:"machine"`
	Project string `json:"project"`
	Sum     string `json:"sum"`
	ExpMs   int64  `json:"exp_ms"`
}

const relayDomain = "relay-token-v1\n"

// RelaySum is the hex SHA-256 a token carries for a call's bytes.
func RelaySum(call []byte) string {
	h := sha256.Sum256(call)
	return hex.EncodeToString(h[:])
}

// SignRelay makes a token for the claims with the given key.
func SignRelay(key ed25519.PrivateKey, c RelayClaims) string {
	body, _ := json.Marshal(c)
	sig := ed25519.Sign(key, append([]byte(relayDomain), body...))
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// ReadRelay checks a token's signature with the CA's public key and returns its claims.
func ReadRelay(pub ed25519.PublicKey, token string) (RelayClaims, error) {
	var c RelayClaims
	var b, s string
	for i := range token {
		if token[i] == '.' {
			b, s = token[:i], token[i+1:]
			break
		}
	}
	body, err1 := base64.RawURLEncoding.DecodeString(b)
	sig, err2 := base64.RawURLEncoding.DecodeString(s)
	if err1 != nil || err2 != nil || b == "" {
		return c, errors.New("not a relay token")
	}
	if !ed25519.Verify(pub, append([]byte(relayDomain), body...), sig) {
		return c, errors.New("signature does not verify")
	}
	err := json.Unmarshal(body, &c)
	return c, err
}

// CAKeys reads the broker CA's certificate and key from its data folder.
func (b *Broker) CAKeys() (*x509.Certificate, ed25519.PrivateKey) {
	b.t.Helper()
	cb, err := os.ReadFile(filepath.Join(b.DataDir, "ca.pem"))
	if err != nil {
		b.t.Fatal(err)
	}
	kb, err := os.ReadFile(filepath.Join(b.DataDir, "ca.key"))
	if err != nil {
		b.t.Fatal(err)
	}
	cp, _ := pem.Decode(cb)
	kp, _ := pem.Decode(kb)
	cert, err := x509.ParseCertificate(cp.Bytes)
	if err != nil {
		b.t.Fatal(err)
	}
	k, err := x509.ParsePKCS8PrivateKey(kp.Bytes)
	if err != nil {
		b.t.Fatal(err)
	}
	return cert, k.(ed25519.PrivateKey)
}

// StandIn stops the broker and answers its daemon port. Daemons reconnect on their own.
func (b *Broker) StandIn() *StandIn {
	b.t.Helper()
	ca, key := b.CAKeys()
	b.Proc.Stop()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 100))
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: n, Subject: pkix.Name{CommonName: "broker"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}, ca, pub, key)
	if err != nil {
		b.t.Fatal(err)
	}
	s := &StandIn{
		t: b.t, key: key, Joined: make(chan struct{}, 16), Replies: make(chan *pb.RelayReply, 64),
		Sealed: make(chan *pb.LoginSealed, 64), Hellos: make(chan *pb.DaemonHello, 16),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/daemon", s.serve)
	s.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second, TLSConfig: &tls.Config{
		MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: priv}},
	}}
	var ln net.Listener
	Eventually(b.t, 20*time.Second, "the daemon port is free", func() bool {
		ln, err = tls.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", b.dmnPort), s.srv.TLSConfig)
		return err == nil
	})
	go func() { _ = s.srv.Serve(ln) }()
	b.t.Cleanup(func() { _ = s.srv.Close() })
	return s
}

// Key is the CA key the stand-in holds, for signing tokens as the broker would.
func (s *StandIn) Key() ed25519.PrivateKey { return s.key }

func (s *StandIn) serve(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ws.SetReadLimit(64 << 20)
	ctx := r.Context()
	s.write(ctx, ws, &pb.Frame{Kind: &pb.Frame_Event{Event: &pb.Event{Kind: &pb.Event_Challenge{Challenge: &pb.Challenge{Nonce: "stand-in"}}}}})
	for {
		_, raw, err := ws.Read(ctx)
		if err != nil {
			return
		}
		var f pb.Frame
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(raw, &f); err != nil || f.GetReq() == nil {
			continue
		}
		req := f.GetReq()
		res := &pb.Response{Id: req.Id, Ok: true, Result: &pb.Response_Done{Done: &pb.Ok{}}}
		switch {
		case req.GetDaemonHello() != nil:
			res.Result = &pb.Response_Hello{Hello: &pb.HelloResult{HeartbeatS: 1}}
			s.mu.Lock()
			s.ws = ws
			s.mu.Unlock()
			s.Hellos <- req.GetDaemonHello()
			s.Joined <- struct{}{}
		case req.GetRelayReply() != nil:
			s.Replies <- req.GetRelayReply()
		case req.GetLoginSealed() != nil:
			s.Sealed <- req.GetLoginSealed()
		}
		s.write(ctx, ws, &pb.Frame{Kind: &pb.Frame_Res{Res: res}})
	}
}

func (s *StandIn) write(ctx context.Context, ws *websocket.Conn, f *pb.Frame) {
	b, _ := protojson.Marshal(f)
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = ws.Write(ctx, websocket.MessageText, b)
}

// Relay sends one relayed call to the daemon that joined last and returns its answer.
func (s *StandIn) Relay(req *pb.RelayRequest) *pb.RelayReply {
	s.mu.Lock()
	ws := s.ws
	s.mu.Unlock()
	if ws == nil {
		s.t.Fatalf("no daemon has joined the stand-in")
	}
	s.write(context.Background(), ws, &pb.Frame{Kind: &pb.Frame_Event{Event: &pb.Event{Kind: &pb.Event_RelayRequest{RelayRequest: req}}}})
	for {
		select {
		case r := <-s.Replies:
			if r.Id == req.Id {
				return r
			}
		case <-time.After(15 * time.Second):
			s.t.Fatalf("the daemon did not answer relayed call %s", req.Id)
			return nil
		}
	}
}

// Seal asks the daemon that joined last to seal a shared sign-in and returns its answer.
func (s *StandIn) Seal(m *pb.LoginSeal) *pb.LoginSealed {
	s.mu.Lock()
	ws := s.ws
	s.mu.Unlock()
	if ws == nil {
		s.t.Fatalf("no daemon has joined the stand-in")
	}
	s.write(context.Background(), ws, &pb.Frame{Kind: &pb.Frame_Event{Event: &pb.Event{Kind: &pb.Event_LoginSeal{LoginSeal: m}}}})
	for {
		select {
		case r := <-s.Sealed:
			if r.Id == m.Id {
				return r
			}
		case <-time.After(15 * time.Second):
			s.t.Fatalf("the daemon did not answer seal %s", m.Id)
			return nil
		}
	}
}
