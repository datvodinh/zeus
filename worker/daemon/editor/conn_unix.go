//go:build !windows

package editor

import (
	"net"
	"path/filepath"
)

// address is where a session's editor listens: a socket in its own folder. Short, since a unix socket's name is at
// most about a hundred bytes.
func address(dir string) string { return filepath.Join(dir, "s") }

func dial(addr string) (net.Conn, error) { return net.Dial("unix", addr) }

// Runs says whether this system can run an editor's command.
func Runs([]string) bool { return true }
