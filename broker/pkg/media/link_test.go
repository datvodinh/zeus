package media

import (
	"context"
	"crypto/x509"
	"errors"
	"testing"
	"time"

	"github.com/quic-go/quic-go"
)

// TestMediaRefusesAStrangerComputer: a computer links only to a session the broker opened for it, with a machine
// certificate from that session's workspace.
func TestMediaRefusesAStrangerComputer(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if err := r.m.Open("s1", "m_one", r.a.pin, CodecH264); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stranger := newWorkspaceCA(t, "")
	cases := []struct {
		name, pin, session string
		cert               func() *workspaceCA
		machine            string
		use                x509.ExtKeyUsage
	}{
		{"a machine of another workspace", r.a.pin, "s1", func() *workspaceCA { return r.b }, "m_one", x509.ExtKeyUsageClientAuth},
		{"a certificate from no workspace", r.a.pin, "s1", func() *workspaceCA { return stranger }, "m_one", x509.ExtKeyUsageClientAuth},
		{"another machine of the workspace", r.a.pin, "s1", func() *workspaceCA { return r.a }, "m_two", x509.ExtKeyUsageClientAuth},
		{"the right machine through another workspace's name", r.b.pin, "s1", func() *workspaceCA { return r.b }, "m_one", x509.ExtKeyUsageClientAuth},
		{"a server certificate", r.a.pin, "s1", func() *workspaceCA { return r.a }, "m_one", x509.ExtKeyUsageServerAuth},
		{"a session nobody opened", r.a.pin, "s2", func() *workspaceCA { return r.a }, "m_one", x509.ExtKeyUsageClientAuth},
		{"a name of no workspace", stranger.pin, "s1", func() *workspaceCA { return r.a }, "m_one", x509.ExtKeyUsageClientAuth},
	}
	for _, c := range cases {
		cert := c.cert().issue(t, c.machine, c.use)
		comp, err := dialComputer(ctx, r.computers, c.pin, cert, c.session)
		if err == nil {
			select {
			case <-comp.conn.Context().Done():
				var app *quic.ApplicationError
				var tlsErr *quic.TransportError
				cause := context.Cause(comp.conn.Context())
				if (!errors.As(cause, &app) || app.ErrorCode != codeRefused) && !errors.As(cause, &tlsErr) {
					t.Errorf("%s: closed with %v, want refused", c.name, cause)
				}
			case <-time.After(5 * time.Second):
				t.Errorf("%s: linked", c.name)
			}
			comp.close()
		}
		if st, _ := r.m.State("s1"); st.Computer {
			t.Fatalf("%s: the session has a computer", c.name)
		}
	}
	comp, err := dialComputer(ctx, r.computers, r.a.pin, r.a.issue(t, "m_one", x509.ExtKeyUsageClientAuth), "s1")
	if err != nil {
		t.Fatal(err)
	}
	defer comp.close()
	waitFor(t, "the computer to link", func() bool { st, _ := r.m.State("s1"); return st.Computer })
}
