package claudecode

import (
	"reflect"
	"testing"
)

func TestOnWindowsTheHookIsAProgramWithArgumentsThatFailsClosed(t *testing.T) {
	t.Parallel()
	cmd := []string{`C:\Users\Admin\AppData\Local\daemon\daemon.exe`, "hook", "--sock", `C:\Temp\ad-r_1.sock`}
	got := hookEntry(cmd, "windows")
	want := map[string]any{
		"type": "command", "command": cmd[0], "args": []string{"hook", "--sock", `C:\Temp\ad-r_1.sock`},
		"onFailure": "block", "timeout": 1800,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("hook on windows = %v, want %v", got, want)
	}
}

func TestElsewhereTheHookIsOneShellCommand(t *testing.T) {
	t.Parallel()
	for _, goos := range []string{"darwin", "linux"} {
		got := hookEntry([]string{"/opt/daemon", "hook", "--sock", "/tmp/a b.sock"}, goos)
		want := map[string]any{"type": "command", "command": `'/opt/daemon' 'hook' '--sock' '/tmp/a b.sock'`, "timeout": 1800}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("hook on %s = %v, want %v", goos, got, want)
		}
	}
}
