//go:build darwin || windows

package capture

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeEnv) != "" {
		os.Exit(fakeSunshine(os.Args[1:]))
	}
	os.Exit(m.Run())
}
