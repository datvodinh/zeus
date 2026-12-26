package daemon

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common"
	"example.com/app/shared/common/sealbox"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/update"
)

// alone keeps a running daemon off this computer's own agents: none on the PATH, no sign-ins, no keys.
func alone(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	for k, v := range map[string]string{
		"PATH": t.TempDir(), "HOME": home, "USERPROFILE": home, "CODEX_HOME": filepath.Join(home, "codex"),
		"CLAUDE_CONFIG_DIR": filepath.Join(home, "claude"), "ANTHROPIC_API_KEY": "", "OPENAI_API_KEY": "", "GEMINI_API_KEY": "",
		"XAI_API_KEY": "", "CLAUDE_CODE_OAUTH_TOKEN": "",
	} {
		t.Setenv(k, v)
	}
}

// running starts the daemon against the broker and stops it with the test.
func running(t *testing.T, st *State, b *tlsBroker) (*Daemon, context.CancelFunc, chan error) {
	t.Helper()
	return runningWith(t, st, b, Config{RecordsURL: noRecords})
}

func runningWith(t *testing.T, st *State, b *tlsBroker, cfg Config) (*Daemon, context.CancelFunc, chan error) {
	t.Helper()
	st.DaemonURL = b.srv.URL
	cfg.Rclone = "off" // or each daemon downloads one, and writes it when the test's folder is gone already
	d, err := New(st, cfg, quiet)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done, ended := make(chan error, 1), make(chan struct{})
	go func() {
		done <- d.Run(ctx)
		close(ended)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-ended:
		case <-time.After(30 * time.Second):
			t.Error("Run did not return when its context ended")
		}
	})
	return d, cancel, done
}

// await waits for the n-th request the broker received that pick accepts.
func (b *tlsBroker) await(t *testing.T, what string, n int, pick func(*pb.Request) bool) *pb.Request {
	t.Helper()
	deadline := time.After(30 * time.Second)
	for {
		seen := 0
		for _, r := range b.all() {
			if pick(r) {
				if seen++; seen == n {
					return r
				}
			}
		}
		select {
		case <-b.seen:
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatalf("the broker never received %s", what)
		}
	}
}

func isHello(r *pb.Request) bool     { return r.GetDaemonHello() != nil }
func isHeartbeat(r *pb.Request) bool { return r.GetHeartbeat() != nil }

func TestADaemonSaysHelloKeepsItsNewCertificateAndAnswersTheBroker(t *testing.T) {
	alone(t)
	a := newAuthority(t)
	st := pairedState(t, a)
	renewed := certPEM(a.issue(t, st.key.Public(), x509.ExtKeyUsageClientAuth))
	b := newTLSBroker(t, a, "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(_ *wire.Conn, req *pb.Request) (*pb.Response, error) {
		if req.GetDaemonHello() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_Hello{Hello: &pb.HelloResult{CertPem: renewed, HeartbeatS: 1}}}, nil
		}
		return nil, nil
	})
	d, cancel, done := running(t, st, b)
	hello := b.await(t, "the hello", 1, isHello).GetDaemonHello()
	sig, _ := base64.StdEncoding.DecodeString(hello.GetSignature())
	pub := st.key.Public().(ed25519.PublicKey)
	if !ed25519.Verify(pub, []byte("nonce-1"), sig) {
		t.Fatal("the hello does not sign the broker's nonce with the machine key")
	}
	if err := sealbox.CheckSig(pub, hello.GetBoxKey(), hello.GetBoxSig()); err != nil {
		t.Fatalf("the box key in the hello: %v", err)
	}
	if hello.GetVersion() != common.Version || hello.GetFacts().GetOs() == "" {
		t.Fatalf("hello = %v", hello)
	}
	// Started by hand, not by a service manager: the hello's Finish setup list starts with the service, and a
	// heartbeat repeats the list only when it changed.
	if items := hello.GetFacts().GetSetup(); len(items) == 0 || items[0].GetKey() != "service" {
		t.Fatalf("hello setup = %v", items)
	}
	if hb := b.await(t, "the first heartbeat", 1, isHeartbeat).GetHeartbeat(); hb.GetSetup() != nil {
		t.Fatalf("a heartbeat repeated an unchanged list: %v", hb.GetSetup())
	}
	if got, _ := os.ReadFile(filepath.Join(st.Dir, "cert.pem")); string(got) != renewed {
		t.Fatal("the certificate the broker sent with its hello was not kept")
	}
	b.await(t, "a second heartbeat", 2, isHeartbeat)
	conn := b.connections()[0]
	if err := conn.Push(t.Context(), &pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: "sandbox:none", On: true}}}); err != nil {
		t.Fatal(err)
	}
	if err := conn.Push(t.Context(), &pb.Event{Kind: &pb.Event_DesktopClose{DesktopClose: &pb.DesktopClose{Desktop: "sandbox:none"}}}); err != nil {
		t.Fatal(err)
	}
	if err := conn.Push(t.Context(), &pb.Event{Kind: &pb.Event_DiffGet{DiffGet: &pb.DiffGet{Id: "d1", Thread: "th_none"}}}); err != nil {
		t.Fatal(err)
	}
	rep := b.await(t, "the diff report", 1, func(r *pb.Request) bool { return r.GetDiffReport() != nil }).GetDiffReport()
	if rep.GetId() != "d1" || rep.GetFound() {
		t.Fatalf("diff report = %v", rep)
	}
	var we *wire.Error
	if _, err := conn.Call(t.Context(), &pb.Request{Method: "thread.list"}); !errors.As(err, &we) || we.Code != "forbidden" {
		t.Fatalf("a request to the daemon = %v, want forbidden: it takes none", err)
	}
	if _, err := d.Call(t.Context(), &pb.Request{Params: &pb.Request_DiffReport{DiffReport: &pb.DiffReport{Id: "from-a-part"}}}); err != nil {
		t.Fatalf("a part's call through the daemon's link: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v after its context ended", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Run did not return when its context ended")
	}
}

