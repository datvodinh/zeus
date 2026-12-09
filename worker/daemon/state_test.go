package daemon

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestOpeningAStateFolderTwiceGivesTheSameKeys(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "state")
	a, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a.publicKey() != b.publicKey() || !bytes.Equal(a.box.Bytes(), b.box.Bytes()) {
		t.Fatal("the second open made new keys")
	}
	if a.Paired() {
		t.Fatal("a new state folder reads as paired")
	}
	if runtime.GOOS == "windows" {
		return
	}
	for _, name := range []string{"machine.key", "box.key"} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || st.Mode().Perm() != 0o600 {
			t.Fatalf("%s: %v, mode %v; want 0600", name, err, st.Mode().Perm())
		}
	}
	if st, _ := os.Stat(dir); st.Mode().Perm() != 0o700 {
		t.Fatalf("the folder's mode is %v, want 0700", st.Mode().Perm())
	}
}

func TestAStateFileThatDoesNotParseReadsAsNotPaired(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"empty":             "",
		"not JSON":          "machine_id=mac_1",
		"cut short":         `{"machine_id":"mac_1","daemon_u`,
		"the wrong shape":   `["mac_1"]`,
		"an id of a number": `{"machine_id":7}`,
		"far too large":     `{"machine_id":"` + strings.Repeat("x", 4<<20),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "machine.json"), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "cert.pem"), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
			st, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			if st.Paired() || st.MachineID != "" {
				t.Fatalf("read as paired: %+v", st)
			}
		})
	}
}

func TestAKeyFileThatIsNotAKeyStopsTheOpen(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{"machine.key": "not PEM", "box.key": "short"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(dir); err == nil {
			t.Fatalf("a %s that is not a key was opened", name)
		}
	}
}

func TestPairedNeedsBothTheIDAndTheCertificate(t *testing.T) {
	t.Parallel()
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st.MachineID = "mac_1"
	if st.Paired() {
		t.Fatal("paired with no certificate")
	}
	if err := st.save("CERT", ""); err != nil {
		t.Fatal(err)
	}
	if !st.Paired() {
		t.Fatal("not paired with an id and a certificate")
	}
	st.MachineID = ""
	if st.Paired() {
		t.Fatal("paired with no id")
	}
}

