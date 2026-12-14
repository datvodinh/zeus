package pairing

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func mediaLeaf(t *testing.T, dir string) *x509.Certificate {
	t.Helper()
	pair, err := tls.LoadX509KeyPair(filepath.Join(dir, "media.pem"), filepath.Join(dir, "media.key"))
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return leaf
}

func TestTheMediaCertificateIsTheCAsAndKeptUntilItNearsItsEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ca, err := OpenCA(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if made, err := ca.MediaCert(dir); err != nil || !made {
		t.Fatalf("first MediaCert: made %v, %v", made, err)
	}
	leaf := mediaLeaf(t, dir)
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
		t.Fatalf("the media certificate is not the CA's for a server: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "media.key")); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("media.key: %v, %v", st, err)
	}
	if made, err := ca.MediaCert(dir); err != nil || made {
		t.Fatalf("a good certificate was made again: %v, %v", made, err)
	}
	other, err := OpenCA(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if made, err := other.MediaCert(dir); err != nil || !made {
		t.Fatalf("another CA's certificate was kept: %v, %v", made, err)
	}
	if !mediaLeaf(t, dir).NotAfter.After(time.Now().Add(300 * 24 * time.Hour)) {
		t.Fatal("the new certificate is not good for most of a year")
	}
	if err := os.WriteFile(filepath.Join(dir, "media.key"), []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	if made, err := other.MediaCert(dir); err != nil || !made {
		t.Fatalf("a broken key was kept: %v, %v", made, err)
	}
}
