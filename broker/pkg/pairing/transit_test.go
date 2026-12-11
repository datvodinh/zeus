package pairing

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/shared/common/relaytoken"
)

func TestOpenCAWithOpenBaoMakesTheKeyThereAndLeavesNoKeyFile(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	dir := filepath.Join(t.TempDir(), "ws")
	ca, err := OpenCA(context.Background(), dir, bao.transit())
	if err != nil {
		t.Fatalf("OpenCA: %v", err)
	}
	created, imported, _ := bao.counts()
	if created != 1 || imported != 0 {
		t.Fatalf("OpenBao made %d keys and took in %d, want 1 and 0", created, imported)
	}
	if _, err := os.Stat(filepath.Join(dir, "ca.key")); !os.IsNotExist(err) {
		t.Fatalf("ca.key is in the data folder although the key is in OpenBao (stat: %v)", err)
	}
	if ca.KeyFileRemoved {
		t.Fatal("KeyFileRemoved is set with no ca.key in the folder")
	}
	if !ca.Cert.PublicKey.(ed25519.PublicKey).Equal(bao.versions[0].Public()) {
		t.Fatal("the CA certificate does not carry OpenBao's key")
	}
	if err := ca.Cert.CheckSignatureFrom(ca.Cert); err != nil {
		t.Fatalf("the CA certificate is not signed by OpenBao's key: %v", err)
	}
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	certPEM, err := ca.ClientCert("m_1", pub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := firstCert(t, certPEM).Verify(x509.VerifyOptions{Roots: ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatalf("a machine certificate signed through OpenBao does not verify: %v", err)
	}
	tok, err := ca.RelayToken(relaytoken.Claims{ID: "t1", Machine: "m_1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := relaytoken.Verify(ca.Cert.PublicKey.(ed25519.PublicKey), tok); err != nil {
		t.Fatalf("a relay token signed through OpenBao does not verify: %v", err)
	}
}

func TestOpenCAWithOpenBaoReopensWithoutMakingAnotherKey(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	dir := t.TempDir()
	first, err := OpenCA(context.Background(), dir, bao.transit())
	if err != nil {
		t.Fatal(err)
	}
	second, err := OpenCA(context.Background(), dir, bao.transit())
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if first.Fingerprint() != second.Fingerprint() {
		t.Fatal("reopening gave another CA")
	}
	if created, imported, _ := bao.counts(); created != 1 || imported != 0 {
		t.Fatalf("after a reopen OpenBao made %d keys and took in %d, want 1 and 0", created, imported)
	}
}

func TestOpenCATakesAFileKeyIntoOpenBaoOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	before := openFileCA(t, dir)
	filePriv, err := readKey(filepath.Join(dir, "ca.key"))
	if err != nil {
		t.Fatal(err)
	}
	bao := newFakeBao(t)
	after, err := OpenCA(context.Background(), dir, bao.transit())
	if err != nil {
		t.Fatalf("OpenCA with OpenBao: %v", err)
	}
	if before.Fingerprint() != after.Fingerprint() {
		t.Fatal("the CA changed when its key moved: paired computers would lose their pin")
	}
	created, imported, _ := bao.counts()
	if created != 0 || imported != 1 {
		t.Fatalf("OpenBao made %d keys and took in %d, want 0 and 1", created, imported)
	}
	if !bytes.Equal(bao.versions[0], filePriv) {
		t.Fatal("the key OpenBao opened is not the key in ca.key")
	}
	if !after.KeyFileRemoved {
		t.Fatal("KeyFileRemoved is not set although ca.key was in the folder")
	}
	if _, err := os.Stat(filepath.Join(dir, "ca.key")); !os.IsNotExist(err) {
		t.Fatalf("ca.key is still in the folder once OpenBao signs with its key: %v", err)
	}
	again, err := OpenCA(context.Background(), dir, bao.transit())
	if err != nil {
		t.Fatalf("reopen without ca.key: %v", err)
	}
	if _, imported, _ := bao.counts(); imported != 1 {
		t.Fatalf("the key was taken in %d times, want once", imported)
	}
	if again.KeyFileRemoved || again.Fingerprint() != before.Fingerprint() {
		t.Fatal("the next start removed a file again, or opened another CA")
	}
}

func TestOpenCASignsWithTheVersionTheCertificateNames(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	dir := t.TempDir()
	if _, err := OpenCA(context.Background(), dir, bao.transit()); err != nil {
		t.Fatal(err)
	}
	bao.addVersion()
	ca, err := OpenCA(context.Background(), dir, bao.transit())
	if err != nil {
		t.Fatalf("reopen after a rotation: %v", err)
	}
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	certPEM, err := ca.ClientCert("m_1", pub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := firstCert(t, certPEM).Verify(x509.VerifyOptions{Roots: ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatalf("after a rotation a machine certificate does not verify under the pinned CA: %v", err)
	}
	_, _, signed := bao.counts()
	for _, v := range signed {
		if v != 1 {
			t.Fatalf("signed with key versions %v, want only version 1", signed)
		}
	}
}

func TestOpenCAWithOpenBaoRefusals(t *testing.T) {
	t.Parallel()
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecDER, _ := x509.MarshalPKIXPublicKey(&ec.PublicKey)
	ecPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: ecDER}))
	wrappingAnswers := func(pub string) func(w http.ResponseWriter, r *http.Request) bool {
		return func(w http.ResponseWriter, r *http.Request) bool {
			if !strings.HasSuffix(r.URL.Path, "/wrapping_key") {
				return false
			}
			answer(w, http.StatusOK, map[string]any{"data": map[string]any{"public_key": pub}})
			return true
		}
	}
	signAnswers := func(sig string) func(w http.ResponseWriter, r *http.Request) bool {
		return func(w http.ResponseWriter, r *http.Request) bool {
			if !strings.Contains(r.URL.Path, "/sign/") {
				return false
			}
			answer(w, http.StatusOK, map[string]any{"data": map[string]any{"signature": sig}})
			return true
		}
	}
	otherSig := base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	cases := []struct {
		name string
		// fileCA makes a CA whose key is a file first, so OpenBao has to take it in.
		fileCA bool
		setup  func(t *testing.T, dir string, bao *fakeBao, tr *Transit)
		want   string
	}{
		{"the token file is missing", false, func(_ *testing.T, _ string, _ *fakeBao, tr *Transit) { tr.TokenFile += ".gone" }, "openbao token"},
		{"the token is refused", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.token = "another" }, "403 Forbidden: permission denied"},
		{"OpenBao is not there", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.srv.Close() }, "openbao keys"},
		{"the key has another type", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.addVersion()
			bao.keyType = "aes256-gcm96"
		}, "is aes256-gcm96, not ed25519"},
		{"the answer is not JSON", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = func(w http.ResponseWriter, _ *http.Request) bool {
				_, _ = w.Write([]byte("<html>gateway</html>"))
				return true
			}
		}, "not ed25519"},
		{"the answer's data has another shape", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = func(w http.ResponseWriter, _ *http.Request) bool {
				_, _ = w.Write([]byte(`{"data":{"type":7,"keys":"none"}}`))
				return true
			}
		}, "json"},
		{"making the key fails", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method != http.MethodPost {
					return false
				}
				refuse(w, http.StatusInternalServerError, "sealed")
				return true
			}
		}, "500 Internal Server Error: sealed"},
		{"the key is not there after it was made", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method != http.MethodPost {
					return false
				}
				w.WriteHeader(http.StatusNoContent)
				return true
			}
		}, "is not there after it was made"},
		{"OpenBao has another key than ca.pem", true, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.addVersion() }, "is not the one ca.pem was made with"},
		{"neither OpenBao nor the folder has the key", true, func(t *testing.T, dir string, _ *fakeBao, _ *Transit) { remove(t, dir, "ca.key") }, "neither in OpenBao (ca-ws1) nor in the data folder"},
		{"ca.key is not the key of ca.pem", true, func(t *testing.T, dir string, _ *fakeBao, _ *Transit) {
			_, priv, _ := ed25519.GenerateKey(rand.Reader)
			write(t, dir, "ca.key", pkcs8PEM(t, priv))
		}, "ca.key is not the key ca.pem was made with"},
		{"ca.pem is not an Ed25519 certificate", true, func(t *testing.T, dir string, _ *fakeBao, _ *Transit) {
			write(t, dir, "ca.pem", ecCertPEM(t, ec))
		}, "ca.pem is not an Ed25519 certificate"},
		{"no wrapping key in the answer", true, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.override = wrappingAnswers("") }, "no wrapping key in the answer"},
		{"the wrapping key is not a key", true, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = wrappingAnswers(string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte{1, 2, 3}})))
		}, "openbao: wrapping key"},
		{"the wrapping key is not RSA", true, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.override = wrappingAnswers(ecPEM) }, "the wrapping key is not RSA"},
		{"the import is refused", true, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = func(w http.ResponseWriter, r *http.Request) bool {
				if !strings.HasSuffix(r.URL.Path, "/import") {
					return false
				}
				refuse(w, http.StatusBadRequest, "import disabled")
				return true
			}
		}, "400 Bad Request: import disabled"},
		{"no signature in the answer", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.override = signAnswers("") }, "no signature in the answer"},
		{"the signature is not base64", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) { bao.override = signAnswers("vault:v1:!!!") }, "not an Ed25519 signature"},
		{"the signature is cut short", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = signAnswers("vault:v1:" + otherSig[:40])
		}, "not an Ed25519 signature"},
		{"signed with another key", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = signAnswers("vault:v1:" + otherSig)
		}, "signed with another key than it names"},
		{"signing is refused", false, func(_ *testing.T, _ string, bao *fakeBao, _ *Transit) {
			bao.override = func(w http.ResponseWriter, r *http.Request) bool {
				if !strings.Contains(r.URL.Path, "/sign/") {
					return false
				}
				refuse(w, http.StatusForbidden, "policy")
				return true
			}
		}, "openbao sign: 403 Forbidden: policy"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if c.fileCA {
				openFileCA(t, dir)
			}
			bao := newFakeBao(t)
			tr := bao.transit()
			c.setup(t, dir, bao, tr)
			_, err := OpenCA(context.Background(), dir, tr)
			if err == nil {
				t.Fatal("OpenCA opened the CA")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not say %q", err, c.want)
			}
		})
	}
}

