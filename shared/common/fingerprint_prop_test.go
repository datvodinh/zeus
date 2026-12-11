package common

import (
	"crypto/ed25519"
	"testing"

	"pgregory.net/rapid"
)

// TestFingerprintChangesWithTheKey pins H2: a card whose key differs in any byte never shows the fingerprint the
// computer printed.
func TestFingerprintChangesWithTheKey(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		key := rapid.SliceOfN(rapid.Byte(), ed25519.PublicKeySize, ed25519.PublicKeySize).Draw(t, "key")
		i := rapid.IntRange(0, ed25519.PublicKeySize-1).Draw(t, "byte")
		flip := rapid.ByteRange(1, 255).Draw(t, "flip")
		other := append([]byte(nil), key...)
		other[i] ^= flip
		a, b := MachineFingerprint(key), MachineFingerprint(other)
		if a == "" || a == b {
			t.Fatalf("keys differing in byte %d both gave %q", i, a)
		}
		if MachineFingerprint(key) != a {
			t.Fatal("the same key gave two fingerprints")
		}
	})
}
