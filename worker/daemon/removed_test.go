package daemon

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a computer that was removed connected again and again for ever, and said that it was paired.
func TestARemovedComputerIsPairedNoMore(t *testing.T) {
	alone(t)
	a := newAuthority(t)
	st := pairedState(t, a)
	b := newTLSBroker(t, a, "/v1/daemon", nil, nil)
	var asked atomic.Int32
	b.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		http.Error(w, "removed", http.StatusGone)
	})
	_, _, done := running(t, st, b)
	if err := within(t, done, "end of Run"); !errors.Is(err, ErrRemoved) {
		t.Fatalf("Run = %v, want ErrRemoved", err)
	}
	if n := asked.Load(); n != 1 {
		t.Errorf("it connected %d times", n)
	}
	if err := PairedIn(st.Dir); !errors.Is(err, ErrRemoved) {
		t.Errorf("PairedIn = %v", err)
	}
	again, err := Open(st.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(again, Config{}, quiet); !errors.Is(err, ErrRemoved) {
		t.Errorf("the next daemon: %v", err)
	}
	if !again.key.Equal(st.key) || again.MachineID != "mac_test" {
		t.Error("what it was is not kept")
	}
}

// A computer that was removed pairs again with the one code it was given, as a new computer with a new key. Until the
// broker lets that one in, nothing that is kept changes.
func TestARemovedComputerPairsAsANewOne(t *testing.T) {
	t.Parallel()
	for _, approved := range []bool{true, false} {
		a := newAuthority(t)
		st := pairedState(t, a)
		st.Removed = true
		if err := st.save("", ""); err != nil {
			t.Fatal(err)
		}
		old, joins, fresh := st.publicKey(), 0, ""
		b := newTLSBroker(t, a, "/v1/pair", nil, func(c *wire.Conn, req *pb.Request) (*pb.Response, error) {
			if j := req.GetPairJoin(); j != nil {
				joins++
				if j.PublicKey == old {
					return nil, &wire.Error{Code: "conflict", Message: "removed", Reason: "removed"}
				}
				fresh = j.PublicKey
				challenge(c, "n")
				return nil, nil
			}
			if !approved {
				return nil, wire.Errf("forbidden", "pairing was denied")
			}
			pub, _ := base64.StdEncoding.DecodeString(fresh)
			return &pb.Response{Ok: true, Result: &pb.Response_PairResult{PairResult: &pb.PairResult{
				MachineId: "m_new", CaPem: a.pem(), CertPem: certPEM(a.issue(t, ed25519.PublicKey(pub), x509.ExtKeyUsageClientAuth)),
			}}}, nil
		})
		err := Pair(t.Context(), st, b.srv.URL, "SETUP1#"+fingerprint(a.cert.Raw), nil, func(string) {})
		kept, operr := Open(st.Dir)
		if operr != nil {
			t.Fatal(operr)
		}
		if joins != 2 {
			t.Errorf("approved %v: it joined %d times", approved, joins)
		}
		if approved && (err != nil || PairedIn(st.Dir) != nil || kept.publicKey() != fresh || kept.MachineID != "m_new") {
			t.Errorf("approved: %v, %v, %+v", err, PairedIn(st.Dir), kept)
		}
		if !approved && (err == nil || !errors.Is(PairedIn(st.Dir), ErrRemoved) || kept.publicKey() != old) {
			t.Errorf("denied: %v, %v, %+v", err, PairedIn(st.Dir), kept)
		}
	}
}

func TestAStateWithoutTheMarkIsPaired(t *testing.T) {
	t.Parallel()
	st := pairedState(t, newAuthority(t))
	if err := PairedIn(st.Dir); err != nil {
		t.Errorf("paired: %v", err)
	}
	if err := os.Remove(filepath.Join(st.Dir, "cert.pem")); err != nil {
		t.Fatal(err)
	}
	if err := PairedIn(st.Dir); !errors.Is(err, ErrNotPaired) {
		t.Errorf("no certificate: %v", err)
	}
}