// ecCertPEM is a self-signed certificate with an EC key: what ca.pem must not be.
func ecCertPEM(t *testing.T, key *ecdsa.PrivateKey) []byte {
	t.Helper()
	tmpl := &x509.Certificate{SerialNumber: serial()}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestOpenCAFailureNeverMakesACertificateForAKeyItCannotUse(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	tr := bao.transit()
	bao.token = "another"
	dir := filepath.Join(t.TempDir(), "ws")
	if _, err := OpenCA(context.Background(), dir, tr); err == nil {
		t.Fatal("OpenCA opened the CA with a refused token")
	}
	if _, err := os.Stat(filepath.Join(dir, "ca.pem")); !os.IsNotExist(err) {
		t.Fatalf("ca.pem was written although OpenBao refused (stat: %v)", err)
	}
}

func TestImportErrorDoesNotCarryTheKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	openFileCA(t, dir)
	bao := newFakeBao(t)
	var sent string
	bao.override = func(w http.ResponseWriter, r *http.Request) bool {
		if !strings.HasSuffix(r.URL.Path, "/import") {
			return false
		}
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(r.Body)
		sent = buf.String()
		refuse(w, http.StatusBadRequest, "no")
		return true
	}
	_, err := OpenCA(context.Background(), dir, bao.transit())
	if err == nil {
		t.Fatal("OpenCA opened the CA although the import was refused")
	}
	if !strings.Contains(sent, `"ciphertext":"`) {
		t.Fatalf("the import carried no ciphertext: %s", sent)
	}
	ct := sent[strings.Index(sent, `"ciphertext":"`)+len(`"ciphertext":"`):]
	if strings.Contains(err.Error(), ct[:24]) {
		t.Fatalf("the error carries the wrapped key: %v", err)
	}
}

