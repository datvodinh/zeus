package files

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Each worker gets keys of its own, made through the S3 server's IAM API: a user whose policy reads
// <workspace>/assets/ and writes only its own staging folder, <workspace>/staging/<machine>/. Removing the worker
// deletes its user.
func TestWorkersGetKeysOfTheirOwn(t *testing.T) {
	s := startAssets(t)
	box := s.b.Pair(s.app, stack.MachineOpts{Name: "box", Role: "code", ExtraEnv: []string{"DAEMON_RCLONE="}})
	t.Cleanup(func() { _ = exec.Command("umount", filepath.Join(box.State, "assets")).Run() })
	var keys struct {
		AccessKey string `json:"access_key"`
		Prefix    string `json:"prefix"`
		Shared    bool   `json:"shared"`
	}
	stack.Eventually(t, 60*time.Second, "the worker's keys in its state folder", func() bool {
		b, err := os.ReadFile(filepath.Join(box.State, "bucket.json"))
		return err == nil && json.Unmarshal(b, &keys) == nil && keys.AccessKey != ""
	})
	if keys.Shared || keys.AccessKey == "app-dev" || !strings.HasSuffix(keys.Prefix, "/assets/") {
		t.Fatalf("keys of its own to the workspace's assets: %+v", keys)
	}
	if st, _ := os.Stat(filepath.Join(box.State, "bucket.json")); st.Mode().Perm() != 0o600 {
		t.Fatalf("the keys file is %v", st.Mode().Perm())
	}
	var id string
	for _, mc := range s.app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "box" {
			id = mc.Id
		}
	}
	user := "worker-" + id
	actions := kit.S3Users(t)[user]
	staging := s.bucket.Name + "/" + strings.TrimSuffix(keys.Prefix, "assets/") + "staging/" + id + "/*"
	writes := slices.DeleteFunc(slices.Clone(actions), func(a string) bool { return !strings.HasPrefix(a, "Write:") })
	if !slices.Contains(actions, "Read:"+s.bucket.Name+"/"+keys.Prefix+"*") || !slices.Equal(writes, []string{"Write:" + staging}) ||
		slices.Contains(actions, "Read:"+s.bucket.Name) {
		t.Fatalf("the worker's policy reads its workspace's assets and writes only its staging folder: %v", actions)
	}
	s.app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "revoke"}})
	stack.Eventually(t, 30*time.Second, "the removed worker's user deleted", func() bool {
		_, ok := kit.S3Users(t)[user]
		return !ok
	})
}
