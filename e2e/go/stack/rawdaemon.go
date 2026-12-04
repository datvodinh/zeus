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

	pb "example.com/app/services/gen/protocolv1"
)

// RawDaemon is a daemon socket the test drives itself, with a paired machine's own key and certificate: for what a
// real daemon only does by accident, such as the same batch arriving twice at once.
type RawDaemon struct {
	t    *Machine
	conn *conn
	// Wakes are the coordinator turns the broker handed this computer.
	Wakes chan *pb.Wake
	// Relays are the relayed calls the broker passed to this computer.
	Relays chan *pb.RelayRequest
	// Frames are the frames the broker sent this computer as one that holds projects (Control reads its replies).
	Frames chan *pb.HostFrame
	key    ed25519.PrivateKey
}

// Raw connects as this machine (stop its daemon first: a second session replaces the first) and says hello.
func (m *Machine) Raw(b *Broker) *RawDaemon {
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
	d := &RawDaemon{t: m, key: key, Wakes: make(chan *pb.Wake, 64), Relays: make(chan *pb.RelayRequest, 64), Frames: make(chan *pb.HostFrame, 256)}
	d.conn = newConn(ws, func(ev *pb.Event) {
		if w := ev.GetWake(); w != nil {
			d.Wakes <- w
		}
		if r := ev.GetRelayRequest(); r != nil {
			d.Relays <- r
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
		if _, err := d.Try(&pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{Signature: sig, Version: "dev", Facts: &pb.Machine{Os: "linux", Harnesses: []string{"claude-code"}}}}); err != nil {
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

// Do sends one daemon request and fails the test on error.
func (d *RawDaemon) Do(p any) *pb.Response {
	d.t.t.Helper()
	res, err := d.Try(p)
	if err != nil {
		d.t.t.Fatalf("%T: %v", p, err)
	}
	return res
}
