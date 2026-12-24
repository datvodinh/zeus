package agents

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// A coordinator has a stay as every agent, with its tools and nothing else: no connections are asked for, no memory, no
// files, and no folder is saved. A daemon that knows no coordinators cannot take the stay for one of a thread.
func TestACoordinatorsStay(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.wake = "wk_1"
	call := func(tool, mark string) []step {
		return []step{{Do: "calling", Text: tool}, {Do: "call", Text: tool, Args: json.RawMessage(`"` + mark + `"`)}}
	}
	first := append(call("fleet", "a"), harnesstest.Wait("the next daemon of a coordinator"), step{Do: "git", Args: json.RawMessage(`{"host":"a"}`)})
	y.say(message("i1", append(first, call("list_threads", "b")...)...))
	y.until("call: did a")
	stays, err := y.at.now.s.db.Stays()
	if err != nil || len(stays) != 1 || proto.Unmarshal(stays[0].Assigned, &pb.RunAssigned{}) == nil {
		t.Errorf("another daemon can read %d stays (%v)", len(stays), err)
	}
	y.at.next(true)
	harnesstest.Go("the next daemon of a coordinator")
	y.settle()
	y.end()
	if got := y.text(); got != "call: did a, git: 0 unknown op, call: did b" {
		t.Errorf("it said %q", got)
	}
	got := slices.DeleteFunc(slices.Clone(y.heard), func(what string) bool { return strings.HasPrefix(what, "RunLines") || what == "AgentTool" })
	if want := []string{"RunAccept", "RunFinish"}; !slices.Equal(slices.Compact(got), want) {
		t.Errorf("the project side hears %q, not %q", got, want)
	}
}

// Without a sign-in for its harness a coordinator's stay ends at once, and the project side hears that this is why.
func TestACoordinatorWithNoSignIn(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	y := one(t)
	y.wake, y.harness = "wk_1", "gemini-cli"
	var none bool
	y.before = func(req *pb.Request) error {
		none = none || req.GetRunFinish().GetNoLogin()
		return nil
	}
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	y.end()
	if want := "could not start gemini-cli: No Gemini key on this computer: set GEMINI_API_KEY in the daemon's environment"; y.failed != want || !none {
		t.Errorf("it failed with %q, and it is for the sign-in: %v", y.failed, none)
	}
}
