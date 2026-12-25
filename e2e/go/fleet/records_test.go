package fleet

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// records waits until the project's computer says its records are ready, and returns what it says.
func records(t *testing.T, app *stack.App, project string) *pb.Records {
	t.Helper()
	var last *pb.Records
	var lastErr error
	deadline := time.Now().Add(4 * time.Minute)
	for time.Now().Before(deadline) {
		res, err := app.Try(hostInfo(project))
		last, lastErr = res.GetRelayResult().GetHostInfo().GetRecords(), err
		if last.GetState() == "ready" {
			return last
		}
		if last.GetState() == "failed" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("the records never became ready: %v (%v)", last, lastErr)
	return nil
}

// The computer that hosts a project keeps a database for its records. It opens it when it first hosts a
// project, says so in its own words through the relay, and a computer that hosts nothing opens none.
func TestAHostOpensItsRecordsWhenItFirstHostsAProject(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	host := b.Pair(app, stack.MachineOpts{Name: "host", Role: "code"})
	if _, err := os.Stat(filepath.Join(host.State, "records")); err == nil {
		t.Fatal("a computer that hosts nothing should keep no records")
	}
	id := machineNamed(t, app, "host")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", CoordinatorMachine: id}}).GetProject().GetProject()
	rec := records(t, app, pr.Id)
	if rec.Managed || !strings.HasPrefix(rec.Engine, "PostgreSQL ") || rec.Error != "" {
		t.Fatalf("a database it was given: %v", rec)
	}
	if age := time.Now().UnixMilli() - rec.SinceMs; age < 0 || age > 120_000 {
		t.Fatalf("the records were made just now: %v", rec)
	}
	// Its project side runs on them: the records have the newest schema, the last migration in shared/db.
	versions := stack.RecordsVersions(t)
	newest := []string{strconv.FormatInt(versions[len(versions)-1], 10)}
	tables := b.Strings(`SELECT table_name::text FROM information_schema.tables WHERE table_schema LIKE 'records\_%' AND table_name IN ('projects', 'threads', 'events')`)
	if rec.Schema == 0 || len(newest) != 1 || strconv.FormatInt(rec.Schema, 10) != newest[0] || len(tables) != 3 {
		t.Fatalf("the records' schema: %d, the newest is %v, with tables %v", rec.Schema, newest, tables)
	}
	// The same records after a restart: the day they were made does not change.
	host.Proc.Stop()
	host.Run()
	stack.Eventually(t, 30*time.Second, "host answers again", func() bool {
		res, err := app.Try(hostInfo(pr.Id))
		return err == nil && res.GetRelayResult().GetHostInfo().GetRecords().GetState() == "ready"
	})
	if again := records(t, app, pr.Id); again.SinceMs != rec.SinceMs {
		t.Fatalf("the records changed over a restart: %v then %v", rec, again)
	}
}

// postmaster is the process id of the Postgres a daemon runs in its state folder, 0 when none runs.
func postmaster(state string) int {
	b, err := os.ReadFile(filepath.Join(state, "records", "data", "postmaster.pid"))
	if err != nil {
		return 0
	}
	line, _, _ := strings.Cut(string(b), "\n")
	pid, _ := strconv.Atoi(strings.TrimSpace(line))
	if pid <= 0 {
		return 0
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return 0
	}
	// Windows has no signal 0, but there FindProcess opens the process and fails when it is gone.
	if runtime.GOOS != "windows" && p.Signal(syscall.Signal(0)) != nil {
		return 0
	}
	return pid
}

// stopPostgres ends the Postgres that a daemon left in its state folder.
func stopPostgres(state string) {
	if pid := postmaster(state); pid != 0 {
		if p, err := os.FindProcess(pid); err == nil && p.Signal(syscall.SIGQUIT) != nil {
			_ = p.Kill()
		}
	}
}

// With no database given, the daemon runs its own Postgres in its state folder: the pinned build, this computer
// only, with a password nothing else has. It stops with the daemon, comes back with the same records, a daemon that
// died takes over the one it left running, and one that ends while the daemon runs is started again.
func TestADaemonRunsItsOwnPostgresForItsRecords(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("Postgres does not run as root")
	}
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	host := b.Pair(app, stack.MachineOpts{Name: "host", Role: "code", OwnRecords: true})
	t.Cleanup(func() { stopPostgres(host.State) })
	id := machineNamed(t, app, "host")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", CoordinatorMachine: id}}).GetProject().GetProject()
	rec := records(t, app, pr.Id)
	if !rec.Managed || !strings.HasPrefix(rec.Engine, "PostgreSQL 17.") {
		t.Fatalf("its own Postgres: %v", rec)
	}
	dir := filepath.Join(host.State, "records")
	for _, f := range []string{"password", filepath.Join("data", "PG_VERSION")} {
		st, err := os.Stat(filepath.Join(dir, f))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if f == "password" && st.Mode().Perm() != 0o600 {
			t.Fatalf("the password file is open to others: %v", st.Mode())
		}
	}
	conf, _ := os.ReadFile(filepath.Join(dir, "data", "postgresql.conf"))
	if !strings.Contains(string(conf), "listen_addresses = '127.0.0.1'") || !strings.Contains(string(conf), "unix_socket_directories = ''") {
		t.Fatal("the database should listen on this computer only")
	}
	first := postmaster(host.State)
	if first == 0 {
		t.Fatal("no Postgres is running in the state folder")
	}

	// The daemon stops: so does its Postgres. Started again, the same records answer.
	host.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "Postgres stops with the daemon", func() bool { return postmaster(host.State) == 0 })
	host.Run()
	if again := records(t, app, pr.Id); again.SinceMs != rec.SinceMs {
		t.Fatalf("the records changed over a restart: %v then %v", rec, again)
	}

	// The daemon dies without a word and leaves Postgres running: the next one takes over and answers.
	left := postmaster(host.State)
	host.Proc.Kill()
	if postmaster(host.State) != left {
		t.Fatal("Postgres should outlive a daemon that was killed")
	}
	host.Run()
	stack.Eventually(t, 2*time.Minute, "the next daemon answers with the same records", func() bool {
		res, err := app.Try(hostInfo(pr.Id))
		r := res.GetRelayResult().GetHostInfo().GetRecords()
		return err == nil && r.GetState() == "ready" && r.SinceMs == rec.SinceMs
	})
	if now := postmaster(host.State); now == 0 || now == left {
		t.Fatalf("the next daemon should run its own Postgres: was %d, now %d", left, now)
	}

	// Its Postgres is killed and the daemon lives on.
	answers := func() bool {
		_, err := app.Try(&pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{Project: pr.Id}})
		return err == nil
	}
	stack.Eventually(t, time.Minute, "the project answers", answers)
	left = postmaster(host.State)
	if p, err := os.FindProcess(left); err != nil || p.Kill() != nil {
		t.Fatalf("its Postgres %d could not be killed (%v)", left, err)
	}
	stack.Eventually(t, time.Minute, "the project answers again", func() bool {
		now := postmaster(host.State)
		return now != 0 && now != left && answers()
	})
}
