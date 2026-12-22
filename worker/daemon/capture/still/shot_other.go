//go:build !darwin && !windows && !linux

package still

import "errors"

func grab(string) (raw, error) { return raw{}, errors.New("still: no remote desktop on this platform") }
