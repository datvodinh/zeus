package egress

import (
	"crypto/x509"
	"os"
	"path/filepath"
)

// systemBundles are where operating systems keep their root certificates as one PEM file.
var systemBundles = []string{
	"/etc/ssl/certs/ca-certificates.crt", // Debian, Ubuntu, Alpine
	"/etc/pki/tls/certs/ca-bundle.crt",   // Fedora, RHEL
	"/etc/ssl/ca-bundle.pem",             // openSUSE
	"/etc/ssl/cert.pem",                  // macOS, the BSDs
}

// writeTrust writes the files that make a run trust its CA into dir: the CA alone, and the system's roots with the
// CA added. It returns the variables that point the usual clients at them. A client that reads none of them (a Go
// program on macOS) does not trust the CA: its TLS check fails and it sends nothing.
func writeTrust(dir string, caPEM []byte) (map[string]string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	ca := filepath.Join(dir, "run-ca.pem")
	if err := os.WriteFile(ca, caPEM, 0o600); err != nil {
		return nil, err
	}
	env := map[string]string{"NODE_EXTRA_CA_CERTS": ca}
	var sys []byte
	if f := os.Getenv("SSL_CERT_FILE"); f != "" {
		sys, _ = os.ReadFile(f)
	}
	for _, f := range systemBundles {
		if len(sys) > 0 {
			break
		}
		sys, _ = os.ReadFile(f)
	}
	if len(sys) == 0 {
		return env, nil
	}
	bundle := filepath.Join(dir, "bundle.pem")
	if err := os.WriteFile(bundle, append(append(append([]byte{}, sys...), '\n'), caPEM...), 0o600); err != nil {
		return nil, err
	}
	for _, k := range []string{"SSL_CERT_FILE", "CURL_CA_BUNDLE", "REQUESTS_CA_BUNDLE", "GIT_SSL_CAINFO"} {
		env[k] = bundle
	}
	return env, nil
}

// Roots are the roots the proxy trusts the real hosts with: the system's, and the certificates in extra (a PEM
// file) when it is given, for a host signed by a company's own CA.
func Roots(extra string) (*x509.CertPool, error) {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if extra == "" {
		return pool, nil
	}
	b, err := os.ReadFile(extra)
	if err != nil {
		return nil, err
	}
	pool.AppendCertsFromPEM(b)
	return pool, nil
}
