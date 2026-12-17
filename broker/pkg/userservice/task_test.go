package userservice

import (
	"os/exec"
	"strings"
	"testing"
)

// Where PowerShell is installed, the fragment parses.
func TestTheTaskParses(t *testing.T) {
	t.Parallel()
	shell, _ := exec.LookPath("pwsh")
	if shell == "" {
		t.Skip("PowerShell is not on this computer")
	}
	src := strings.ReplaceAll(PowerShell(), "'", "''")
	out, err := exec.Command(shell, "-NoProfile", "-Command",
		"$e = $null; [void][System.Management.Automation.Language.Parser]::ParseInput('"+src+"', [ref]$null, [ref]$e); if ($e) { $e | ForEach-Object { $_.Message }; exit 1 }").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
