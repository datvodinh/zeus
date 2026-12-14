package media

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"example.com/app/shared/common"
	"example.com/app/shared/media"
)

// reloadAfter is how long a read of the data folder holds: a new workspace or a renewed certificate is seen by then.
const reloadAfter = time.Minute

var errNoWorkspace = errors.New("media: no workspace with that CA")

// workspaces is each workspace's CA and the media process's certificate from it, read from the broker's data folder
// (ca.pem, media.pem and media.key in the folder itself and in each folder under it) and never written.
type workspaces struct {
	dir string
	log *slog.Logger

	mu     sync.Mutex
	byPin  map[string]*tls.Config
	loaded time.Time
}

// config answers a computer's hello with its workspace's certificate, chosen by the CA fingerprint in the server
// name, and asks for a machine certificate from that CA alone.
func (w *workspaces) config(hello *tls.ClientHelloInfo) (*tls.Config, error) {
	pin := common.FingerprintOf(hello.ServerName)
	if pin == "" {
		return nil, errNoWorkspace
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	c, ok := w.byPin[pin]
	if !ok || time.Since(w.loaded) > reloadAfter {
		if time.Since(w.loaded) > time.Second {
			w.load()
		}
		c, ok = w.byPin[pin]
	}
	if !ok {
		return nil, errNoWorkspace
	}
	return c, nil
}

func (w *workspaces) load() {
	w.loaded = time.Now()
	dirs := []string{w.dir}
	if entries, err := os.ReadDir(w.dir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				dirs = append(dirs, filepath.Join(w.dir, e.Name()))
			}
		}
	}
	byPin := map[string]*tls.Config{}
	for _, d := range dirs {
		pin, c, err := readWorkspace(d)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				w.log.Warn("media: a workspace's certificates", "dir", d, "err", err)
			}
			continue
		}
		byPin[pin] = c
	}
	w.byPin = byPin
}

func readWorkspace(dir string) (string, *tls.Config, error) {
	caPEM, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		return "", nil, err
	}
	blk, _ := pem.Decode(caPEM)
	if blk == nil {
		return "", nil, errors.New("ca.pem holds no certificate")
	}
	ca, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return "", nil, err
	}
	cert, err := tls.LoadX509KeyPair(filepath.Join(dir, "media.pem"), filepath.Join(dir, "media.key"))
	if err != nil {
		return "", nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	return common.CAFingerprint(ca.Raw), &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{media.ALPN},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
	}, nil
}
