package pairing

import (
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
)

// wrapPadded seals a key under another with AES Key Wrap with Padding (RFC 5649), the form OpenBao's Transit
// engine takes an imported key in. The Go standard library has no key wrap.
func wrapPadded(kek cipher.Block, key []byte) []byte {
	// The first half block: a fixed mark and the key's length, so the other side can check both.
	a := []byte{0xA6, 0x59, 0x59, 0xA6, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(a[4:], uint32(len(key)))
	// The half block, then the key filled up with zeros to whole half blocks.
	out := make([]byte, 8+(len(key)+7)/8*8)
	copy(out, a)
	copy(out[8:], key)
	if len(out) == 16 {
		kek.Encrypt(out, out)
		return out
	}
	// RFC 3394's wrap, with the half block above in place of its fixed start value.
	n := len(out)/8 - 1
	b := make([]byte, 16)
	var t [8]byte
	for j := range 6 {
		for i := 1; i <= n; i++ {
			copy(b, out[:8])
			copy(b[8:], out[i*8:i*8+8])
			kek.Encrypt(b, b)
			binary.BigEndian.PutUint64(t[:], uint64(n*j+i))
			subtle.XORBytes(out[:8], b[:8], t[:])
			copy(out[i*8:], b[8:])
		}
	}
	return out
}
