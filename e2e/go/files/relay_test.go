package files

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
)

// A broker whose bucket only its own network reaches gives workers its own address for it and relays their
// requests: the worker mounts the projects' assets through the broker, and reads what is in the bucket.
func TestAWorkerReachesTheBucketThroughTheBroker(t *testing.T) {
	bucket := kit.NewBucket(t)
	b := stack.StartBroker(t, stack.Options{Args: bucket.Args, Env: bucket.Env, S3ViaBroker: true})
	_, app := b.Owner()
	app.Subscribe("fleet")
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: `{"rules":[]}`, ExtraEnv: []string{"DAEMON_RCLONE="}})
	mnt := filepath.Join(m.State, "assets")
	t.Cleanup(func() { _ = exec.Command("umount", mnt).Run() })
	stack.Eventually(t, 3*time.Minute, "the worker mounts the bucket", func() bool {
		out, _ := exec.Command("mount").Output()
		return bytes.Contains(out, []byte(mnt))
	})
	keys, _ := keysOf(t, m)
	if strings.TrimRight(keys.Endpoint, "/") != b.URL {
		t.Fatalf("the worker was given %q for the bucket, want the broker's %q", keys.Endpoint, b.URL)
	}
	bucket.Put(t, keys.Prefix+"p_relay/hello.txt", []byte("HELLO"))
	stack.Eventually(t, time.Minute, "the bucket's file in the worker's mount", func() bool {
		got, err := os.ReadFile(filepath.Join(mnt, "p_relay", "hello.txt"))
		return err == nil && string(got) == "HELLO"
	})

	// An rclone that is killed leaves its mount behind, dead. The worker mounts again by itself.
	if out, err := exec.Command("pkill", "-KILL", "-f", mnt+" --read-only").CombinedOutput(); err != nil {
		t.Fatalf("kill the worker's rclone: %v %s", err, out)
	}
	bucket.Put(t, keys.Prefix+"p_relay/after.txt", []byte("AGAIN"))
	stack.Eventually(t, time.Minute, "a new file, once the rclone was killed", func() bool {
		got, err := os.ReadFile(filepath.Join(mnt, "p_relay", "after.txt"))
		return err == nil && string(got) == "AGAIN"
	})
}
