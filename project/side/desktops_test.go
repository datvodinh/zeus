package side

import (
	"context"
	"testing"
)

func TestDesktopRunThatIsNowhereIsAnError(t *testing.T) {
	t.Parallel()
	s := unitSide(fakeDB{})
	if _, _, err := (desktopsHost{s}).Run(context.Background(), "run_nowhere"); err == nil {
		t.Fatal("a run no place holds was found")
	}
}
