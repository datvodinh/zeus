package procgroup

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

const roleVar = "PROCGROUP_TEST_ROLE"

// TestMain lets the test binary stand in for a harness: a parent that starts a child, and a child that waits.
func TestMain(m *testing.M) {
	switch os.Getenv(roleVar) {
	case "parent":
		child := exec.Command(os.Args[0])
		child.Env = append(os.Environ(), roleVar+"=child")
		child.Stdout = os.Stdout
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		_ = child.Wait()
		os.Exit(0)
	case "child":
		_, _ = os.Stdout.WriteString("child ready\n")
		time.Sleep(5 * time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestKillBeforeStartDoesNothing(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(os.Args[0])
	Own(cmd)
	if err := Kill(cmd); err != nil {
		t.Fatalf("Kill of a command that never started: %v", err)
	}
}
