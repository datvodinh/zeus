package userservice

import (
	"os/exec"
	"strings"
	"testing"
)

// The logon task never stops the daemon on a clock (the default ends a task after three days), runs once at a time,
// as the person and not elevated, and its loop starts the daemon again whatever it exited with.
func TestLogonTaskHasNoTimeLimit(t *testing.T) {
	t.Parallel()
	ps := PowerShell()
	for _, want := range []string{
		"-ExecutionTimeLimit ([TimeSpan]::Zero)",
		"New-ScheduledTaskTrigger -AtLogOn -User $me",
		"-MultipleInstances IgnoreNew",
		"-RestartCount 999",
		"-LogonType Interactive -RunLevel Limited",
		"Register-ScheduledTask -TaskName '" + Task + "'",
		"Start-ScheduledTask -TaskName '" + Task + "'",
		"$env:DAEMON_SERVICE = 'task'",
		"while ($true) {",
		"-FilePath '{exe}' -ArgumentList 'run'",
		"Start-Sleep -Seconds 5",
		"Stop-ScheduledTask -TaskName '" + Task + "'",
	} {
		if !strings.Contains(ps, want) {
			t.Errorf("the task lacks %q:\n%s", want, ps)
		}
	}
	for _, never := range []string{"Highest", "RunAs", "-Verb", "{{"} {
		if strings.Contains(ps, never) {
			t.Errorf("the task holds %q:\n%s", never, ps)
		}
	}
	// The loop is a single-quoted here-string: a path is put in it only after the quote check.
	if i, j := strings.Index(ps, `$exe.Contains("'")`), strings.Index(ps, "Set-Content"); i < 0 || j < i {
		t.Errorf("the loop is written before the path is checked:\n%s", ps)
	}
	if strings.Contains(Refused, "'") {
		t.Error("Refused is thrown in single quotes and must hold none")
	}
}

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
