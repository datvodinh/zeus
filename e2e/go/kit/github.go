package kit

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

func GitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	GitOut(t, dir, args...)
}

func GitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

const CoordRepo = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// pendingCard waits for the thread's next Inbox card that is not in seen.
func PendingCard(t *testing.T, app *stack.App, th *pb.Thread, seen map[string]bool) *pb.Approval {
	t.Helper()
	var card *pb.Approval
	stack.Eventually(t, 60*time.Second, "next card for "+th.Title, func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Thread == th.Id && !seen[a.Id] {
				card = a
				seen[a.Id] = true
				return true
			}
		}
		return false
	})
	return card
}
