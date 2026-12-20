package media

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func names(ips map[string][]net.IP) lookupFunc {
	return func(_ context.Context, host string) ([]net.IP, error) {
		got, ok := ips[host]
		if !ok {
			return nil, errors.New("no such host")
		}
		return got, nil
	}
}

func TestThePublicAddressStartsFromTheNameOrAFixedIP(t *testing.T) {
	t.Parallel()
	look := names(map[string][]net.IP{
		"agents.example.com": {net.ParseIP("2001:db8::1"), net.IPv4(203, 0, 113, 7)},
		"v6.example.com":     {net.ParseIP("2001:db8::1")},
	})
	for _, c := range []struct {
		ip, host, want, err string
	}{
		{host: "agents.example.com", want: "203.0.113.7"},
		{ip: "198.51.100.2", host: "agents.example.com", want: "198.51.100.2"},
		{ip: "198.51.100.2", want: "198.51.100.2"},
		{ip: "2001:db8::1", host: "agents.example.com", err: "not an IPv4 address"},
		{host: "v6.example.com", err: "has no IPv4 address"},
		{host: "gone.example.com", err: "no such host"},
		{err: "set MEDIA_PUBLIC_HOST"},
	} {
		got, err := startAddress(context.Background(), c.ip, c.host, look)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("ip %q host %q: %v, want an error saying %q", c.ip, c.host, err, c.err)
			}
			continue
		}
		if err != nil || got.String() != c.want {
			t.Errorf("ip %q host %q: %v %v, want %s", c.ip, c.host, got, err, c.want)
		}
	}
}

// TestAnOfferNamesTheAddressTheNameMovedTo: when the host name points somewhere new, the next viewer's offer and
// the probe use the new address, with no restart.
func TestAnOfferNamesTheAddressTheNameMovedTo(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if err := r.m.Open("s1", "m_s1", r.a.pin, CodecH264); err != nil {
		t.Fatal(err)
	}
	moved := net.IPv4(127, 0, 0, 2)
	go r.m.Follow(t.Context(), "agents.example.com", 5*time.Millisecond,
		names(map[string][]net.IP{"agents.example.com": {moved}}))
	deadline := time.Now().Add(5 * time.Second)
	for !r.m.PublicIP().Equal(moved) {
		if time.Now().After(deadline) {
			t.Fatalf("the address stayed %v", r.m.PublicIP())
		}
		time.Sleep(5 * time.Millisecond)
	}
	sdp, err := r.m.Offer("s1", "v1", "u1", "p1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sdp, " 127.0.0.2 ") {
		t.Fatalf("the offer does not name the new address:\n%s", sdp)
	}
	if got := r.m.public(r.m.ports.turn); !strings.HasPrefix(got, "127.0.0.2:") {
		t.Fatalf("the probe would try %s", got)
	}
}
