//go:build !linux && !darwin && !windows

package snapshots

import "errors"

// Support is why this computer cannot take pictures: there is no capture on this platform.
func Support() string { return "platform" }

func Can() string { return "platform" }

func Read() (Reading, error) {
	return Reading{}, errors.New("snapshots: no idle reading on this platform")
}
