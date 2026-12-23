package alive

import (
	"context"
	"net"
	"path/filepath"
	"testing"
	"time"
)

// manager is a service manager's socket, as systemd gives a service one.
func manager(t *testing.T) (heard func(within time.Duration) string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notify")
	c, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: path, Net: "unixgram"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	t.Setenv("NOTIFY_SOCKET", path)
	return func(within time.Duration) string {
		b := make([]byte, 100)
		_ = c.SetReadDeadline(time.Now().Add(within))
		n, _ := c.Read(b)
		return string(b[:n])
	}
}

func TestTheServiceManagerHearsThatTheBrokerRunsUntilItStops(t *testing.T) {
	heard := manager(t)
	if err := Notify("READY=1"); err != nil {
		t.Fatal(err)
	}
	if got := heard(time.Second); got != "READY=1" {
		t.Fatalf("heard %q, want READY=1", got)
	}
	t.Setenv("WATCHDOG_USEC", "100000")
	ctx, stop := context.WithCancel(t.Context())
	go Beat(ctx)
	for range 4 {
		if got := heard(time.Second); got != "WATCHDOG=1" {
			t.Fatalf("heard %q, want WATCHDOG=1 again and again", got)
		}
	}
	stop()
	for more := 0; heard(200*time.Millisecond) != ""; more++ {
		if more > 2 {
			t.Fatal("it is still told after the broker stopped")
		}
	}
}

func TestWithoutAServiceManagerNothingIsTold(t *testing.T) {
	t.Setenv("NOTIFY_SOCKET", "")
	t.Setenv("WATCHDOG_USEC", "")
	if err := Notify("READY=1"); err != nil {
		t.Fatal(err)
	}
	Beat(t.Context())
}
