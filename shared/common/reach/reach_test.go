package reach

import (
	"crypto/tls"
	"testing"
)

func TestDaemonURLForms(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, split string
		via       bool
		base      string
		socket    string
	}{
		{"https://b.example.com:8443", "https://b.example.com:8443", false, "https://b.example.com:8443", "wss://b.example.com:8443"},
		{"https://b.example.com/", "https://b.example.com", false, "https://b.example.com", "wss://b.example.com"},
		{"https://b.example.com///", "https://b.example.com", false, "https://b.example.com", "wss://b.example.com"},
		{"wss://b.example.com", "wss://b.example.com", false, "https://b.example.com", "wss://b.example.com"},
		{"ws://127.0.0.1:9", "ws://127.0.0.1:9", false, "http://127.0.0.1:9", "ws://127.0.0.1:9"},
		{"http://127.0.0.1:9", "http://127.0.0.1:9", false, "http://127.0.0.1:9", "ws://127.0.0.1:9"},
		{"via+https://agents.example.com", "https://agents.example.com", true, "https://agents.example.com", "wss://agents.example.com"},
		{"via+https://agents.example.com/", "https://agents.example.com", true, "https://agents.example.com", "wss://agents.example.com"},
		{"via+http://127.0.0.1:9", "http://127.0.0.1:9", true, "https://127.0.0.1:9", "wss://127.0.0.1:9"},
		{"via+ws://127.0.0.1:9", "ws://127.0.0.1:9", true, "https://127.0.0.1:9", "wss://127.0.0.1:9"},
		{"via+wss://agents.example.com", "wss://agents.example.com", true, "https://agents.example.com", "wss://agents.example.com"},
		{"", "", false, "", ""},
		{"via+", "", true, "", ""},
		{"b.example.com", "b.example.com", false, "b.example.com", "b.example.com"},
		{"https://via+b.example.com", "https://via+b.example.com", false, "https://via+b.example.com", "wss://via+b.example.com"},
	}
	for _, tc := range cases {
		u, via := Split(tc.in)
		if u != tc.split || via != tc.via {
			t.Errorf("Split(%q) = %q, %v; want %q, %v", tc.in, u, via, tc.split, tc.via)
		}
		if got := Base(tc.in); got != tc.base {
			t.Errorf("Base(%q) = %q, want %q", tc.in, got, tc.base)
		}
		if got := SocketURL(tc.in); got != tc.socket {
			t.Errorf("SocketURL(%q) = %q, want %q", tc.in, got, tc.socket)
		}
	}
}

func TestTransportDialsItselfOnlyThroughThePublicAddress(t *testing.T) {
	t.Parallel()
	tc := &tls.Config{MinVersion: tls.VersionTLS13}
	direct := Transport("https://b.example.com:8443", tc)
	if direct.DialContext != nil {
		t.Fatal("a plain daemon URL got its own dialer")
	}
	if direct.TLSClientConfig != tc {
		t.Fatal("the TLS config was not kept")
	}
	via := Transport("via+https://agents.example.com", tc)
	if via.DialContext == nil || via.TLSClientConfig != tc {
		t.Fatal("a via+ URL does not dial through the public address with the given TLS config")
	}
	if direct.IdleConnTimeout <= 0 || via.IdleConnTimeout <= 0 {
		t.Fatal("kept connections never close")
	}
}
