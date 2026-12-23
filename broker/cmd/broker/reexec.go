package main

import (
	"fmt"
	"os"
	"runtime/pprof"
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

// startOver starts a stuck broker over, once its log has what every goroutine was waiting for: that is what shows why.
func startOver() {
	_ = pprof.Lookup("goroutine").WriteTo(os.Stderr, 1)
	reexec(nil)
	os.Exit(1)
}
