package auth

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

// newDeviceKey makes a P-256 key and its public half the way the app sends it (X9.63 uncompressed, base64url).
func newDeviceKey(t *testing.T) (*ecdsa.PrivateKey, []byte, string) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return k, raw, base64.RawURLEncoding.EncodeToString(raw)
}

func TestDeviceMessageBindsTheUseTheBrokerAndTheChallenge(t *testing.T) {
	t.Parallel()
	if got := string(DeviceMessage("broker.test", "abc")); got != "app-stepup-v1\nbroker.test\nabc" {
		t.Fatalf("DeviceMessage = %q", got)
	}
	if bytes.Equal(DeviceMessage("a.test", "c"), DeviceMessage("b.test", "c")) {
		t.Fatal("two brokers sign the same message")
	}
	if bytes.Equal(DeviceMessage("a.test", "c1"), DeviceMessage("a.test", "c2")) {
		t.Fatal("two challenges sign the same message")
	}
}

func TestParseDeviceKeyAcceptsAnUncompressedP256Point(t *testing.T) {
	t.Parallel()
	k, raw, enc := newDeviceKey(t)
	pub, got, ok := parseDeviceKey(enc)
	if !ok || !bytes.Equal(got, raw) || !pub.Equal(&k.PublicKey) {
		t.Fatalf("parseDeviceKey = %v, %x, %v", pub, got, ok)
	}
}

func TestParseDeviceKeyRefusesEverythingElse(t *testing.T) {
	t.Parallel()
	_, raw, enc := newDeviceKey(t)
	offCurve := bytes.Clone(raw)
	offCurve[64] ^= 1
	compressed := append([]byte{0x02}, raw[1:33]...)
	wrongPrefix := bytes.Clone(raw)
	wrongPrefix[0] = 0x05
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p384raw, err := p384.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	cases := map[string]string{
		"empty":                "",
		"not base64url":        "!!!not base64!!!",
		"padded base64":        base64.URLEncoding.EncodeToString(raw),
		"standard alphabet":    strings.NewReplacer("-", "+", "_", "/").Replace(enc) + "+/",
		"truncated":            b64(raw[:64]),
		"one byte too long":    b64(append(bytes.Clone(raw), 0)),
		"oversized":            b64(bytes.Repeat([]byte{4}, 1<<16)),
		"compressed point":     b64(compressed),
		"wrong point prefix":   b64(wrongPrefix),
		"point off the curve":  b64(offCurve),
		"point at infinity":    b64(make([]byte, 65)),
		"a P-384 key":          b64(p384raw),
		"65 bytes of anything": b64(bytes.Repeat([]byte{0xff}, 65)),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if pub, got, ok := parseDeviceKey(in); ok || pub != nil || got != nil {
				t.Fatalf("parseDeviceKey = %v, %x, %v; want a refusal", pub, got, ok)
			}
		})
	}
}
