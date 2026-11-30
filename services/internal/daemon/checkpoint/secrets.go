package checkpoint

import (
	"bytes"
	"io"
	"os"
	"path"

	"example.com/app/services/internal/common/secrets"
)

// Files whose names say they hold secrets never leave the computer, whatever they contain.
var secretNames = []string{
	".env", ".env.*", "*.pem", "*.key", "*.p12", "*.p8", "*.pfx", "*.keystore", "*.jks", "id_rsa*", "id_ed25519*", "id_ecdsa*",
	".npmrc", ".pypirc", ".netrc", "credentials.json", "credentials", "*.tfstate", "secrets.*",
}

// Scanner flags files that look like secrets: by name, by known secret shapes, or by values this computer was given.
type Scanner struct {
	Known [][]byte
}

// NameSecret reports whether a file name alone marks it as a secret.
func NameSecret(rel string) bool {
	base := path.Base(rel)
	for _, p := range secretNames {
		if ok, _ := path.Match(p, base); ok {
			return true
		}
	}
	return false
}

// Text reports whether the bytes hold a secret.
func (s Scanner) Text(b []byte) bool {
	if secrets.Match(b) {
		return true
	}
	for _, k := range s.Known {
		if len(k) >= 8 && bytes.Contains(b, k) {
			return true
		}
	}
	return false
}

// File reports whether the file at p (rel is its path in the work folder) is a secret. Only the first 4 MiB are read.
func (s Scanner) File(p, rel string) bool {
	if NameSecret(rel) {
		return true
	}
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	b, _ := io.ReadAll(io.LimitReader(f, 4<<20))
	return s.Text(b)
}
