package keeper

import (
	"fmt"
	"os"
	"os/exec"
	"testing"

	"example.com/app/shared/common/ids"
)

// A scheduled task that is stopped takes its job with it. The keeper is not in there.
func TestItOutlivesTheService(t *testing.T) {
	t.Parallel()
	root, dir, task := shortDir(t), traced(t), "app-test-"+ids.New("u")
	shell := func(script string) ([]byte, error) {
		return exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference = 'Stop'; "+script).CombinedOutput()
	}
	t.Cleanup(func() {
		_, _ = shell(fmt.Sprintf("Unregister-ScheduledTask -TaskName '%s' -Confirm:$false", task))
	})
	if out, err := shell(fmt.Sprintf(`$a = New-ScheduledTaskAction -Execute '%s' -Argument '"daemon" "%s" "%s"'
$p = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Limited
Register-ScheduledTask -TaskName '%s' -Action $a -Principal $p | Out-Null
Start-ScheduledTask -TaskName '%[4]s'`, os.Args[0], root, dir, task)); err != nil {
		t.Skipf("no scheduled tasks here: %v %s", err, out)
	}
	soon(t, "the call of the program", func() bool { return stat(dir, "called") == nil })
	if out, err := shell(fmt.Sprintf("Stop-ScheduledTask -TaskName '%s'", task)); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	goesOn(t, root, dir)
}
