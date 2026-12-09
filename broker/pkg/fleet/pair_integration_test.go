//go:build integration

package fleet

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// joiner is a computer pairing over the socket: its key, its connection and the challenge it was sent.
type joiner struct {
	t      *testing.T
	pub    ed25519.PublicKey
	key    ed25519.PrivateKey
	conn   *wire.Conn
	nonces chan string
}

// dial opens the pairing socket of r as a computer with this key (a new one when nil).
func (r *rig) dial(t *testing.T, key ed25519.PrivateKey) *joiner {
	t.Helper()
	if key == nil {
		_, key, _ = ed25519.GenerateKey(nil)
	}
	srv := httptest.NewServer(http.HandlerFunc(r.pairing.Serve))
	t.Cleanup(srv.Close)
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ws, res, err := websocket.Dial(dctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil {
		_ = res.Body.Close()
	}
	j := &joiner{t: t, pub: key.Public().(ed25519.PublicKey), key: key, conn: wire.New(ws), nonces: make(chan string, 1)}
	j.conn.OnEvent = func(_ context.Context, ev *pb.Event) {
		if c := ev.GetChallenge(); c != nil {
			j.nonces <- c.Nonce
		}
	}
	sctx, stop := context.WithCancel(ctx)
	go func() { _ = j.conn.Serve(sctx) }()
	t.Cleanup(func() {
		j.conn.Close("test over")
		stop()
	})
	return j
}

func (j *joiner) call(req *pb.Request) (*pb.Response, error) {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return j.conn.Call(cctx, req)
}

func (j *joiner) join(code string, facts *pb.Machine) error {
	_, err := j.call(&pb.Request{Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{
		Code: code, PublicKey: base64.StdEncoding.EncodeToString(j.pub), Facts: facts,
	}}})
	return err
}

func (j *joiner) prove(sig string) (*pb.PairResult, error) {
	res, err := j.call(&pb.Request{Params: &pb.Request_PairProve{PairProve: &pb.PairProve{Signature: sig}}})
	return res.GetPairResult(), err
}

// signed is the signature over the challenge this joiner was sent.
func (j *joiner) signed() string {
	j.t.Helper()
	nonce := wait(j.t, j.nonces, "the challenge")
	return base64.StdEncoding.EncodeToString(ed25519.Sign(j.key, []byte(nonce)))
}

// code makes a setup code and returns it as the pairing screen shows it.
func (r *rig) code(t *testing.T, req *pb.SetupCodeCreate) string {
	t.Helper()
	sc, err := r.machines.SetupCode(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	return sc.Code
}

type proved struct {
	res *pb.PairResult
	err error
}

func (j *joiner) proveLater() <-chan proved {
	sig := j.signed()
	out := make(chan proved, 1)
	go func() {
		res, err := j.prove(sig)
		out <- proved{res, err}
	}()
	return out
}

func TestPairingGivesACertificateOnceYouApprove(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	j := r.dial(t, nil)
	code := r.code(t, &pb.SetupCodeCreate{Name: "build box", Role: "code", Env: "staging", Description: "for builds"})
	if err := j.join(code, &pb.Machine{Name: "its-hostname", Os: "linux", Arch: "arm64", Harnesses: []string{"codex"}}); err != nil {
		t.Fatal(err)
	}
	done := j.proveLater()
	asked := wait(t, r.host.asked, "the approval request")
	if asked.Name != "build box" || asked.Role != "code" || asked.Env != "staging" || asked.Os != "linux" || asked.Arch != "arm64" || asked.Status != "pending" {
		t.Fatalf("asked to approve %+v", asked)
	}
	if f := computers.FactsOf(asked); f.Description != "for builds" || !slices.Equal(f.Harnesses, []string{"codex"}) {
		t.Fatalf("its facts are %+v", f)
	}
	select {
	case p := <-done:
		t.Fatalf("a certificate came before the approval: %v, %v", p.res, p.err)
	default:
	}
	if err := r.machines.Decide(ctx, "u_me", asked.ID, "approve"); err != nil {
		t.Fatal(err)
	}
	p := wait(t, done, "the pairing result")
	if p.err != nil {
		t.Fatal(p.err)
	}
	if p.res.MachineId != asked.ID || p.res.DaemonUrl != "wss://daemon.example.com" || p.res.CaPem != string(r.ca.CertPEM) {
		t.Fatalf("the result is %v", p.res)
	}
	leaf := parsePEM(t, []byte(p.res.CertPem))
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: r.ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatalf("the certificate is not this broker's: %v", err)
	}
	if leaf.Subject.CommonName != asked.ID || !j.pub.Equal(leaf.PublicKey) {
		t.Fatalf("the certificate is for %q with another key", leaf.Subject.CommonName)
	}
	m, pub, status, why := r.pairing.CertMachine(withCert(leaf))
	if status != 0 || why != "" || m.ID != asked.ID || !pub.Equal(j.pub) {
		t.Fatalf("the certificate does not let the computer in: %d %q", status, why)
	}
}

