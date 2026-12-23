//go:build integration

package gateway

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/base64"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/broker/internal/gateway/editor"
	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// busyHost is the rest of the broker, whose part in a computer's hello lasts until free is closed.
type busyHost struct{ free chan struct{} }

func (busyHost) Emit(_ context.Context, _ string, ev *pb.StreamEvent) *pb.StreamEvent { return ev }
func (busyHost) ReplacePaused(context.Context)                                        {}
func (busyHost) Audit(context.Context, string, string, any)                           {}

func (h busyHost) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	<-h.free
	return &pb.Machine{Id: m.ID}
}

// stuckLink is a computer's line that is dead: ending it waits for a goodbye that never comes.
type stuckLink struct {
	fakeLink
	free chan struct{}
}

func (l *stuckLink) Close(string) { <-l.free }

// dial connects a paired computer over a real daemon socket. It says hello when it is challenged and answers what it
// is asked at once; greeted is closed when the broker took the hello.
func (w *world) dial(t *testing.T, host DaemonHost, id string) <-chan struct{} {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := pairing.OpenCA(t.Context(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	q := store.New(w.pool)
	if _, err := q.CreateMachine(t.Context(), store.CreateMachineParams{ID: id, Name: id, Role: "code", Os: "linux", Arch: "amd64", Facts: []byte("{}"), PublicKey: pub}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetMachineStatus(t.Context(), store.SetMachineStatusParams{ID: id, Status: "approved"}); err != nil {
		t.Fatal(err)
	}
	hub, err := editor.New(editor.Config{}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	daemons := NewDaemons(DaemonConfig{MoveAfter: time.Hour}, q, ca, w.fl.Online, fleet.NewPairing(q, ca, "", nil),
		fleet.NewInstalls(fleet.InstallConfig{}, q, w.fl.Online, quiet()), quiet(),
		Parts{Relay: w.relay, Homes: w.fl.Homes, Editor: hub, Project: w.local}, host)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(daemons.Serve))
	srv.TLS = &tls.Config{ClientAuth: tls.RequireAnyClientCert, MinVersion: tls.VersionTLS13}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	certPEM, err := ca.ClientCert(id, pub)
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(certPEM)
	client := srv.Client()
	client.Transport.(*http.Transport).TLSClientConfig.Certificates = []tls.Certificate{{Certificate: [][]byte{blk.Bytes}, PrivateKey: key}}
	ws, _, err := websocket.Dial(t.Context(), srv.URL, &websocket.DialOptions{HTTPClient: client})
	if err != nil {
		t.Fatal(err)
	}
	conn := wire.New(ws)
	greeted := make(chan struct{})
	conn.OnEvent = func(ctx context.Context, ev *pb.Event) {
		if c := ev.GetChallenge(); c != nil {
			sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, []byte(c.Nonce)))
			go func() {
				if _, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{Signature: sig}}}); err == nil {
					close(greeted)
				}
			}()
		}
		if rr := ev.GetRelayRequest(); rr != nil {
			go func() {
				_, _ = conn.Call(ctx, &pb.Request{Params: &pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: rr.Id, Result: &pb.RelayResult{}}}})
			}()
		}
	}
	go func() { _ = conn.Serve(context.WithoutCancel(t.Context())) }()
	t.Cleanup(conn.Drop)
	return greeted
}

// Apps ask a computer from the moment it counts as connected, so what it answers is taken from then on, also while
// the broker is still busy with its hello. An answer refused there left the app waiting for the whole time limit.
func TestAComputerIsHeardFromTheMomentItCanBeAsked(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	free := make(chan struct{})
	greeted := w.dial(t, busyHost{free: free}, "m1")
	homestest.Eventually(t, "the computer counts as connected", func() bool { return w.fl.Online.Get("m1") != nil })

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, err := w.relay.To(ctx, "u_ada", "m1", "p1", &pb.RelayCall{Call: &pb.RelayCall_HostInfo{}}); err != nil {
		t.Errorf("a computer asked while its hello goes on: %v, want its answer", err)
	}
	select {
	case <-greeted:
		t.Error("the hello was over before the question, so this shows nothing")
	default:
	}
	close(free)
	<-greeted
}

// A computer that comes back after its line died without a word is not kept waiting by the old line.
func TestAComputersOldLineDoesNotHoldUpItsNewOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	free := make(chan struct{})
	close(free)
	old := &stuckLink{free: make(chan struct{})}
	defer close(old.free)
	w.fl.Online.Add(computers.NewMachine("m1", "m1", old))

	select {
	case <-w.dial(t, busyHost{free: free}, "m1"):
	case <-time.After(5 * time.Second):
		t.Fatal("the computer's hello waits for its dead line to say goodbye")
	}
}