func TestTransitKeySignsMessagesNotHashes(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	ca, err := OpenCA(context.Background(), t.TempDir(), bao.transit())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ca.key.Sign(nil, make([]byte, 32), crypto.SHA256); err == nil {
		t.Fatal("the OpenBao signer signed a hash")
	}
	msg := []byte("a message")
	sig, err := ca.key.Sign(nil, msg, crypto.Hash(0))
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(ca.key.Public().(ed25519.PublicKey), msg, sig) {
		t.Fatal("the signature does not verify with the signer's public key")
	}
	if sig2, err := ca.key.Sign(nil, msg, nil); err != nil || !bytes.Equal(sig, sig2) {
		t.Fatalf("signing with no options gave another answer (err %v)", err)
	}
}

func TestTransitReadsTheTokenOnEveryCall(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	tr := bao.transit()
	ca, err := OpenCA(context.Background(), t.TempDir(), tr)
	if err != nil {
		t.Fatal(err)
	}
	bao.mu.Lock()
	bao.token = "s.renewed"
	bao.mu.Unlock()
	if _, err := ca.RelayToken(relaytoken.Claims{ID: "t"}); err == nil {
		t.Fatal("signed with a token OpenBao no longer takes")
	}
	if err := os.WriteFile(tr.TokenFile, []byte("  s.renewed \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ca.RelayToken(relaytoken.Claims{ID: "t"}); err != nil {
		t.Fatalf("the renewed token in the file was not picked up: %v", err)
	}
}
