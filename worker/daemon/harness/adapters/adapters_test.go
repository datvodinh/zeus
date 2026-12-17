package adapters

import (
	"strings"
	"testing"
)

func TestGetRefusesAnUnknownHarness(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"", "nope", "Claude-Code", "script "} {
		a, err := Get(name)
		if err == nil {
			t.Errorf("Get(%q) = %v, want an error", name, a)
			continue
		}
		if !strings.Contains(err.Error(), "no harness adapter") {
			t.Errorf("Get(%q) error = %q", name, err)
		}
	}
}
