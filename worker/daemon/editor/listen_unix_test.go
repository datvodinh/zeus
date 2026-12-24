//go:build !windows

package editor

import "net"

func listen(addr string) (net.Listener, error) { return net.Listen("unix", addr) }
