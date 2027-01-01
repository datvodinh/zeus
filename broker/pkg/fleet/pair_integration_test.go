//go:build integration

package fleet

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/common/wire"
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

func (j *joiner) join(code string) error {
	_, err := j.call(&pb.Request{Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{
		Code: code, PublicKey: base64.StdEncoding.EncodeToString(j.pub),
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

func TestPairJoinRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	count := func() (n int) {
		_ = r.pool.QueryRow(ctx, `SELECT count(*) FROM machines`).Scan(&n)
		return n
	}
	t.Run("a wrong code", func(t *testing.T) {
		if err := r.dial(t, nil).join("AAAA-BBBB#" + r.ca.Fingerprint()); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("an empty code", func(t *testing.T) {
		if err := r.dial(t, nil).join(""); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("an oversized code", func(t *testing.T) {
		if err := r.dial(t, nil).join(strings.Repeat("A", 1<<20)); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a code used before", func(t *testing.T) {
		code := r.code(t, &pb.SetupCodeCreate{})
		if err := r.dial(t, nil).join(code); err != nil {
			t.Fatal(err)
		}
		before := count()
		if err := r.dial(t, nil).join(code); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
		if count() != before {
			t.Fatal("a used code made a machine")
		}
	})
	t.Run("an expired code", func(t *testing.T) {
		if err := r.q.CreateSetupCode(ctx, store.CreateSetupCodeParams{
			CodeHash: pairing.HashCode("EXPD-CODE"), Name: "late", Role: "computer", ExpiresAt: pgval.Tsz(time.Now().Add(-time.Second)),
		}); err != nil {
			t.Fatal(err)
		}
		if err := r.dial(t, nil).join("EXPD-CODE"); !refused(err, "unauthorized") {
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
		if err := j.join(code); err != nil {
			t.Fatalf("the code was spent by a refused join: %v", err)
		}
	})
	t.Run("a computer you removed stays out", func(t *testing.T) {
		_, key, _ := ed25519.GenerateKey(nil)
		if err := r.dial(t, key).join(r.code(t, &pb.SetupCodeCreate{})); err != nil {
			t.Fatal(err)
		}
		m, _ := r.q.GetMachineByKey(ctx, key.Public().(ed25519.PublicKey))
		if err := r.machines.Decide(ctx, "u_me", m.ID, "revoke"); err != nil {
			t.Fatal(err)
		}
		code := r.code(t, &pb.SetupCodeCreate{})
		err := r.dial(t, key).join(code)
		if we, _ := errors.AsType[*wire.Error](err); we == nil || we.Code != "conflict" || we.Reason != "removed" {
			t.Fatalf("got %v", err)
		}
		if err := r.dial(t, nil).join(code); err != nil {
			t.Fatalf("the code it came with is spent: %v", err)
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
		if err := j.join(r.code(t, &pb.SetupCodeCreate{})); err != nil {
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
	if err := first.join(r.code(t, &pb.SetupCodeCreate{Name: "first name"})); err != nil {
		t.Fatal(err)
	}
	m, err := r.q.GetMachineByKey(ctx, first.pub)
	if err != nil {
		t.Fatal(err)
	}
	first.conn.Close("the pair command stopped")

	again := r.dial(t, key)
	if err := again.join(r.code(t, &pb.SetupCodeCreate{Name: "second name"})); err != nil {
		t.Fatal(err)
	}
	done := again.proveLater()
	asked := wait(t, r.host.asked, "the approval request")
	if asked.ID != m.ID || asked.Name != "first name" {
		t.Fatalf("asked to approve %+v, want the computer that joined first", asked)
	}
	if err := r.machines.Decide(ctx, "u_me", m.ID, "approve"); err != nil {
		t.Fatal(err)
	}
	if p := wait(t, done, "the pairing result"); p.err != nil || p.res.MachineId != m.ID {
		t.Fatalf("got %v, %v", p.res, p.err)
	}

	third := r.dial(t, key)
	if err := third.join(r.code(t, &pb.SetupCodeCreate{})); err != nil {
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

// Only a computer you removed hears so, since it unpairs itself then.
func TestOnlyARemovedComputerIsToldSo(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	j := r.dial(t, nil)
	if err := j.join(r.code(t, &pb.SetupCodeCreate{})); err != nil {
		t.Fatal(err)
	}
	m, err := r.q.GetMachineByKey(ctx, j.pub)
	if err != nil {
		t.Fatal(err)
	}
	cert := func(id string, key ed25519.PublicKey) *http.Request {
		b, err := r.pairing.ca.ClientCert(id, key)
		if err != nil {
			t.Fatal(err)
		}
		return withCert(parsePEM(t, b))
	}
	other, _, _ := ed25519.GenerateKey(nil)
	for status, want := range map[string]int{machinePending: 403, machineApproved: 0, machineExpired: 403, machineRemoved: 410} {
		if _, err := r.q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: m.ID, Status: status}); err != nil {
			t.Fatal(err)
		}
		if _, _, code, why := r.pairing.CertMachine(cert(m.ID, j.pub)); code != want {
			t.Errorf("%s: %d %q, want %d", status, code, why, want)
		}
		if _, _, code, _ := r.pairing.CertMachine(cert(m.ID, other)); code != 403 {
			t.Errorf("a key that no computer has: %d", code)
		}
	}
}
