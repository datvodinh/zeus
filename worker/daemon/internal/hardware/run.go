//go:build darwin || linux || windows

package hardware

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// run is a short command's output, trimmed; empty when it is missing, fails or takes over 5 seconds.
func run(name string, args ...string) string {
	if _, err := exec.LookPath(name); err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
