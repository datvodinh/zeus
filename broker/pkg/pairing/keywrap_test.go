package pairing

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"testing"
)

// unwrapPadded opens what wrapPadded sealed, as OpenBao does on import (RFC 5649, section 4.2).
func unwrapPadded(kek cipher.Block, in []byte) ([]byte, error) {
	if len(in) < 16 || len(in)%8 != 0 {
		return nil, errors.New("wrapped key is not whole half blocks")
	}
	out := bytes.Clone(in)
	n := len(out)/8 - 1
	if n == 1 {
		kek.Decrypt(out, out)
	} else {
		b := make([]byte, 16)
		for j := 5; j >= 0; j-- {
			for i := n; i >= 1; i-- {
				copy(b, out[:8])
				binary.BigEndian.PutUint64(b[:8], binary.BigEndian.Uint64(b[:8])^uint64(n*j+i))
				copy(b[8:], out[i*8:i*8+8])
				kek.Decrypt(b, b)
				copy(out[:8], b[:8])
				copy(out[i*8:], b[8:])
			}
		}
	}
	if !bytes.Equal(out[:4], []byte{0xA6, 0x59, 0x59, 0xA6}) {
		return nil, errors.New("wrapped key does not carry the mark")
	}
	size := int(binary.BigEndian.Uint32(out[4:8]))
	if size <= 8*(n-1) || size > 8*n {
		return nil, errors.New("wrapped key carries a wrong length")
	}
	for _, pad := range out[8+size:] {
		if pad != 0 {
			return nil, errors.New("wrapped key is not filled up with zeros")
		}
	}
	return out[8 : 8+size], nil
}

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWrapPaddedMatchesTheRFC5649Vectors(t *testing.T) {
	t.Parallel()
	kek, err := aes.NewCipher(mustHex(t, "5840df6e29b02af1ab493b705bf16ea1ae8338f4dcc176a8"))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct{ name, key, want string }{
		{"20 octets", "c37b7e6492584340bed12207808941155068f738", "138bdeaa9b8fa7fc61f97742e72248ee5ae6ae5360d1ae6a5f54f373fa543b6a"},
		{"7 octets", "466f7250617369", "afbeb0f07dfbf5419200f2ccb50bb24f"},
	} {
		if got := hex.EncodeToString(wrapPadded(kek, mustHex(t, v.key))); got != v.want {
			t.Errorf("%s: wrapped to %s, want %s", v.name, got, v.want)
		}
	}
}

func TestWrapPaddedOpensAgainAtEveryLength(t *testing.T) {
	t.Parallel()
	kek, err := aes.NewCipher(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	for size := 1; size <= 70; size++ {
		key := make([]byte, size)
		for i := range key {
			key[i] = byte(i*7 + size)
		}
		sealed := wrapPadded(kek, key)
		if want := 8 + (size+7)/8*8; len(sealed) != want {
			t.Fatalf("a %d byte key wrapped to %d bytes, want %d", size, len(sealed), want)
		}
		if bytes.Contains(sealed, key) && size > 4 {
			t.Fatalf("a %d byte key is readable in what it wrapped to", size)
		}
		got, err := unwrapPadded(kek, sealed)
		if err != nil {
			t.Fatalf("a %d byte key does not open again: %v", size, err)
		}
		if !bytes.Equal(got, key) {
			t.Fatalf("a %d byte key opened as %x, want %x", size, got, key)
		}
	}
}

func TestWrapPaddedIsBoundToTheWrappingKey(t *testing.T) {
	t.Parallel()
	one, _ := aes.NewCipher(bytes.Repeat([]byte{1}, 32))
	two, _ := aes.NewCipher(bytes.Repeat([]byte{2}, 32))
	sealed := wrapPadded(one, []byte("a CA key in PKCS#8, 48 bytes long, more or less."))
	if _, err := unwrapPadded(two, sealed); err == nil {
		t.Fatal("a key wrapped under one key opened under another")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := unwrapPadded(one, sealed); err == nil {
		t.Fatal("a wrapped key with a changed byte opened")
	}
}
