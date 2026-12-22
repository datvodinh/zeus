package snapshots

import (
	"fmt"
	"os/exec"
	"testing"
	"time"
)

func TestTheEnvironmentSaysWhyThereAreNoPictures(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"an X session", map[string]string{"DISPLAY": ":0"}, ""},
		{"a service without a display", map[string]string{}, "display"},
		{"a Wayland session with no X", map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, "wayland"},
		{"a Wayland session with XWayland", map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}, "wayland"},
		{"the session type alone", map[string]string{"XDG_SESSION_TYPE": "wayland", "DISPLAY": ":0"}, "wayland"},
		{"an x11 session type", map[string]string{"XDG_SESSION_TYPE": "x11", "DISPLAY": ":1"}, ""},
	} {
		if got := envWhy(func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A real X server, when Xvfb is installed: the screen saver extension answers and nobody has locked it.
func TestReadAnXServerForUseAndLock(t *testing.T) {
	path, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skip("no Xvfb")
	}
	display := fmt.Sprintf(":%d", 190+time.Now().UnixNano()%100)
	cmd := exec.CommandContext(t.Context(), path, display, "-screen", "0", "800x600x24", "-nolisten", "tcp", "-noreset")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	t.Setenv("DISPLAY", display)
	t.Setenv("XDG_SESSION_TYPE", "x11")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("XDG_SESSION_ID", "")
	var in Reading
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		if in, err = Read(); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal(err)
		}
	}
	if in.Locked || in.SinceInput < 0 || in.SinceInput > time.Minute {
		t.Fatalf("a fresh X server reads %+v", in)
	}
	if why := Can(); why != "" {
		t.Fatalf("Can = %q on a working X server", why)
	}
}
