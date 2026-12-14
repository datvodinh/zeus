package pairing

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"time"
)

// mediaRenew is how long before its end the media process's certificate is made again.
const mediaRenew = 30 * 24 * time.Hour

// MediaCert keeps the media process's certificate beside ca.pem in dir: media.pem and media.key, from this CA for
// a server, which computers check as they check the daemon listener's. It is made again when it is missing, broken,
// from another CA or within 30 days of its end, and says whether it was.
func (ca *CA) MediaCert(dir string) (bool, error) {
	certPath, keyPath := filepath.Join(dir, "media.pem"), filepath.Join(dir, "media.key")
	if pair, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		leaf, err := x509.ParseCertificate(pair.Certificate[0])
		if err == nil && time.Until(leaf.NotAfter) > mediaRenew {
			if _, err := leaf.Verify(x509.VerifyOptions{Roots: ca.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err == nil {
				return false, nil
			}
		}
	}
	certPEM, key, err := ca.ServerCert([]string{"media"})
	if err != nil {
		return false, err
	}
	kder, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return false, err
	}
	if err := writeAtomic(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kder})); err != nil {
		return false, err
	}
	return true, writeAtomic(certPath, certPEM)
}

// writeAtomic replaces path whole, so the media process never reads half a file.
func writeAtomic(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".media-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
