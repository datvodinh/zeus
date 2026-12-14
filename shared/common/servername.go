package common

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"
)

// serverNameSuffix ends the TLS server name a computer asks for; the name never resolves and is not looked up.
const serverNameSuffix = ".ca.invalid"

// ServerName is the TLS server name a computer sends to its broker: the fingerprint of its workspace's CA. A
// broker serves several workspaces on one address and each has its own CA, so the name says which certificate to
// answer with before anything else is said.
func ServerName(caFingerprint string) string {
	return strings.ToLower(caFingerprint) + serverNameSuffix
}

// FingerprintOf is the CA fingerprint in a server name made by ServerName, "" for any other name.
func FingerprintOf(serverName string) string {
	fp, ok := strings.CutSuffix(strings.ToLower(serverName), serverNameSuffix)
	if !ok {
		return ""
	}
	return fp
}

// CAFingerprint names a workspace's CA by its DER certificate: the first 16 characters of the lowercase base32
// SHA-256, as ServerName carries it.
func CAFingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:]))[:16]
}
