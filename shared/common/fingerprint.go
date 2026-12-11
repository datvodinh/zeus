package common

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base32"
	"strings"
)

var crockford = base32.NewEncoding("0123456789ABCDEFGHJKMNPQRSTVWXYZ").WithPadding(base32.NoPadding)

// MachineFingerprint is what a person compares between the computer they set up and the pair card: the first 60
// bits of the SHA-256 of its Ed25519 public key in Crockford base32, three groups of four ("K7QF 2MXD 9RTA"). The
// daemon prints it and the broker shows it, from the same key. Anything but a 32-byte key has none.
func MachineFingerprint(publicKey []byte) string {
	if len(publicKey) != ed25519.PublicKeySize {
		return ""
	}
	sum := sha256.Sum256(publicKey)
	s := crockford.EncodeToString(sum[:8])[:12]
	return strings.Join([]string{s[:4], s[4:8], s[8:]}, " ")
}
