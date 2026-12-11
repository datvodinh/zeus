package policy

import "testing"

func TestBlockedHostTakesANameAnAddressOrAPattern(t *testing.T) {
	t.Parallel()
	taken := map[string]string{
		"ads.example.com":       "ads.example.com",
		"*.tracker.io":          "*.tracker.io",
		"*.Tracker.io":          "*.tracker.io",
		"localhost":             "localhost",
		"other.localhost:8080":  "other.localhost",
		"10.0.0.7":              "10.0.0.7",
		"10.0.0.7:443":          "10.0.0.7",
		"fd00:ec2::254":         "fd00:ec2::254",
		"[::1]:80":              "::1",
		"[2001:db8::1]":         "2001:db8::1",
		"::ffff:10.0.0.7":       "::ffff:10.0.0.7",
		"1:2:3:4:5:6:7:8":       "1:2:3:4:5:6:7:8",
		"my_host.internal":      "my_host.internal",
		"xn--bcher-kva.example": "xn--bcher-kva.example",
	}
	for in, want := range taken {
		got, ok := BlockedHost(in)
		if !ok || got != want {
			t.Errorf("BlockedHost(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestBlockedHostTrimsAndLowercases(t *testing.T) {
	t.Parallel()
	if got, ok := BlockedHost("  Ads.Example.COM\t"); !ok || got != "ads.example.com" {
		t.Fatalf("BlockedHost = %q, %v", got, ok)
	}
}

func TestBlockedHostRefusesWhatIsNotAHost(t *testing.T) {
	t.Parallel()
	for _, in := range []string{
		"", "  ", "ftp://files.acme.com", "https://x.com", "files.acme.com/path", "a b.com", "*", "*.", "*.*.com",
		"a.*.com", "ads*.com", "-bad.com", "bad-.com", "a..b", ".a.com", "a.com.", "user@host.com", "x.com:port",
		"x.com:99999", "host?q=1", "[::1", "[::1]:", "[x.com]", "fd00:::1", "a:b:c", ":1::2", "1:2:3:4:5:6:7:8:9", "1::2::3",
	} {
		if got, ok := BlockedHost(in); ok {
			t.Errorf("BlockedHost(%q) = %q, taken", in, got)
		}
	}
}
