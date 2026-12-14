package common

import "testing"

func TestServerNameRoundTripsTheFingerprintInLowerCase(t *testing.T) {
	t.Parallel()
	name := ServerName("AB12cd")
	if name != "ab12cd.ca.invalid" {
		t.Fatalf("ServerName = %q", name)
	}
	if got := FingerprintOf(name); got != "ab12cd" {
		t.Fatalf("FingerprintOf(%q) = %q", name, got)
	}
}

func TestFingerprintOfRefusesOtherNames(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"":                        "",
		"example.com":             "",
		"ab12.ca.invalid.evil":    "",
		"ca.invalid":              "",
		"AB12.CA.INVALID":         "ab12",
		".ca.invalid":             "",
		"a.b.ca.invalid":          "a.b",
		"ab12.ca.invalid.":        "",
		"ab12.ca.invalid\x00":     "",
		"ab12 .ca.invalid":        "ab12 ",
		"ab12.ca.invalidab12":     "",
		"x.ca.invalid.ca.invalid": "x.ca.invalid",
	}
	for in, want := range cases {
		if got := FingerprintOf(in); got != want {
			t.Errorf("FingerprintOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCAFingerprintIsSixteenLowerBase32Characters(t *testing.T) {
	t.Parallel()
	// SHA-256 of "abc" starts ba7816bf...; base32 of those bytes starts xj4bnp4p.
	if got := CAFingerprint([]byte("abc")); got != "xj4bnp4pahh6uqkb" {
		t.Fatalf("CAFingerprint = %q", got)
	}
}
