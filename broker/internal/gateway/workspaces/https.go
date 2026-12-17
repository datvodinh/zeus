package workspaces

import (
	"net/http"
	"path/filepath"
	"time"

	"example.com/app/broker/pkg/certmanager"
)

// httpsServers are the broker's own HTTPS listener and its port-80 companion, when TLS is on: the app handler
// behind certificates from ACME, kept in the data folder's certs/.
func (h *Host) httpsServers(app http.Handler) (https, acme *http.Server, err error) {
	if !h.cfg.TLS.On {
		return nil, nil, nil
	}
	m, err := certmanager.New(certmanager.Config{
		CacheDir:  filepath.Join(h.cfg.DataDir, "certs"),
		Hosts:     certmanager.HostsOf(h.cfg.PublicURL, h.cfg.EditorURL, h.cfg.ContentURL),
		Email:     h.cfg.TLS.Email,
		Directory: h.cfg.TLS.Directory,
		CAFile:    h.cfg.TLS.CAFile,
	})
	if err != nil {
		return nil, nil, err
	}
	https = &http.Server{Addr: h.cfg.TLS.HTTPSAddr, Handler: app, TLSConfig: m.TLSConfig(), ReadHeaderTimeout: 10 * time.Second}
	acme = &http.Server{Addr: h.cfg.TLS.ACMEAddr, Handler: m.HTTPHandler(h.cfg.PublicURL), ReadHeaderTimeout: 10 * time.Second}
	return https, acme, nil
}
