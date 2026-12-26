package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A scheduled script outlives its computer's daemon as an agent does: it runs once, and its log is whole. One whose
// computer loses its power runs again from its start, and its log is that of the last time.
func TestAScriptAndARestart(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{HostScripts: true})
	for _, c := range []struct {
		what   string
		end    func()
		away   time.Duration
		starts int
	}{
		{"stopped", func() { y.box.Proc.Stop() }, time.Second / 2, 1},
		{"killed", func() { y.box.Proc.Kill() }, 3 * time.Second, 1},
		{"without power", func() { y.box.PowerCut() }, 0, 2},
	} {
		dir := t.TempDir()
		ran := func() string {
			b, _ := os.ReadFile(filepath.Join(dir, "ran.txt"))
			return string(b)
		}
		sc := kit.SetSchedule(t, y.app, &pb.Schedule{
			Project: y.project, Name: "Backup", Every: "6h", Kind: "script", Notify: "never", TimeoutS: 120,
			Run: fmt.Sprintf("cd %s; echo began | tee -a ran.txt; while [ ! -e go ]; do sleep 0.1; done; echo ended | tee -a ran.txt", dir),
		})
		if _, err := kit.ActSchedule(y.app, sc.Id, "run_now"); err != nil {
			t.Fatal(err)
		}
		stack.Eventually(t, 20*time.Second, "the script runs", func() bool { return ran() == "began\n" })
		c.end()
		time.Sleep(c.away)
		y.box.Run()
		stack.Eventually(t, 30*time.Second, c.what+": it runs again", func() bool { return ran() == strings.Repeat("began\n", c.starts) })
		if err := os.WriteFile(filepath.Join(dir, "go"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		runs := kit.WaitRuns(t, y.app, sc.Id, c.what+": it ended", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State != "running" })
		if r := runs[0]; r.State != "succeeded" || r.ExitCode != 0 || r.Log != "began\nended\n" || r.MachineName != "box" {
			t.Errorf("%s: its run is %+v", c.what, r)
		}
		if want := strings.Repeat("began\n", c.starts) + "ended\n"; ran() != want {
			t.Errorf("%s: it wrote %q, not %q", c.what, ran(), want)
		}
	}
}
