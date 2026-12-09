package egress

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteTrustWritesTheCAAndABundleOfTheSystemRootsWithIt(t *testing.T) {
	sys := filepath.Join(t.TempDir(), "sys.pem")
	if err := os.WriteFile(sys, []byte("SYSTEM ROOTS"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", sys)
	dir := filepath.Join(t.TempDir(), "new", "trust")
	env, err := writeTrust(dir, []byte("RUN CA"))
	if err != nil {
		t.Fatal(err)
	}
	ca := filepath.Join(dir, "run-ca.pem")
	if b, _ := os.ReadFile(ca); string(b) != "RUN CA" {
		t.Fatalf("run-ca.pem holds %q", b)
	}
	if env["NODE_EXTRA_CA_CERTS"] != ca {
		t.Fatalf("NODE_EXTRA_CA_CERTS = %q, want %q", env["NODE_EXTRA_CA_CERTS"], ca)
	}
	bundle := filepath.Join(dir, "bundle.pem")
	if b, _ := os.ReadFile(bundle); string(b) != "SYSTEM ROOTS\nRUN CA" {
		t.Fatalf("bundle.pem holds %q", b)
	}
	for _, k := range []string{"SSL_CERT_FILE", "CURL_CA_BUNDLE", "REQUESTS_CA_BUNDLE", "GIT_SSL_CAINFO"} {
		if env[k] != bundle {
			t.Errorf("%s = %q, want %q", k, env[k], bundle)
		}
	}
	if b, _ := os.ReadFile(sys); string(b) != "SYSTEM ROOTS" {
		t.Fatal("the system's own bundle was changed")
	}
}

func TestWriteTrustFailsWhenItsFolderCannotBeMade(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := writeTrust(filepath.Join(file, "trust"), []byte("RUN CA")); err == nil {
		t.Fatal("no error for a folder under a file")
	}
}

func TestRootsAddsTheExtraFileAndRefusesAMissingOne(t *testing.T) {
	t.Parallel()
	ca, err := newRunCA()
	if err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(t.TempDir(), "extra.pem")
	if err := os.WriteFile(extra, ca.pem(), 0o600); err != nil {
		t.Fatal(err)
	}
	pool, err := Roots(extra)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range pool.Subjects() { //nolint:staticcheck // SA1019: the only way to see what a pool holds; this pool is not the system's alone
		found = found || bytes.Equal(s, ca.cert.RawSubject)
	}
	if !found {
		t.Error("the extra certificate is not in the pool")
	}
	if _, err := Roots(filepath.Join(t.TempDir(), "missing.pem")); err == nil {
		t.Error("no error for a missing extra file")
	}
	if pool, err := Roots(""); err != nil || pool == nil {
		t.Errorf("Roots(\"\") = %v, %v", pool, err)
	}
}
