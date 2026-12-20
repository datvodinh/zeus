package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

// reexec starts the broker over in the same process with env added, a moment after it is asked, so the answer that
// asked is on its way. Its listeners and database connections close with the old image.
func reexec(env []string) {
	time.Sleep(2 * time.Second)
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "broker: restart:", err)
		return
	}
	if err := syscall.Exec(exe, os.Args, append(os.Environ(), env...)); err != nil {
		fmt.Fprintln(os.Stderr, "broker: restart:", err)
	}
}
