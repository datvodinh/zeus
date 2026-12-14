package media

import (
	"errors"
	"net"
	"testing"

	"github.com/pion/turn/v5"
)

func allocate(t *testing.T, r *rig, user, password string) error {
	t.Helper()
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	c, err := turn.NewClient(&turn.ClientConfig{
		TURNServerAddr: r.turn, Username: user, Password: password, Realm: realm, Conn: conn,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Listen(); err != nil {
		t.Fatal(err)
	}
	relayed, err := c.Allocate()
	if err != nil {
		return err
	}
	return relayed.Close()
}

// TestTURNCredentialsAreOneWatch: the relay takes a viewer's credentials while that viewer watches and no others,
// and one viewer's name cannot be given to another.
func TestTURNCredentialsAreOneWatch(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if err := r.m.Open("s1", "m_s1", r.a.pin, CodecH264); err != nil {
		t.Fatal(err)
	}
	if err := allocate(t, r, "u1", "p1"); err == nil {
		t.Fatal("the relay took credentials before any viewer had them")
	}
	if _, err := r.m.Offer("s1", "v1", "u1", "p1"); err != nil {
		t.Fatal(err)
	}
	if err := allocate(t, r, "u1", "p1"); err != nil {
		t.Fatalf("the viewer's own credentials were refused: %v", err)
	}
	if err := allocate(t, r, "u1", "wrong"); err == nil {
		t.Fatal("a wrong password was taken")
	}
	if _, err := r.m.Offer("s1", "v2", "u1", "p2"); !errors.Is(err, errTURNUser) {
		t.Fatalf("a second viewer took the first's TURN name: %v", err)
	}
	if _, err := r.m.Offer("s1", "v3", "", ""); !errors.Is(err, errNoTURN) {
		t.Fatalf("a viewer joined without TURN credentials: %v", err)
	}
	r.m.Leave("s1", "v1")
	if err := allocate(t, r, "u1", "p1"); err == nil {
		t.Fatal("the relay took a viewer's credentials after it left")
	}
	if _, err := r.m.Offer("s1", "v4", "u4", "p4"); err != nil {
		t.Fatal(err)
	}
	r.m.Close("s1")
	if err := allocate(t, r, "u4", "p4"); err == nil {
		t.Fatal("the relay took a viewer's credentials after its session closed")
	}
}
