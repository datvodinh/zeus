package common

import (
	"testing"
)

func TestMachineFingerprintOfNoKeyIsEmpty(t *testing.T) {
	t.Parallel()
	for _, key := range [][]byte{nil, {}, make([]byte, 31), make([]byte, 33)} {
		if got := MachineFingerprint(key); got != "" {
			t.Fatalf("a %d-byte key gave %q, want none", len(key), got)
		}
	}
}
