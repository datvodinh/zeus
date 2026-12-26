package sealbox

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestSealedMessageOpensWithItsKeyAndInfo(t *testing.T) {
	t.Parallel()
	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	for _, plain := range [][]byte{nil, []byte("x"), bytes.Repeat([]byte("secret "), 10_000)} {
		sealed, err := Seal(key.PublicKey().Bytes(), "info", plain)
		if err != nil {
			t.Fatal(err)
		}
		if len(plain) > 16 && bytes.Contains(sealed, plain) {
			t.Fatal("the sealed bytes hold the plain text")
		}
		got, err := Open(key, "info", sealed)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("Open = %d bytes, %v; want %d bytes", len(got), err, len(plain))
		}
	}
}

func TestSealingTwiceGivesDifferentBytes(t *testing.T) {
	t.Parallel()
	key, _ := NewKey()
	a, _ := Seal(key.PublicKey().Bytes(), "i", []byte("same"))
	b, _ := Seal(key.PublicKey().Bytes(), "i", []byte("same"))
	if bytes.Equal(a, b) {
		t.Fatal("two seals of one message are the same bytes")
	}
}

func TestOpenRefusesWhatWasNotSealedForIt(t *testing.T) {
	t.Parallel()
	key, _ := NewKey()
	other, _ := NewKey()
	sealed, err := Seal(key.PublicKey().Bytes(), "info", []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	flipped := bytes.Clone(sealed)
	flipped[len(flipped)-1] ^= 1
	head := bytes.Clone(sealed)
	head[0] ^= 1
	cases := []struct {
		name string
		open func() ([]byte, error)
	}{
		{"another key", func() ([]byte, error) { return Open(other, "info", sealed) }},
		{"another info", func() ([]byte, error) { return Open(key, "info2", sealed) }},
		{"empty info", func() ([]byte, error) { return Open(key, "", sealed) }},
		{"a changed last byte", func() ([]byte, error) { return Open(key, "info", flipped) }},
		{"a changed first byte", func() ([]byte, error) { return Open(key, "info", head) }},
		{"cut short", func() ([]byte, error) { return Open(key, "info", sealed[:len(sealed)-1]) }},
		{"only the encapsulated key", func() ([]byte, error) { return Open(key, "info", sealed[:32]) }},
		{"ten bytes", func() ([]byte, error) { return Open(key, "info", sealed[:10]) }},
		{"nothing", func() ([]byte, error) { return Open(key, "info", nil) }},
		{"bytes after the end", func() ([]byte, error) { return Open(key, "info", append(bytes.Clone(sealed), 0)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got, err := tc.open(); err == nil {
				t.Fatalf("opened to %q", got)
			}
		})
	}
}

func TestSealRefusesAKeyThatIsNotX25519(t *testing.T) {
	t.Parallel()
	for _, key := range [][]byte{nil, make([]byte, 31), make([]byte, 33)} {
		if _, err := Seal(key, "info", []byte("x")); err == nil {
			t.Fatalf("sealed for a key of %d bytes", len(key))
		}
	}
}

func TestCheckSigAcceptsOnlyTheMachinesOwnWordForThatKey(t *testing.T) {
	t.Parallel()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	box, _ := NewKey()
	key := box.PublicKey().Bytes()
	sig := SignKey(priv, key)
	if err := CheckSig(pub, key, sig); err != nil {
		t.Fatal(err)
	}
	otherBox, _ := NewKey()
	cases := []struct {
		name     string
		pub      ed25519.PublicKey
		key, sig []byte
	}{
		{"another computer's key", otherPub, key, sig},
		{"another box key", pub, otherBox.PublicKey().Bytes(), sig},
		{"box key of 31 bytes", pub, key[:31], SignKey(priv, key[:31])},
		{"box key of 33 bytes", pub, append(bytes.Clone(key), 0), SignKey(priv, append(bytes.Clone(key), 0))},
		{"no signature", pub, key, nil},
		{"short signature", pub, key, sig[:63]},
		{"a signature over the bare key, without the domain", pub, key, ed25519.Sign(priv, key)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := CheckSig(tc.pub, tc.key, tc.sig); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
