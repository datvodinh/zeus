package daemon

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"strings"
	"testing"

	"example.com/app/shared/common"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// pairing is a broker that approves the computer that proves it holds the key it joined with.
func pairing(t *testing.T, a *authority, daemonURL string, withResult bool) *tlsBroker {
	t.Helper()
	var joined ed25519.PublicKey
	return newTLSBroker(t, a, "/v1/pair", nil, func(c *wire.Conn, req *pb.Request) (*pb.Response, error) {
		if j := req.GetPairJoin(); j != nil {
			if strings.HasPrefix(j.GetCode(), "USED#") {
				return nil, wire.Errf("forbidden", "that setup code was used before")
			}
			joined, _ = base64.StdEncoding.DecodeString(j.GetPublicKey())
			challenge(c, "nonce-for-pairing")
			return nil, nil
		}
		sig, _ := base64.StdEncoding.DecodeString(req.GetPairProve().GetSignature())
		if len(joined) != ed25519.PublicKeySize || !ed25519.Verify(joined, []byte("nonce-for-pairing"), sig) {
			return nil, wire.Errf("forbidden", "the signature is wrong")
		}
		if !withResult {
			return nil, nil
		}
		return &pb.Response{Ok: true, Result: &pb.Response_PairResult{PairResult: &pb.PairResult{
			MachineId: "mac_new", DaemonUrl: daemonURL, CaPem: a.pem(),
			CertPem: certPEM(a.issue(t, joined, x509.ExtKeyUsageClientAuth)),
		}}}, nil
	})
}

func TestPairRedeemsTheCodeProvesItsKeyAndKeepsWhatTheBrokerIssued(t *testing.T) {
	t.Parallel()
	a := newAuthority(t)
	b := pairing(t, a, "", true)
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	code := "SETUP1#" + strings.ToUpper(fingerprint(a.cert.Raw))
	facts := &pb.Machine{Name: "studio", Os: "macos"}
	if err := Pair(t.Context(), st, b.srv.URL, code, facts, func(s string) { said = append(said, s) }); err != nil {
		t.Fatalf("Pair: %v", err)
	}
	if !st.Paired() || st.MachineID != "mac_new" || st.DaemonURL != b.srv.URL {
		t.Fatalf("state = %+v: with no URL from the broker it keeps the one it dialed", st)
	}
	if len(said) != 2 || !strings.HasPrefix(said[0], "Waiting for you to approve") || !strings.HasPrefix(said[1], "Paired as mac_new.") {
		t.Fatalf("said %q", said)
	}
	join := b.all()[0].GetPairJoin()
	if join.GetCode() != code || join.GetFacts().GetName() != "studio" || join.GetPublicKey() != st.publicKey() {
		t.Fatalf("the broker was joined with %v", join)
	}
	key, _ := base64.StdEncoding.DecodeString(join.GetPublicKey())
	if fp := common.MachineFingerprint(key); fp == "" || !strings.Contains(said[0], "Fingerprint "+fp+": check the card shows the same.") {
		t.Fatalf("while it waits it said %q, want the fingerprint %q of the key it joined with", said[0], fp)
	}
	again, err := Open(dir)
	if err != nil || !again.Paired() || again.MachineID != "mac_new" {
		t.Fatalf("the pairing did not survive a restart: %+v, %v", again, err)
	}
	if _, err := again.tlsConfig(); err != nil {
		t.Fatalf("the saved certificate and CA do not make a TLS setup: %v", err)
	}
	if ca, err := again.caCert(); err != nil || !ca.Equal(a.cert) {
		t.Fatalf("the pinned CA is not the broker's: %v", err)
	}
}

func TestPairKeepsTheURLTheBrokerNames(t *testing.T) {
	t.Parallel()
	a := newAuthority(t)
	b := pairing(t, a, "via+https://agents.example.com", true)
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := Pair(t.Context(), st, b.srv.URL, "SETUP1#"+fingerprint(a.cert.Raw), nil, func(string) {}); err != nil {
		t.Fatalf("Pair: %v", err)
	}
	if st.DaemonURL != "via+https://agents.example.com" {
		t.Fatalf("DaemonURL = %q", st.DaemonURL)
	}
}

func TestPairRefusals(t *testing.T) {
	t.Parallel()
	a, other := newAuthority(t), newAuthority(t)
	good := pairing(t, a, "", true)
	silent := pairing(t, a, "", false)
	fp := fingerprint(a.cert.Raw)
	cases := []struct {
		name, url, code, want string
	}{
		{"a code without its fingerprint", good.srv.URL, "SETUP1", "the setup code needs its #fingerprint part"},
		{"a code with an empty fingerprint", good.srv.URL, "SETUP1#", "the setup code needs its #fingerprint part"},
		{"a fingerprint of another broker", good.srv.URL, "SETUP1#" + fingerprint(other.cert.Raw), "reach the broker: "},
		{"a fingerprint cut short", good.srv.URL, "SETUP1#" + fp[:8], "reach the broker: "},
		{"a broker that is not there", "https://127.0.0.1:1", "SETUP1#" + fp, "reach the broker: "},
		{"a code the broker refuses", good.srv.URL, "USED#" + fp, "forbidden: that setup code was used before"},
		{"a broker that approves with no result", silent.srv.URL, "SETUP1#" + fp, "no pairing result"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			st, err := Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			err = Pair(t.Context(), st, c.url, c.code, nil, func(string) {})
			if err == nil || !strings.HasPrefix(err.Error(), c.want) {
				t.Fatalf("Pair = %v, want %q", err, c.want)
			}
			if st.Paired() {
				t.Fatal("a refused pairing left the computer paired")
			}
		})
	}
	for _, req := range good.all() {
		if j := req.GetPairJoin(); j != nil && j.GetCode() != "USED#"+fp {
			t.Errorf("a code went to a broker whose certificate was not the code's: %q", j.GetCode())
		}
	}
}

func TestVerifyChainTakesOnlyALeafTheCASigned(t *testing.T) {
	t.Parallel()
	a, other := newAuthority(t), newAuthority(t)
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := a.issue(t, pub, x509.ExtKeyUsageServerAuth)
	if err := verifyChain(server, a.cert.Raw); err != nil {
		t.Fatalf("a server certificate of the CA: %v", err)
	}
	refused := map[string][2][]byte{
		"a leaf of another CA":   {server, other.cert.Raw},
		"a client certificate":   {a.issue(t, pub, x509.ExtKeyUsageClientAuth), a.cert.Raw},
		"a leaf that is not DER": {[]byte("junk"), a.cert.Raw},
		"a CA that is not DER":   {server, []byte("junk")},
		"a truncated leaf":       {server[:len(server)/2], a.cert.Raw},
		"nothing":                {nil, nil},
	}
	for name, c := range refused {
		if err := verifyChain(c[0], c[1]); err == nil {
			t.Errorf("%s was verified", name)
		}
	}
}
