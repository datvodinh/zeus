//go:build !darwin && !windows

package input

import (
	"errors"
	"log/slog"
)

func newBackend(string, *slog.Logger) (backend, error) {
	return nil, errors.New("input: no remote desktop on this platform")
}