func TestPairingDeniedGivesNoCertificate(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	j := r.dial(t, nil)
	if err := j.join(r.code(t, &pb.SetupCodeCreate{}), nil); err != nil {
		t.Fatal(err)
	}
	done := j.proveLater()
	asked := wait(t, r.host.asked, "the approval request")
	if err := r.machines.Decide(ctx, "u_me", asked.ID, "revoke"); err != nil {
		t.Fatal(err)
	}
	p := wait(t, done, "the pairing result")
	if !refused(p.err, "forbidden") || p.res.GetCertPem() != "" {
		t.Fatalf("after a denial: %v, %v", p.res, p.err)
	}
}

func TestPairingNamesTheComputerAfterItselfWhenTheCodeHasNoName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	j := r.dial(t, nil)
	if err := j.join(r.code(t, &pb.SetupCodeCreate{}), &pb.Machine{Name: "its-hostname"}); err != nil {
		t.Fatal(err)
	}
	m, err := r.q.GetMachineByKey(ctx, j.pub)
	if err != nil || m.Name != "its-hostname" || m.Role != "computer" || m.Env != "dev" || m.Status != "pending" {
		t.Fatalf("stored %+v, %v", m, err)
	}
}

func TestPairJoinTakesTheCodeAsYouWouldTypeIt(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for name, typed := range map[string]func(string) string{
		"without the fingerprint": func(c string) string { return strings.SplitN(c, "#", 2)[0] },
		"lower case, no dash": func(c string) string {
			return strings.ToLower(strings.ReplaceAll(strings.SplitN(c, "#", 2)[0], "-", ""))
		},
		"with spaces around": func(c string) string { return "  " + strings.SplitN(c, "#", 2)[0] + " " },
	} {
		if err := r.dial(t, nil).join(typed(r.code(t, &pb.SetupCodeCreate{})), nil); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPairJoinRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	count := func() (n int) {
		_ = r.pool.QueryRow(ctx, `SELECT count(*) FROM machines`).Scan(&n)
		return n
	}
	t.Run("a wrong code", func(t *testing.T) {
		if err := r.dial(t, nil).join("AAAA-BBBB#"+r.ca.Fingerprint(), nil); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("an empty code", func(t *testing.T) {
		if err := r.dial(t, nil).join("", nil); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("an oversized code", func(t *testing.T) {
		if err := r.dial(t, nil).join(strings.Repeat("A", 1<<20), nil); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a code used before", func(t *testing.T) {
		code := r.code(t, &pb.SetupCodeCreate{})
		if err := r.dial(t, nil).join(code, nil); err != nil {
			t.Fatal(err)
		}
		before := count()
		if err := r.dial(t, nil).join(code, nil); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
		if count() != before {
			t.Fatal("a used code made a machine")
		}
	})
	t.Run("an expired code", func(t *testing.T) {
		if err := r.q.CreateSetupCode(ctx, store.CreateSetupCodeParams{
			CodeHash: pairing.HashCode("EXPD-CODE"), Name: "late", Role: "computer", Env: "dev", ExpiresAt: pgval.Tsz(time.Now().Add(-time.Second)),
		}); err != nil {
			t.Fatal(err)
		}
		if err := r.dial(t, nil).join("EXPD-CODE", nil); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a bad key does not spend the code", func(t *testing.T) {
		code := r.code(t, &pb.SetupCodeCreate{})
		j := r.dial(t, nil)
		for name, key := range map[string]string{
			"not base64": "!!!", "empty": "", "too short": base64.StdEncoding.EncodeToString(j.pub[:31]),
			"too long": base64.StdEncoding.EncodeToString(append(slices.Clone(j.pub), 0)), "oversized": strings.Repeat("QUFB", 1<<16),
		} {
			_, err := j.call(&pb.Request{Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{Code: code, PublicKey: key}}})
			if !refused(err, "bad_request") {
				t.Errorf("%s: %v", name, err)
			}
		}
		if err := j.join(code, nil); err != nil {
			t.Fatalf("the code was spent by a refused join: %v", err)
		}
	})
	t.Run("a computer you removed stays out", func(t *testing.T) {
		_, key, _ := ed25519.GenerateKey(nil)
		if err := r.dial(t, key).join(r.code(t, &pb.SetupCodeCreate{}), nil); err != nil {
			t.Fatal(err)
		}
		m, _ := r.q.GetMachineByKey(ctx, key.Public().(ed25519.PublicKey))
		if err := r.machines.Decide(ctx, "u_me", m.ID, "revoke"); err != nil {
			t.Fatal(err)
		}
		if err := r.dial(t, key).join(r.code(t, &pb.SetupCodeCreate{}), nil); !refused(err, "conflict") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestPairProveRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	t.Run("before joining", func(t *testing.T) {
		if _, err := r.dial(t, nil).prove("AAAA"); !refused(err, "bad_request") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a request that is not pairing", func(t *testing.T) {
		if _, err := r.dial(t, nil).call(&pb.Request{Method: "machines.list"}); !refused(err, "bad_request") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a signature that does not match", func(t *testing.T) {
		j := r.dial(t, nil)
		if err := j.join(r.code(t, &pb.SetupCodeCreate{}), nil); err != nil {
			t.Fatal(err)
		}
		nonce := wait(t, j.nonces, "the challenge")
		_, other, _ := ed25519.GenerateKey(nil)
		good := ed25519.Sign(j.key, []byte(nonce))
		for name, sig := range map[string]string{
			"by another key":       base64.StdEncoding.EncodeToString(ed25519.Sign(other, []byte(nonce))),
			"over another message": base64.StdEncoding.EncodeToString(ed25519.Sign(j.key, []byte(nonce+"x"))),
			"truncated":            base64.StdEncoding.EncodeToString(good[:32]),
			"not base64":           "!!!",
			"empty":                "",
			"oversized":            strings.Repeat("QUFB", 1<<16),
		} {
			if res, err := j.prove(sig); !refused(err, "unauthorized") || res.GetCertPem() != "" {
				t.Errorf("%s: %v, %v", name, res, err)
			}
		}
		select {
		case m := <-r.host.asked:
			t.Fatalf("you were asked to approve %s although its key was never proved", m.ID)
		default:
		}
	})
}

func TestPairingCutOffGoesOnWithTheSameComputer(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, key, _ := ed25519.GenerateKey(nil)
	first := r.dial(t, key)
	if err := first.join(r.code(t, &pb.SetupCodeCreate{Name: "first name", Env: "prod"}), nil); err != nil {
		t.Fatal(err)
	}
	m, err := r.q.GetMachineByKey(ctx, first.pub)
	if err != nil {
		t.Fatal(err)
	}
	first.conn.Close("the pair command stopped")

	again := r.dial(t, key)
	if err := again.join(r.code(t, &pb.SetupCodeCreate{Name: "second name"}), nil); err != nil {
		t.Fatal(err)
	}
	done := again.proveLater()
	asked := wait(t, r.host.asked, "the approval request")
	if asked.ID != m.ID || asked.Name != "first name" || asked.Env != "prod" {
		t.Fatalf("asked to approve %+v, want the computer that joined first", asked)
	}
	if err := r.machines.Decide(ctx, "u_me", m.ID, "approve"); err != nil {
		t.Fatal(err)
	}
	if p := wait(t, done, "the pairing result"); p.err != nil || p.res.MachineId != m.ID {
		t.Fatalf("got %v, %v", p.res, p.err)
	}

	third := r.dial(t, key)
	if err := third.join(r.code(t, &pb.SetupCodeCreate{}), nil); err != nil {
		t.Fatal(err)
	}
	p := wait(t, third.proveLater(), "the pairing result")
	if p.err != nil || p.res.MachineId != m.ID {
		t.Fatalf("an approved computer pairing again: %v, %v", p.res, p.err)
	}
	select {
	case <-r.host.asked:
		t.Fatal("you were asked again for a computer you approved")
	default:
	}
}

func TestCertMachineLetsInOnlyTheApprovedComputerTheCertificateNames(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	issue := func(id string, pub ed25519.PublicKey) *x509.Certificate {
		b, err := r.ca.ClientCert(id, pub)
		if err != nil {
			t.Fatal(err)
		}
		return parsePEM(t, b)
	}
	okPub := r.add(t, "m_ok", "computer", "approved", "")
	pendingPub := r.add(t, "m_pending", "computer", "pending", "")
	gonePub := r.add(t, "m_gone", "computer", "revoked", "")
	stranger, _, _ := ed25519.GenerateKey(nil)

	m, pub, status, why := r.pairing.CertMachine(withCert(issue("m_ok", okPub)))
	if status != 0 || why != "" || m.ID != "m_ok" || !pub.Equal(okPub) {
		t.Fatalf("the approved computer: %d %q %q", status, why, m.ID)
	}
	refusedCerts := map[string]*x509.Certificate{
		"not approved yet":                  issue("m_pending", pendingPub),
		"removed":                           issue("m_gone", gonePub),
		"a key the records do not hold":     issue("m_ok", stranger),
		"another computer's name, own key":  issue("m_ok", pendingPub),
		"an approved key under a new name":  issue("m_other", okPub),
		"this broker's own CA certificate":  r.ca.Cert,
		"a certificate with no name at all": issue("", okPub),
	}
	for name, cert := range refusedCerts {
		m, pub, status, why := r.pairing.CertMachine(withCert(cert))
		if status != http.StatusForbidden || why != "machine not approved" || m.ID != "" || pub != nil {
			t.Errorf("%s: %d %q (machine %q)", name, status, why, m.ID)
		}
	}
}
