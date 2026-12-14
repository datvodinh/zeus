//go:build !darwin && !windows

package capture

func newHost() (host, error) { return nil, ErrUnsupported }
