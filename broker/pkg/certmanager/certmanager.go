// Package certmanager gets and renews the broker's HTTPS certificates from an ACME server (Let's Encrypt by
// default) over HTTP-01, and keeps them in a folder so a restart asks for none.
package certmanager

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// Config says where certificates come from and for which host names.
type Config struct {
	// CacheDir keeps the account key and the certificates.
	CacheDir string
	// Hosts are the only names a certificate is asked for.
	Hosts []string
	// Email is the ACME account's contact for expiry notices; empty registers none.
	Email string
	// Directory is the ACME server's directory URL; empty is Let's Encrypt.
	Directory string
	// CAFile is a PEM bundle to trust for the ACME server itself (a private ACME server); empty trusts the system's.
	CAFile string
}

// Manager answers TLS handshakes with the certificate of the name asked for, getting it on first use.
type Manager struct {
	acme  *autocert.Manager
	hosts map[string]bool
}

// New makes a Manager. It reaches the ACME server only when a handshake needs a certificate it does not have.
func New(cfg Config) (*Manager, error) {
	if len(cfg.Hosts) == 0 {
		return nil, errors.New("certmanager: no host names")
	}
	if err := os.MkdirAll(cfg.CacheDir, 0o700); err != nil {
		return nil, fmt.Errorf("certmanager: %w", err)
	}
	m := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		Cache:      autocert.DirCache(cfg.CacheDir),
		HostPolicy: autocert.HostWhitelist(cfg.Hosts...),
		Email:      cfg.Email,
	}
	if cfg.Directory != "" || cfg.CAFile != "" {
		client, err := acmeClient(cfg)
		if err != nil {
			return nil, err
		}
		m.Client = client
	}
	hosts := make(map[string]bool, len(cfg.Hosts))
	for _, h := range cfg.Hosts {
		hosts[strings.ToLower(h)] = true
	}
	return &Manager{acme: m, hosts: hosts}, nil
}

func acmeClient(cfg Config) (*acme.Client, error) {
	c := &acme.Client{DirectoryURL: cfg.Directory}
	if c.DirectoryURL == "" {
		c.DirectoryURL = autocert.DefaultACMEDirectory
	}
	if cfg.CAFile != "" {
		pem, err := os.ReadFile(cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("certmanager: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("certmanager: no certificate in %s", cfg.CAFile)
		}
		c.HTTPClient = &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}}
	}
	return c, nil
}

// TLSConfig is for the HTTPS listener.
func (m *Manager) TLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:     tls.VersionTLS12,
		GetCertificate: m.acme.GetCertificate,
		NextProtos:     []string{"h2", "http/1.1", acme.ALPNProto},
	}
}

// HTTPHandler is for port 80: it answers the ACME server's challenges and sends everything else to the HTTPS
// origin, so the apps never run over plain HTTP. publicURL's port is kept, since the HTTPS port may not be 443.
func (m *Manager) HTTPHandler(publicURL string) http.Handler {
	port := ""
	if u, err := url.Parse(publicURL); err == nil {
		port = u.Port()
	}
	return m.acme.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if !m.hosts[strings.ToLower(host)] {
			http.NotFound(w, r)
			return
		}
		if port != "" {
			host = net.JoinHostPort(host, port)
		}
		http.Redirect(w, r, "https://"+host+r.URL.RequestURI(), http.StatusPermanentRedirect)
	}))
}

// HostsOf are the host names of the given origins, skipping empty ones.
func HostsOf(origins ...string) []string {
	var hosts []string
	for _, o := range origins {
		if u, err := url.Parse(o); err == nil && u.Hostname() != "" {
			hosts = append(hosts, u.Hostname())
		}
	}
	return hosts
}
