package common

import (
	"crypto/ed25519"
	"crypto/sha256"
	"regexp"
	"strings"
	"testing"
)

func TestMachineFingerprint(t *testing.T) {
	t.Parallel()
	key := make([]byte, ed25519.PublicKeySize)
	for i := range key {
		key[i] = byte(i)
	}
	got := MachineFingerprint(key)
	if !regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{4} [0-9A-HJKMNP-TV-Z]{4} [0-9A-HJKMNP-TV-Z]{4}$`).MatchString(got) {
		t.Fatalf("fingerprint %q is not three groups of four Crockford characters", got)
	}
	if again := MachineFingerprint(append([]byte(nil), key...)); again != got {
		t.Fatalf("the same key gave %q and %q", got, again)
	}
	sum := sha256.Sum256(key)
	if want := crockford60(sum[:]); got != want {
		t.Fatalf("fingerprint %q, want %q", got, want)
	}
}

func TestMachineFingerprintOfNoKeyIsEmpty(t *testing.T) {
	t.Parallel()
	for _, key := range [][]byte{nil, {}, make([]byte, 31), make([]byte, 33)} {
		if got := MachineFingerprint(key); got != "" {
			t.Fatalf("a %d-byte key gave %q, want none", len(key), got)
		}
	}
}

// crockford60 spells the first 60 bits of b one bit at a time, apart from the code under test.
func crockford60(b []byte) string {
	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	var out strings.Builder
	for c := range 12 {
		v := 0
		for bit := range 5 {
			i := c*5 + bit
			v = v<<1 | int(b[i/8]>>(7-i%8)&1)
		}
		if c > 0 && c%4 == 0 {
			out.WriteByte(' ')
		}
		out.WriteByte(alphabet[v])
	}
	return out.String()
}