func TestSavingKeepsTheCertificateItIsNotGivenAndLeavesNoHalfFile(t *testing.T) {
	t.Parallel()
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st.MachineID, st.DaemonURL = "mac_1", "https://broker.example:8443"
	if err := st.save("CERT-1", "CA-1"); err != nil {
		t.Fatal(err)
	}
	if err := st.save("CERT-2", ""); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(st.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if read("cert.pem") != "CERT-2" || read("ca.pem") != "CA-1" {
		t.Fatalf("cert %q, ca %q", read("cert.pem"), read("ca.pem"))
	}
	left, _ := filepath.Glob(filepath.Join(st.Dir, "*.tmp"))
	if len(left) != 0 {
		t.Fatalf("half-written files left: %v", left)
	}
	again, err := Open(st.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if again.MachineID != "mac_1" || again.DaemonURL != "https://broker.example:8443" || !again.Paired() {
		t.Fatalf("read back %+v", again)
	}
}

func TestAFileThatCannotBePutInPlaceLeavesNoHalfFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "cert.pem")
	if err := os.MkdirAll(filepath.Join(target, "in-the-way"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeWhole(target, []byte("x")); err == nil {
		t.Fatal("a file replaced a folder that is not empty")
	}
	if _, err := os.Stat(target + ".tmp"); err == nil {
		t.Fatal("the half-written file stayed")
	}
}

func TestReachChangesOnlyTheURLAndOnlyForAPairedComputerWithAScheme(t *testing.T) {
	t.Parallel()
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Reach("https://new.example"); err == nil || !strings.Contains(err.Error(), "not paired") {
		t.Fatalf("an unpaired computer: %v", err)
	}
	st.MachineID, st.DaemonURL = "mac_1", "https://old.example"
	if err := st.save("CERT", "CA"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "new.example", "new.example:8443", "//new.example"} {
		if err := st.Reach(bad); err == nil || st.DaemonURL != "https://old.example" {
			t.Fatalf("%q: err %v, URL now %q", bad, err, st.DaemonURL)
		}
	}
	for give, want := range map[string]string{
		"https://new.example:8443/":  "https://new.example:8443",
		"via+https://new.example///": "via+https://new.example",
	} {
		if err := st.Reach(give); err != nil {
			t.Fatal(err)
		}
		again, err := Open(st.Dir)
		if err != nil {
			t.Fatal(err)
		}
		if again.DaemonURL != want || again.MachineID != "mac_1" {
			t.Fatalf("%q kept as %q (machine %q), want %q", give, again.DaemonURL, again.MachineID, want)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(st.Dir, "cert.pem")); string(b) != "CERT" {
		t.Fatalf("the certificate changed: %q", b)
	}
}

func TestASignatureChecksOutUnderThePublicKeyTheComputerGives(t *testing.T) {
	t.Parallel()
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pub, err := base64.StdEncoding.DecodeString(st.publicKey())
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("public key %q: %v", st.publicKey(), err)
	}
	sig, err := base64.StdEncoding.DecodeString(st.sign("nonce-1"))
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, []byte("nonce-1"), sig) || ed25519.Verify(pub, []byte("nonce-2"), sig) {
		t.Fatal("the signature is not of the nonce alone")
	}
}

func TestAFingerprintIs16LowerCaseBase32CharactersOfTheCertificate(t *testing.T) {
	t.Parallel()
	a, b := fingerprint([]byte("one certificate")), fingerprint([]byte("another"))
	if a == b || a != fingerprint([]byte("one certificate")) {
		t.Fatalf("%q and %q", a, b)
	}
	if len(a) != 16 || strings.Trim(a, "abcdefghijklmnopqrstuvwxyz234567") != "" {
		t.Fatalf("%q is not 16 lower-case base32 characters", a)
	}
	// SHA-256 of nothing starts e3b0c442 98fc1c14 9afb: its first 80 bits in base32.
	if got := fingerprint(nil); got != "4oymiquy7qobjgx3" {
		t.Fatalf("the fingerprint of nothing is %q", got)
	}
}

func TestTheTLSSetupIsRefusedWithoutAWholeCertificateAndCA(t *testing.T) {
	t.Parallel()
	ca := newAuthority(t)
	cases := []struct{ name, cert, ca, want string }{
		{"no certificate", "", ca.pem(), "cert.pem"},
		{"a certificate that is not PEM", "garbage", ca.pem(), "cert.pem is not PEM"},
		{"no CA", "-", "", "ca.pem"},
		{"a CA that is not PEM", "-", "garbage", "ca.pem is not PEM"},
		{"a CA cut short", "-", ca.pem()[:60], "ca.pem is not PEM"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			st, err := Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if c.cert == "-" {
				c.cert = certPEM(ca.issue(t, st.key.Public(), x509.ExtKeyUsageClientAuth))
			}
			st.MachineID = "mac_1"
			if err := st.save(c.cert, c.ca); err != nil {
				t.Fatal(err)
			}
			if _, err := st.tlsConfig(); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err %v, want one about %s", err, c.want)
			}
		})
	}
}

func TestTheBrokerCAKeyIsRefusedUnlessItIsAnEd25519Certificate(t *testing.T) {
	t.Parallel()
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "p256"}, NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	p256, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &ec.PublicKey, ec)
	if err != nil {
		t.Fatal(err)
	}
	good := newAuthority(t)
	cases := []struct{ name, ca, want string }{
		{"no file", "", "ca.pem"},
		{"not PEM", "garbage", "not PEM"},
		{"PEM that is not a certificate", "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n", "x509"},
		{"a certificate cut short", certPEM(good.cert.Raw[:len(good.cert.Raw)/2]), "x509"},
		{"a key that is not Ed25519", certPEM(p256), "not Ed25519"},
	}
	for _, c := range cases {
		st, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := st.save("", c.ca); err != nil {
			t.Fatal(err)
		}
		if _, err := st.caKey(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v, want one about %s", c.name, err, c.want)
		}
	}
	st := pairedState(t, good)
	if pub, err := st.caKey(); err != nil || !pub.Equal(good.key.Public()) {
		t.Fatalf("the pinned CA's key: %v", err)
	}
}

func TestAReleaseKeyIsPinnedOnceAndOnlyIfItIsAKey(t *testing.T) {
	t.Parallel()
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.PinReleaseKey("not a key"); err == nil {
		t.Fatal("a release key that is not one was pinned")
	}
	first := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, ed25519.PublicKeySize))
	second := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, ed25519.PublicKeySize))
	for _, k := range []string{first, second} {
		if err := st.PinReleaseKey(k); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(st.Dir, "release.pub")); strings.TrimSpace(string(b)) != first {
		t.Fatalf("pinned %q, want the first key", b)
	}
}
