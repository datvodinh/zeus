package settings

import (
	"slices"
	"testing"
)

// code-server has no build for Windows, so one on the PATH there is not offered.
func TestCodeServerIsNotOfferedOnWindows(t *testing.T) {
	t.Parallel()
	s := New(Config{Has: func(string) bool { return true }, Engine: func() bool { return false }})
	s.look()
	if got := s.State().Editors; !slices.Equal(got, []string{"openvscode-server", "vscode"}) {
		t.Fatalf("found %v", got)
	}
}
