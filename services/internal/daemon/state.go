package daemon

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"example.com/app/services/internal/daemon/keystore"
	"example.com/app/services/internal/daemon/update"
)

// State is what a paired machine keeps on disk (all files 0600 in a 0700 directory).
type State struct {
	Dir       string `json:"-"`
	MachineID string `json:"machine_id"`
	DaemonURL string `json:"daemon_url"`
	key       ed25519.PrivateKey
	// box is the key this computer takes sealed messages on.
	box *ecdh.PrivateKey
}

// Open loads the state directory, creating the machine key on first use.
func Open(dir string) (*State, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	k, err := keystore.LoadOrCreate(dir)
	if err != nil {
		return nil, err
	}
	box, err := keystore.LoadOrCreateBox(dir)
	if err != nil {
		return nil, err
	}
	s := &State{Dir: dir, key: k, box: box}
	if b, err := os.ReadFile(filepath.Join(dir, "machine.json")); err == nil {
		_ = json.Unmarshal(b, s)
	}
	return s, nil
}

// Paired reports whether pairing finished.
func (s *State) Paired() bool {
	_, err := os.Stat(filepath.Join(s.Dir, "cert.pem"))
	return s.MachineID != "" && err == nil
}

// save replaces each file whole (write, then rename), so a reader such as a download running beside a reconnect
// never sees a half-written certificate.
func (s *State) save(certPEM, caPEM string) error {
	if certPEM != "" {
		if err := writeWhole(filepath.Join(s.Dir, "cert.pem"), []byte(certPEM)); err != nil {
			return err
		}
	}
	if caPEM != "" {
		if err := writeWhole(filepath.Join(s.Dir, "ca.pem"), []byte(caPEM)); err != nil {
			return err
		}
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return writeWhole(filepath.Join(s.Dir, "machine.json"), b)
}

func writeWhole(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// tlsConfig presents the machine certificate and trusts only the broker CA.
func (s *State) tlsConfig() (*tls.Config, error) {
	certPEM, err := os.ReadFile(filepath.Join(s.Dir, "cert.pem"))
	if err != nil {
		return nil, err
	}
	caPEM, err := os.ReadFile(filepath.Join(s.Dir, "ca.pem"))
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(certPEM)
	if blk == nil {
		return nil, errors.New("cert.pem is not PEM")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("ca.pem is not PEM")
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		RootCAs:      pool,
		Certificates: []tls.Certificate{{Certificate: [][]byte{blk.Bytes}, PrivateKey: s.key}},
	}, nil
}

func (s *State) sign(nonce string) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(s.key, []byte(nonce)))
}

func (s *State) publicKey() string {
	return base64.StdEncoding.EncodeToString(s.key.Public().(ed25519.PublicKey))
}

// fingerprint matches the broker's CA fingerprint in setup codes.
func fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:]))[:16]
}

// PinReleaseKey stores the release public key at install; later releases must be signed by it.
func (s *State) PinReleaseKey(key string) error { return update.PinReleaseKey(s.Dir, key) }
