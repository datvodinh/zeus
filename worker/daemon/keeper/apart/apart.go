// Package apart runs a process apart from the one that starts it: it goes on when that one ends or its service is
// restarted, and all that it starts can be ended, also when nobody knows any more what that was.
package apart

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// Proc is a process. Its number is given to another one some time after it ended, its id is not while the computer runs.
type Proc struct {
	PID int   `json:"pid"`
	ID  int64 `json:"id"`
	// Program is another one for each program that the process ran, on macOS.
	Program int64 `json:"program,omitempty"`
}

// Mark is what has to be written down to end a process later, with all that it started.
type Mark struct {
	Proc
	// Scope is its control group, on Linux with systemd. Kin is what is known to come from it where there is none.
	Scope string `json:"scope,omitempty"`
	Kin   []Proc `json:"kin,omitempty"`
}

// Start starts a command apart, with what it prints in a file, and waits until ready says that it is.
func Start(ctx context.Context, id string, argv []string, out *os.File, ready func() bool) (err error) {
	for _, before := range wraps(id) {
		if err = start(ctx, append(before, argv...), out, ready); err == nil || ctx.Err() != nil {
			break
		}
	}
	return err
}

func start(ctx context.Context, argv []string, out *os.File, ready func() bool) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = out, out
	if err := detached(cmd); err != nil {
		return err
	}
	over := make(chan error, 1)
	go func() { over <- cmd.Wait() }()
	for {
		select {
		case err := <-over:
			return fmt.Errorf("it ended: %w", cmp.Or(err, errors.New("without a word")))
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
			if ready() {
				return nil
			}
		}
	}
}
