package adapters

import (
	"errors"
	"os"
	"syscall"
	"testing"

	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters/computeruse"
)

// Every harness starts in the control group it is given, or what it starts could not be ended any more. The kernel
// refuses a folder that is none, so a harness that starts all the same did not ask for it.
func TestAHarnessStartsInItsGroup(t *testing.T) {
	t.Parallel()
	none, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = none.Close() })
	for _, name := range Names() {
		if name == (computeruse.Adapter{}).Name() {
			continue // it has no process
		}
		a, err := Get(name)
		if err != nil {
			t.Fatal(err)
		}
		p, err := a.Start(t.Context(), harness.Spec{Binary: "true", Cwd: t.TempDir(), HomeDir: t.TempDir(), Group: none})
		if err == nil {
			err = p.Send(t.Context(), "true") // a script starts with its command
			p.Kill()
		}
		if !errors.Is(err, syscall.EBADF) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
