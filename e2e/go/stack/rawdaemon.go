package stack

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common"
	pb "example.com/app/shared/gen/protocolv1"
)

// RawDaemon is a daemon socket the test drives itself, with a paired machine's own key and certificate: for what a
// real daemon only does by accident, such as the same batch arriving twice at once.
type RawDaemon struct {
	t    *Machine
	conn *conn
	// Runs are the runs this computer was assigned.
	Runs chan *pb.RunAssigned
	// Relays are the relayed calls the broker passed to this computer.
	Relays chan *pb.RelayRequest
	// Switches are the SnapshotSwitch events the broker sent this computer.
	Switches chan *pb.SnapshotSwitch
	// Frames are the frames the broker sent this computer as one that holds projects (Control reads its replies).
	Frames chan *pb.HostFrame
	key    ed25519.PrivateKey
}

// Raw connects as this machine (stop its daemon first: a second session replaces the first) and says hello.
func (m *Machine) Raw(b *Broker) *RawDaemon {
	return m.RawWith(b, &pb.Machine{Os: "linux", Harnesses: []string{"claude-code"}, AllAgents: true})
}

// RawWith is Raw with the facts it says in its hello, such as the pictures of its screen it can take.
func (m *Machine) RawWith(b *Broker, facts *pb.Machine) *RawDaemon {
	m.t.Helper()
	read := func(name string) []byte {
		raw, err := os.ReadFile(filepath.Join(m.State, name))
		if err != nil {
			m.t.Fatal(err)
		}
		return raw
	}
	kb, _ := pem.Decode(read("machine.key"))
	cb, _ := pem.Decode(read("cert.pem"))
	k, err := x509.ParsePKCS8PrivateKey(kb.Bytes)
	if err != nil {
		m.t.Fatal(err)
	}
	key := k.(ed25519.PrivateKey)
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(read("ca.pem"))
	tc := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: pool, Certificates: []tls.Certificate{{Certificate: [][]byte{cb.Bytes}, PrivateKey: key}}}
	ctx := context.Background()
	ws, _, err := websocket.Dial(ctx, strings.Replace(b.DaemonURL, "https://", "wss://", 1)+"/v1/daemon", &websocket.DialOptions{HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: tc}}})
	if err != nil {
		m.t.Fatalf("raw daemon dial: %v", err)
	}
	nonce := make(chan string, 1)
	d := &RawDaemon{t: m, key: key, Runs: make(chan *pb.RunAssigned, 64), Relays: make(chan *pb.RelayRequest, 64), Frames: make(chan *pb.HostFrame, 256), Switches: make(chan *pb.SnapshotSwitch, 64)}
	d.conn = newConn(ws, func(ev *pb.Event) {
		if ra := ev.GetRunAssigned(); ra != nil {
			d.Runs <- ra
		}
		if r := ev.GetRelayRequest(); r != nil {
			d.Relays <- r
		}
		if sw := ev.GetSnapshotSwitch(); sw != nil {
			d.Switches <- sw
		}
		if f := ev.GetHostFrame(); f != nil {
			select {
			case d.Frames <- f:
			default:
			}
		}
		if c := ev.GetChallenge(); c != nil {
			select {
			case nonce <- c.Nonce:
			default:
			}
		}
	})
	go d.conn.serve(ctx)
	m.t.Cleanup(d.conn.close)
	select {
	case n := <-nonce:
		sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, []byte(n)))
		if _, err := d.Try(&pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{Signature: sig, Version: "dev", Facts: facts}}); err != nil {
			m.t.Fatalf("raw daemon hello: %v", err)
		}
	case <-time.After(10 * time.Second):
		m.t.Fatal("raw daemon: no challenge")
	}
	return d
}

// Try sends one daemon request.
func (d *RawDaemon) Try(p any) (*pb.Response, error) {
	req := &pb.Request{}
	setParams(req, p)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return d.conn.call(ctx, req)
}

// Write adds what the apps are shown to the journal of a run's agent, behind its line after, as one batch.
func (d *RawDaemon) Write(run string, after uint64, evs ...*pb.StreamEvent) (*pb.RunLinesAck, error) {
	lines := make([]*pb.AgentLine, len(evs))
	for i, ev := range evs {
		lines[i] = &pb.AgentLine{N: after + uint64(i) + 1, Run: run, Event: ev, More: true}
	}
	res, err := d.Try(&pb.Request_RunLines{RunLines: &pb.RunLines{Run: run, After: after, Lines: lines}})
	return res.GetRunLinesAck(), err
}

// Do sends one daemon request and fails the test on error.
func (d *RawDaemon) Do(p any) *pb.Response {
	d.t.t.Helper()
	res, err := d.Try(p)
	if err != nil {
		d.t.t.Fatalf("%T: %v", p, err)
	}
	return res
}

// RawPair is a pairing socket the test drives itself, for what `daemon pair` never sends: a signature that does not
// match its key.
type RawPair struct {
	t      *Broker
	conn   *conn
	key    ed25519.PrivateKey
	code   string
	nonces chan string
}

// RawPair opens the broker's pairing socket as a new computer that holds this setup code. It does not check the
// broker's certificate: what it tests is the broker's answer, not the pinning the real daemon does.
func (b *Broker) RawPair(code string) *RawPair {
	b.t.Helper()
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		b.t.Fatal(err)
	}
	_, fp, _ := strings.Cut(code, "#")
	tc := &tls.Config{MinVersion: tls.VersionTLS13, ServerName: common.ServerName(fp), InsecureSkipVerify: true}
	ctx := context.Background()
	ws, _, err := websocket.Dial(ctx, strings.Replace(b.DirectURL, "https://", "wss://", 1)+"/v1/pair", &websocket.DialOptions{HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: tc}}})
	if err != nil {
		b.t.Fatalf("raw pair dial: %v", err)
	}
	p := &RawPair{t: b, key: key, code: code, nonces: make(chan string, 1)}
	p.conn = newConn(ws, func(ev *pb.Event) {
		if c := ev.GetChallenge(); c != nil {
			select {
			case p.nonces <- c.Nonce:
			default:
			}
		}
	})
	go p.conn.serve(ctx)
	b.t.Cleanup(p.conn.close)
	return p
}

func (p *RawPair) try(params any) error {
	req := &pb.Request{}
	setParams(req, params)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := p.conn.call(ctx, req)
	return err
}

// Join redeems the setup code as a computer with this name.
func (p *RawPair) Join(name string) error {
	return p.try(&pb.Request_PairJoin{PairJoin: &pb.PairJoin{Code: p.code, PublicKey: base64.StdEncoding.EncodeToString(p.key.Public().(ed25519.PublicKey)), Facts: &pb.Machine{Name: name, Os: "linux", Arch: "amd64"}}})
}

// ProveWrong answers the challenge with a signature by another key.
func (p *RawPair) ProveWrong() error {
	p.t.t.Helper()
	var nonce string
	select {
	case nonce = <-p.nonces:
	case <-time.After(10 * time.Second):
		p.t.t.Fatal("raw pair: no challenge")
	}
	_, other, _ := ed25519.GenerateKey(nil)
	return p.try(&pb.Request_PairProve{PairProve: &pb.PairProve{Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(other, []byte(nonce)))}})
}

// Close drops the socket, as a pair command that stopped.
func (p *RawPair) Close() { p.conn.close() }

// Close drops the socket, as a computer that went away.
func (d *RawDaemon) Close() { d.conn.close() }
