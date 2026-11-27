package stack

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// LiveKit is a real LiveKit server (the pinned livekit-server from mise) on loopback ports.
type LiveKit struct {
	URL, Key, Secret string
}

// StartLiveKit runs livekit-server for one test.
func StartLiveKit(t testing.TB) *LiveKit {
	bin, err := exec.LookPath("livekit-server")
	if err != nil {
		t.Fatal("livekit-server is not on PATH (mise install)")
	}
	lk := &LiveKit{Key: "e2ekey", Secret: "e2e-livekit-secret-0123456789abcdef0123456789"}
	port, tcp, udp := FreePort(t), FreePort(t), FreeUDPPort(t)
	cfg := filepath.Join(t.TempDir(), "livekit.yaml")
	conf := fmt.Sprintf(`port: %d
bind_addresses: ["127.0.0.1"]
log_level: warn
rtc:
  tcp_port: %d
  udp_port: %d
  use_external_ip: false
  node_ip: 127.0.0.1
  enable_loopback_candidate: true
  ips:
    includes: [127.0.0.1/32]
keys:
  %s: %s
`, port, tcp, udp, lk.Key, lk.Secret)
	if err := os.WriteFile(cfg, []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--config", cfg)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	lk.URL = fmt.Sprintf("ws://127.0.0.1:%d", port)
	Eventually(t, 15*time.Second, "livekit up", func() bool {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
		if err != nil {
			return false
		}
		_ = c.Close()
		return true
	})
	return lk
}

// Env is the broker environment that turns LiveKit on.
func (lk *LiveKit) Env() []string {
	return []string{"BROKER_LIVEKIT_URL=" + lk.URL, "BROKER_LIVEKIT_API_KEY=" + lk.Key, "BROKER_LIVEKIT_API_SECRET=" + lk.Secret}
}

// FreeUDPPort is an unused loopback UDP port.
func FreeUDPPort(t testing.TB) int {
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	return c.LocalAddr().(*net.UDPAddr).Port
}
