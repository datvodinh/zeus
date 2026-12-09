//go:build linux

package hardware

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldIsTheFirstValueOfANameInAProcFile(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "cpuinfo")
	body := "processor\t: 0\nmodel name\t: Fast CPU @ 3.0GHz: turbo\nmodel name\t: Second CPU\nflags\t\t:\nno colon here\nModel\t\t: Raspberry Pi 5\n"
	if err := os.WriteFile(file, []byte(body+strings.Repeat("x", 1<<20)), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"model name": "Fast CPU @ 3.0GHz: turbo", "processor": "0", "flags": "", "Model": "Raspberry Pi 5", "model": "", "missing": "", "": "",
	} {
		if got := field(file, name); got != want {
			t.Errorf("field(%q) = %q, want %q", name, got, want)
		}
	}
	if got := field(filepath.Join(t.TempDir(), "none"), "model name"); got != "" {
		t.Errorf("a field of a missing file = %q", got)
	}
}

func TestNvidiaNamesTheFirstCardWithItsMemory(t *testing.T) {
	cases := []struct{ name, script, want string }{
		{"one card", `echo "NVIDIA GeForce RTX 4090, 24564 MiB"`, "NVIDIA GeForce RTX 4090 · 24564 MiB"},
		{"two cards", `printf 'Tesla T4, 15360 MiB\nTesla V100, 32510 MiB\n'`, "Tesla T4 · 15360 MiB"},
		{"a line without memory", `echo " Quadro "`, "Quadro"},
		{"no output", `true`, ""},
		{"the tool fails", `echo "NVIDIA-SMI has failed"; exit 9`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tool(t, "nvidia-smi", c.script)
			if got := nvidia(); got != c.want {
				t.Fatalf("nvidia = %q, want %q", got, c.want)
			}
		})
	}
}

func TestThisComputersMemoryAndLoadAreRead(t *testing.T) {
	t.Parallel()
	if memoryBytes() <= 0 {
		t.Error("MemTotal was not read from /proc/meminfo")
	}
	if l := memoryLoad(); l < 0 || l > 1 {
		t.Errorf("memory load = %v", l)
	}
	if cpuLoad() < 0 {
		t.Error("the load average was not read from /proc/loadavg")
	}
}
