package auth

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

// X-Forwarded-For is believed only from a trusted proxy, and then only its first hop; a header that is not an
// address is never written down.
func TestClientAddress(t *testing.T) {
	t.Parallel()
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("::1/128")}
	for _, c := range []struct {
		remote, forwarded string
		trusted           []netip.Prefix
		want              string
	}{
		{"203.0.113.7:5555", "198.51.100.9", trusted, "203.0.113.7"},
		{"10.1.2.3:443", "198.51.100.9, 10.0.0.3", trusted, "198.51.100.9"},
		{"10.1.2.3:443", " 198.51.100.9 ", trusted, "198.51.100.9"},
		{"10.1.2.3:443", "not an address", trusted, "10.1.2.3"},
		{"10.1.2.3:443", "198.51.100.9", nil, "10.1.2.3"},
		{"[::1]:443", "2001:db8::9", trusted, "2001:db8::9"},
		{"pipe", "198.51.100.9", trusted, "pipe"},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.RemoteAddr = c.remote
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		if got := clientAddress(r, c.trusted); got != c.want {
			t.Errorf("%s forwarded %q: %s, want %s", c.remote, c.forwarded, got, c.want)
		}
	}
}
