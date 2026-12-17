package daemon

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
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
