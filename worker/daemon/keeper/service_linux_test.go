package keeper

import (
	"os"
	"os/exec"
	"testing"

	"example.com/app/shared/common/ids"
)

// A service that is stopped takes everything in its control group with it. The keeper is not in there.
func TestItOutlivesTheService(t *testing.T) {
	t.Parallel()
	root, dir, unit := shortDir(t), traced(t), "app-test-"+ids.New("u")+".service"
	args := []string{"--user", "--quiet", "--collect", "--unit=" + unit, "--", os.Args[0], "daemon", root, dir}
	if out, err := exec.Command("systemd-run", args...).CombinedOutput(); err != nil {
		t.Skipf("no systemd for this user: %v %s", err, out)
	}
	stop := func() ([]byte, error) { return exec.Command("systemctl", "--user", "stop", unit).CombinedOutput() }
	t.Cleanup(func() { _, _ = stop() })
	soon(t, "the call of the program", func() bool { return stat(dir, "called") == nil })
	if out, err := stop(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	goesOn(t, root, dir)
}
