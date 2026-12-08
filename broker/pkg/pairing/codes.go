package pairing

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// alphabet avoids look-alike characters.
const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// NewCode returns a one-use setup code like K7QX-9MPA.
func NewCode() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	var sb strings.Builder
	for i, c := range b {
		if i == 4 {
			sb.WriteByte('-')
		}
		sb.WriteByte(alphabet[int(c)%len(alphabet)])
	}
	return sb.String()
}

// HashCode normalizes and hashes a setup code for storage.
func HashCode(code string) []byte {
	c := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte(c))
	return sum[:]
}

// NewNonce returns a random challenge.
func NewNonce() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeB64(s string) ([]byte, error) {
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

// DecodeKey decodes a base64 Ed25519 public key.
func DecodeKey(s string) ([]byte, error) { return decodeB64(s) }
