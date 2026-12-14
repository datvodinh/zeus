package side

import (
	"context"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestNodeCommandsComeFromTheComputersFacts(t *testing.T) {
	t.Parallel()
	m := store.Machine{Facts: []byte(`{"commands":[{"name":"restart","write":true},{"name":"status"}]}`)}
	cmds := (nodesHost{}).Commands(m)
	if len(cmds) != 2 || cmds[0].Name != "restart" || !cmds[0].Write || cmds[1].Name != "status" || cmds[1].Write {
		t.Fatalf("got %v", cmds)
	}
	for _, facts := range []string{``, `{}`, `{"commands":`, `{"commands":"restart"}`} {
		if cmds := (nodesHost{}).Commands(store.Machine{Facts: []byte(facts)}); len(cmds) != 0 {
			t.Errorf("%s: got %v, want no commands", facts, cmds)
		}
	}
}

func TestThreadEgressOfAThreadNoScheduleStartedAndNoConnectionIsNothing(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	if got := (inboxHost{s}).ThreadEgress(context.Background(), "t1"); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}
