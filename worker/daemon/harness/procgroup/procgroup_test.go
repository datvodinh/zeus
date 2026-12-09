package procgroup

import (
	"bufio"
	"io"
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

func TestKillEndsTheCommandAndTheChildrenItStarted(t *testing.T) {
	t.Parallel()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), roleVar+"=parent")
	cmd.Stdout = w
	Own(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	// The child holds the pipe too: the read ends only when both processes are gone.
	eof := make(chan error, 1)
	ready := make(chan struct{})
	go func() {
		br := bufio.NewReader(r)
		if _, err := br.ReadString('\n'); err != nil {
			eof <- err
			return
		}
		close(ready)
		_, err := io.Copy(io.Discard, br)
		eof <- err
	}()
	select {
	case <-ready:
	case err := <-eof:
		t.Fatalf("the child never started: %v", err)
	case <-time.After(30 * time.Second):
		_ = Kill(cmd)
		t.Fatal("the child never started")
	}
	if err := Kill(cmd); err != nil {
		t.Fatalf("Kill: %v", err)
	}
	if err := cmd.Wait(); err == nil {
		t.Error("the killed command exited cleanly")
	}
	select {
	case err := <-eof:
		if err != nil {
			t.Fatalf("the pipe ended with %v, want its end", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the child outlived the kill: its end of the pipe is still open")
	}
}
