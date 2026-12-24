package editor

import (
	"net"

	"github.com/Microsoft/go-winio"
)

func listen(addr string) (net.Listener, error) { return winio.ListenPipe(addr, nil) }
