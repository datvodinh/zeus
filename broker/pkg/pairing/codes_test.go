package pairing

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"testing"
)

func TestNewCodeIsTwoGroupsOfFourFromTheAlphabet(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^[A-HJKMNP-Z2-9]{4}-[A-HJKMNP-Z2-9]{4}$`)
	seen := map[string]bool{}
	for range 200 {
		c := NewCode()
		if !shape.MatchString(c) {
			t.Fatalf("code %q is not XXXX-XXXX without look-alike characters", c)
		}
		seen[c] = true
	}
	if len(seen) < 199 {
		t.Fatalf("200 codes gave only %d different ones", len(seen))
	}
}

func TestHashCodeIgnoresCaseDashesAndOuterSpace(t *testing.T) {
	t.Parallel()
	want := sha256.Sum256([]byte("K7QX9MPA"))
	for _, in := range []string{"K7QX-9MPA", "k7qx-9mpa", "K7QX9MPA", "  k7qx-9mpa\n", "K-7-Q-X-9-M-P-A"} {
		if got := HashCode(in); !bytes.Equal(got, want[:]) {
			t.Errorf("HashCode(%q) differs from the hash of the plain code", in)
		}
	}
}

func TestHashCodeTellsCodesApart(t *testing.T) {
	t.Parallel()
	if bytes.Equal(HashCode("K7QX-9MPA"), HashCode("K7QX-9MPB")) {
		t.Fatal("two codes hash the same")
	}
	if bytes.Equal(HashCode("K7QX 9MPA"), HashCode("K7QX9MPA")) {
		t.Fatal("a space inside a code is dropped, though only dashes are separators")
	}
	if got := len(HashCode("")); got != sha256.Size {
		t.Fatalf("hash of the empty code is %d bytes, want %d", got, sha256.Size)
	}
}

func TestNewNonceIs32RandomBytesInBase64URL(t *testing.T) {
	t.Parallel()
	a, b := NewNonce(), NewNonce()
	if a == b {
		t.Fatal("two nonces are equal")
	}
	raw, err := base64.RawURLEncoding.DecodeString(a)
	if err != nil {
		t.Fatalf("nonce %q is not base64url: %v", a, err)
	}
	if len(raw) != 32 {
		t.Fatalf("nonce is %d bytes, want 32", len(raw))
	}
}

func TestDecodeKeyTakesStandardAndURLBase64(t *testing.T) {
	t.Parallel()
	key := []byte{0xfb, 0xff, 0xfe, 0x01, 0x02}
	for name, in := range map[string]string{
		"standard, padded": base64.StdEncoding.EncodeToString(key),
		"url, unpadded":    base64.RawURLEncoding.EncodeToString(key),
	} {
		got, err := DecodeKey(in)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !bytes.Equal(got, key) {
			t.Errorf("%s: decoded %x, want %x", name, got, key)
		}
	}
}

func TestDecodeKeyRefusesWhatIsNotBase64(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"not base64!", "a", "ab=c", "\x00\x01"} {
		if _, err := DecodeKey(in); err == nil {
			t.Errorf("DecodeKey(%q) gave no error", in)
		}
	}
}
