package workspaces

import (
	"net/http"
	"path/filepath"
	"time"

	"example.com/app/broker/pkg/certmanager"
	"example.com/app/broker/pkg/s3relay"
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

// bucketRelay is app with workers' S3 requests passed on to the bucket's server, when the address workers are given
// for the bucket is the broker's own (-s3-public set to -public-url): a bucket only the broker's network reaches.
func (h *Host) bucketRelay(app http.Handler) (http.Handler, error) {
	if h.cfg.Blobs.Endpoint == "" || !s3relay.SameOrigin(h.cfg.Workers.Public, h.cfg.PublicURL) {
		return app, nil
	}
	h.logger.Info("relaying workers' requests for the bucket", "bucket", h.cfg.Blobs.Bucket, "to", h.cfg.Blobs.Endpoint)
	return s3relay.Wrap(app, h.cfg.Blobs.Endpoint, h.cfg.Blobs.Bucket)
}
