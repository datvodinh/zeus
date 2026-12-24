package editor

import (
	"crypto/rand"
	"net"
	"time"

	"github.com/Microsoft/go-winio"
)

// address is where a session's editor listens: a named pipe, which Windows opens for writing only to the user who made
// it and the computer's administrators. Its name is random, so nobody can hold it first and be taken for the editor.
func address(string) string { return `\\.\pipe\ed-` + rand.Text() }

func dial(addr string) (net.Conn, error) {
	wait := 5 * time.Second
	return winio.DialPipe(addr, &wait)
}

// Runs says whether this system can run an editor's command: code-server has no build for Windows.
func Runs(cmd []string) bool { return !codeServer(cmd) }
