package auth

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"testing"
)

// The audit row names only what the step has: a refusal its reason, a step-up no browser, a sign-out the address.
func TestSignInDetailHoldsWhatTheStepHas(t *testing.T) {
	t.Parallel()
	cases := []struct {
		e    SignIn
		want map[string]string
	}{
		{SignIn{Action: ActSignIn, Method: "email", IP: "203.0.113.7", UserAgent: "Safari"}, map[string]string{"method": "email", "ip": "203.0.113.7", "user_agent": "Safari"}},
		{SignIn{Action: ActRefused, Method: "passkey", IP: "203.0.113.7", UserAgent: "Safari", Reason: "passkey not recognized"}, map[string]string{"method": "passkey", "ip": "203.0.113.7", "user_agent": "Safari", "reason": "passkey not recognized"}},
		{SignIn{Action: ActStepUp, Method: "device", IP: "203.0.113.7", UserAgent: "Safari"}, map[string]string{"method": "device", "ip": "203.0.113.7"}},
		{SignIn{Action: ActSignOut, IP: "203.0.113.7", UserAgent: "Safari"}, map[string]string{"ip": "203.0.113.7"}},
	}
	for _, c := range cases {
		if got := c.e.Detail(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.e.Action, got, c.want)
		}
	}
}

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
