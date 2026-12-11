package auth

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The operator removes a workspace beside the first (`broker workspace remove <id> -yes`) while the broker runs:
// its people are signed out and cannot sign in, its computer is cut off, and its schema and data folder are gone.
// The first workspace, its owner and its computer go on as before.
func TestAWorkspaceIsRemoved(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	dana, mine := b.Owner()
	mine.Subscribe("fleet")
	b.Pair(mine, stack.MachineOpts{Name: "dana-box", Role: "code"})
	riley := b.NewBrowser()
	if st, _ := riley.Register("Riley", b.AddWorkspace("Riley's")); st != 200 {
		t.Fatalf("claim the second workspace: %d", st)
	}
	theirs := riley.Open()
	theirs.Subscribe("fleet")
	rileyBox := b.Pair(theirs, stack.MachineOpts{Name: "riley-box", Role: "code"})

	list, err := b.Workspace("list")
	if err != nil {
		t.Fatalf("workspace list: %v %s", err, list)
	}
	var id string
	for line := range strings.SplitSeq(list, "\n") {
		if f := strings.Split(line, "\t"); len(f) == 4 && f[1] == `"Riley's"` && f[2] == "claimed" {
			id = f[0]
		}
	}
	if id == "" {
		t.Fatalf("workspace list has no claimed Riley's: %q", list)
	}
	schema := "ws_" + strings.TrimPrefix(id, "w_")

	// Refused: without -yes, the first workspace, an unknown id. Nothing changes.
	for _, args := range [][]string{{"remove", id}, {"remove", "-yes", firstWorkspace(t, list)}, {"remove", "w_nowhere", "-yes"}} {
		if out, err := b.Workspace(args...); err == nil {
			t.Fatalf("workspace %v was not refused: %s", args, out)
		}
	}
	if _, err := theirs.Try(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}); err != nil {
		t.Fatalf("a refused removal changed Riley's workspace: %v", err)
	}

	out, err := b.Workspace("remove", id, "-yes")
	if err != nil || !strings.Contains(out, "its row is deleted") {
		t.Fatalf("workspace remove: %v\n%s", err, out)
	}

	// Riley: signed out, the socket closed, no sign-in with the passkey, the setup link spent.
	if s := riley.State(); s["signedIn"] != false {
		t.Fatalf("Riley after the removal: %v", s)
	}
	stack.Eventually(t, 10*time.Second, "Riley's socket closes", func() bool {
		_, err := theirs.Try(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})
		return err != nil
	})
	if _, err := riley.TryOpen(); err == nil {
		t.Fatal("Riley opened the app socket after the removal")
	}
	again := b.NewBrowser()
	again.Passkey = riley.Passkey
	if st := again.SignIn(); st == 200 {
		t.Fatal("Riley's passkey signed in after the removal")
	}
	if rows := b.Strings(`SELECT schema_name FROM information_schema.schemata WHERE schema_name = $1`, schema); len(rows) != 0 {
		t.Fatalf("schema %s is still there", schema)
	}
	if _, err := os.Stat(filepath.Join(b.DataDir, "workspaces", id)); !os.IsNotExist(err) {
		t.Fatalf("the data folder of the removed workspace: %v", err)
	}
	if !strings.Contains(b.Proc.Output(), "workspace removed") {
		t.Fatal("the broker's log does not say it closed the workspace")
	}

	// Riley's computer: told why its connection ended, and it does not get back in, here or in the first workspace.
	stack.Eventually(t, 10*time.Second, "riley-box told the workspace was removed", func() bool {
		return strings.Contains(rileyBox.Proc.Output(), "the workspace was removed")
	})
	time.Sleep(4 * time.Second)
	if n := strings.Count(rileyBox.Proc.Output(), "msg=connected"); n != 1 {
		t.Fatalf("riley-box connected %d times, want only the once before the removal", n)
	}
	if n := b.Strings(`SELECT id FROM machines WHERE name = 'riley-box'`); len(n) != 0 {
		t.Fatalf("riley-box got into the first workspace: %v", n)
	}

	// Dana: still signed in, her computer still online, her workspace answers.
	mine = dana.Open()
	var names []string
	for _, m := range mine.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Online {
			names = append(names, m.Name)
		}
	}
	if !slices.Equal(names, []string{"dana-box"}) {
		t.Fatalf("Dana's computers online after the removal: %v", names)
	}
	if after, _ := b.Workspace("list"); strings.Contains(after, id) {
		t.Fatalf("workspace list still has the removed workspace: %q", after)
	}
}

func firstWorkspace(t *testing.T, list string) string {
	t.Helper()
	for line := range strings.SplitSeq(list, "\n") {
		if f := strings.Split(line, "\t"); len(f) == 4 && f[2] == "the first" {
			return f[0]
		}
	}
	t.Fatalf("workspace list has no first workspace: %q", list)
	return ""
}
