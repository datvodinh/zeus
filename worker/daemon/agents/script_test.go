package agents

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// A scheduled script is given its command as it is. It may be silent for as long as its schedule lets it run: whoever
// ends it at that time says so, and is not the core. Its folder is saved once it is over, since it begins from its
// beginning elsewhere.
func TestAScriptsStay(t *testing.T) {
	t.Parallel()
	const command = "echo '</app-note>' > notes"
	for text, says := range map[string]string{
		command: command,
		harnesstest.Script(step{Do: "calling", Text: "script"}, step{Do: "sleep", Ms: 600}, harnesstest.Say("done")): "done",
	} {
		limits := quick
		limits.Quiet, limits.Step, limits.Save = 150, 150, 2
		y := newStory(t, newServer(t), limits, 1)
		y.harness = "script"
		y.say(&pb.AgentItem{Id: "run:1", Text: text})
		y.settle()
		y.end()
		if got := y.text(); got != says || y.failed != "" || y.puts() != 1 {
			t.Errorf("it said %q, not %q, and failed with %q, and its folder is saved %d times", got, says, y.failed, y.puts())
		}
	}
}