func TestADaemonWhoseHelloIsRefusedConnectsAgain(t *testing.T) {
	if testing.Short() {
		t.Skip("waits a second between connections")
	}
	alone(t)
	a := newAuthority(t)
	st := pairedState(t, a)
	b := newTLSBroker(t, a, "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(_ *wire.Conn, req *pb.Request) (*pb.Response, error) {
		if req.GetDaemonHello() != nil {
			return nil, wire.Errf("forbidden", "this computer was removed")
		}
		return nil, nil
	})
	running(t, st, b)
	b.await(t, "a second hello on a new connection", 2, isHello)
	if n := len(b.connections()); n < 2 {
		t.Fatalf("%d connections for two hellos", n)
	}
	for _, r := range b.all() {
		if r.GetHeartbeat() != nil {
			t.Fatal("a daemon whose hello was refused sent a heartbeat")
		}
	}
}

// The app that asked still waits when the connection its question came on ends: its answer goes out on the next one.
func TestAnAnswerToAnAppGoesOutOnTheNextConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("waits a second between connections")
	}
	alone(t)
	a := newAuthority(t)
	st := pairedState(t, a)
	var once sync.Once
	b := newTLSBroker(t, a, "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(c *wire.Conn, req *pb.Request) (*pb.Response, error) {
		if req.GetDaemonHello() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_Hello{Hello: &pb.HelloResult{HeartbeatS: 1}}}, nil
		}
		if req.GetRelayReply() != nil {
			once.Do(c.Drop)
		}
		return nil, nil
	})
	running(t, st, b)
	b.await(t, "the first heartbeat", 1, isHeartbeat)
	call := hostInfoCall(t, "prj_1")
	ask := &pb.RelayRequest{Id: "rl_1", Token: token(t, a.key, "tok_1", call, nil), Call: call}
	if err := b.connections()[0].Push(t.Context(), &pb.Event{Kind: &pb.Event_RelayRequest{RelayRequest: ask}}); err != nil {
		t.Fatal(err)
	}
	again := b.await(t, "the answer on the next connection", 2, func(r *pb.Request) bool { return r.GetRelayReply() != nil }).GetRelayReply()
	if again.Id != "rl_1" || again.GetResult().GetHostInfo().GetMachine() != "mac_test" {
		t.Fatalf("the answer = %v", again)
	}
}

// The last version waits until a new one connects, and has the agents again as soon as that one ends.
func TestANewVersionThatCannotOpenTheJournalsEnds(t *testing.T) {
	for _, trial := range []string{common.Version, ""} {
		alone(t)
		t.Setenv("DAEMON_UPDATE_TRIAL", trial)
		a := newAuthority(t)
		st := pairedState(t, a)
		if err := os.MkdirAll(filepath.Join(st.Dir, "agents.db", "in the way"), 0o700); err != nil {
			t.Fatal(err)
		}
		b := newTLSBroker(t, a, "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(*wire.Conn, *pb.Request) (*pb.Response, error) {
			return nil, nil
		})
		_, _, done := running(t, st, b)
		if trial == "" {
			b.await(t, "the hello of the only daemon there is", 1, isHello)
			continue
		}
		select {
		case err := <-done:
			if err == nil {
				t.Error("it does not say why it ended")
			}
		case <-time.After(30 * time.Second):
			t.Error("a new version goes on without the agents")
		}
		if n := len(b.all()); n > 0 {
			t.Errorf("it said hello: %d requests", n)
		}
	}
}

func TestADaemonRefusesABrokerOfAnotherCA(t *testing.T) {
	alone(t)
	st := pairedState(t, newAuthority(t))
	b := newTLSBroker(t, newAuthority(t), "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(*wire.Conn, *pb.Request) (*pb.Response, error) {
		return nil, nil
	})
	st.DaemonURL = b.srv.URL
	d, err := New(st, Config{RecordsURL: noRecords}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	var next *update.Release
	if err := d.session(t.Context(), &next); err == nil {
		t.Fatal("the daemon connected to a broker whose certificate is not from the CA it pinned")
	}
	if len(b.all()) != 0 {
		t.Fatal("the daemon said hello to a broker it does not trust")
	}
}
