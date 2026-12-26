package chat

import (
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// lateScenario answers the late work's message with a memory entry, a file and a thread, any other message with
// hello, and the late records' wake with a line.
func lateScenario(name string) string {
	return `{"rules":[
	 {"match":["late.records"],"steps":[{"text":"Reviewed on ` + name + `."}]},
	 {"match":["chat.message","harbor word"],"steps":[
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"harbor word","text":"The harbor word is marzipan"}},
	   {"mcp":"files_write","args":{"path":"notes/late.md","text":"written late"}},
	   {"mcp":"start_thread","args":{"title":"Check the harbor","goal":"Check the harbor","needs":{"kind":"code"}}},
	   {"text":"Noted."}]},
	 {"match":["chat.message"],"steps":[{"text":"Hello from ` + name + `."}]}
	]}`
}

// lateProject is a project on the coordinator computer whose chat has one exchange.
type lateProject struct {
	b         *stack.Broker
	owner     *stack.Browser
	app       *stack.App
	co, linux *stack.Machine
	pr        *pb.Project
	chat      string
}

func startLate(t *testing.T, args ...string) *lateProject {
	t.Helper()
	// The state writer commits and watches its branch every second.
	b := stack.StartBroker(t, stack.Options{Args: append([]string{"-pull-poll=1s"}, args...)})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet", "inbox")
	co := b.StartCoordinator(lateScenario("the coordinator computer"))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: lateScenario("linux-1")})
	cm := machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	l := &lateProject{b: b, owner: owner, app: app, co: co, linux: linux, pr: pr, chat: "chat:" + pr.Id}
	// The policy file is the project's first state commit: once it is pushed, every copy knows what the writer made.
	l.pushed(t, ".zeus/policy.yaml", "")
	app.Subscribe(l.chat)
	l.say(t, app, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	return l
}

func (l *lateProject) say(t *testing.T, a *stack.App, text string) {
	t.Helper()
	stack.Eventually(t, 60*time.Second, "send "+text, func() bool {
		_, err := a.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: l.pr.Id, Text: text}})
		return err == nil
	})
}

// copyCurrent waits until the standby's copy is the project at rest: the same mark twice.
func (l *lateProject) copyCurrent(t *testing.T) {
	t.Helper()
	last := ""
	stack.Eventually(t, 60*time.Second, "the standby's copy is current", func() bool {
		now := copyMark(l.linux, l.pr.Id)
		settled := now != "" && now == last
		last = now
		return settled
	})
}

func (l *lateProject) asideFile() string {
	return filepath.Join(l.co.State, "project", "copies", "objects", l.pr.Id+".aside")
}

// lateThreads are the project's threads made of late records.
func (l *lateProject) lateThreads(t *testing.T, a *stack.App) []*pb.Thread {
	t.Helper()
	var out []*pb.Thread
	res, err := a.Try(&pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: l.pr.Id}})
	if err != nil {
		return nil
	}
	for _, th := range res.GetThreads().GetThreads() {
		if strings.HasPrefix(th.Title, "Work from ") {
			out = append(out, th)
		}
	}
	return out
}

// pushed waits until the project's writer committed path to its branch, with body when it is not empty, and has
// nothing more waiting.
func (l *lateProject) pushed(t *testing.T, path, body string) {
	t.Helper()
	stack.Eventually(t, 30*time.Second, path+" committed", func() bool {
		got, ok := l.b.GitHub.File(l.pr.Repository, integrationBranch, path)
		if !ok || (body != "" && got != body) {
			return false
		}
		for _, p := range l.app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
			if p.Id == l.pr.Id {
				return p.StateUnpushed == 0
			}
		}
		return false
	})
}

// integrationBranch is the integration branch the writer commits .zeus/ to.
const integrationBranch = "zeus/integration"

// lateWork has the coordinator computer write a chat exchange, a memory entry, a file and a thread while its standby
// is off, so the standby's copy has none of it. Its writer commits the file before the computer stops.
func (l *lateProject) lateWork(t *testing.T) {
	t.Helper()
	l.linux.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "the standby is off", func() bool { return !machineNamed(t, l.app, "linux-1").Online })
	l.say(t, l.app, "Remember the harbor word")
	answered(t, l.app, l.pr.Id, "Noted.")
	l.pushed(t, ".zeus/files/notes/late.md", "written late")
}

// wantLateThread waits for the one thread the late records became, with the report and the file among the project's
// files, and the coordinator woken for it.
func (l *lateProject) wantLateThread(t *testing.T) {
	t.Helper()
	there := l.owner.Open()
	there.Subscribe(l.chat)
	const line = stack.CoordinatorName + " had work from after the takeover: Work from " + stack.CoordinatorName + " after the takeover"
	there.Wait(l.chat, 120*time.Second, "the late records' line", func(ev *pb.StreamEvent) bool { return ev.GetQuietLine().GetText() == line })
	threads := l.lateThreads(t, there)
	if len(threads) != 1 || threads[0].State != "review_ready" {
		t.Fatalf("the late threads: %v", threads)
	}
	var report string
	for _, e := range there.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: l.pr.Id, Prefix: "late", Recursive: true}}).GetFiles().GetFiles() {
		if strings.HasSuffix(e.Path, "/late-records.md") {
			report = e.Path
		}
	}
	if report == "" {
		t.Fatal("the report is not among the project's files")
	}
	read := func(p string) (int, string) {
		st, body := l.owner.Get("/v1/files/" + l.pr.Id + "/raw?path=" + url.QueryEscape(p))
		return st, string(body)
	}
	st, text := read(report)
	if st != 200 {
		t.Fatalf("GET %s: %d", report, st)
	}
	for _, want := range []string{
		"Remember the harbor word", "Noted.", `"harbor word"`, "The harbor word is marzipan", "Check the harbor",
		"notes/late.md, 12 bytes: committed to the branch at .zeus/files/notes/late.md before the takeover",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the report lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "First") {
		t.Fatalf("the report has what the copy had:\n%s", text)
	}
	// single-writer: the file the coordinator computer committed after the copy is a change the project's writer did
	// not make. It is the project's once you keep it from the Inbox, not before.
	if st, _ := read("notes/late.md"); st != 404 {
		t.Fatalf("the late file is the project's before anyone kept it: %d", st)
	}
	kit.Keep(t, l.app, kit.HeldChange(t, l.app, ".zeus/files/notes/late.md"), true)
	stack.Eventually(t, 30*time.Second, "the kept file is the project's", func() bool {
		st, got := read("notes/late.md")
		return st == 200 && got == "written late"
	})
	stack.Eventually(t, 60*time.Second, "the coordinator is woken with late.records", func() bool {
		// The brief names the wake kind too: the thread's title is only in the wake.
		return strings.Contains(l.co.Calls()+l.linux.Calls(), "Work from "+stack.CoordinatorName)
	})
	stack.Eventually(t, 30*time.Second, "the aside file goes once the report arrived", func() bool {
		_, err := os.Stat(l.asideFile())
		return os.IsNotExist(err)
	})
	time.Sleep(6 * time.Second)
	if n := len(l.lateThreads(t, there)); n != 1 {
		t.Fatalf("%d late threads after another pass", n)
	}
}

// Work the coordinator computer did after its standby's last copy (a chat exchange, a memory entry, a file, a thread)
// becomes one thread when it is back, with late-records.md and the file, and the coordinator is woken with
// late.records.
func TestLateWorkBecomesAThread(t *testing.T) {
	l := startLate(t, "-standby-every=1s", "-standby-after=3s")
	lm := machineNamed(t, l.app, "linux-1")
	l.app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: l.pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	l.copyCurrent(t)
	l.lateWork(t)

	l.co.Proc.Stop()
	l.linux.Run()
	waitRow(t, l.app, l.pr.Id, "the project runs on its standby", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.CoordinatorState == "standby"
	})
	l.co.Run()
	l.wantLateThread(t)
}

// With nothing written after the copy no thread is made, and the aside file goes.
func TestNoLateWorkNoThread(t *testing.T) {
	l := startLate(t, "-standby-every=1s", "-standby-after=3s")
	lm := machineNamed(t, l.app, "linux-1")
	l.app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: l.pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	l.copyCurrent(t)

	l.co.Proc.Stop()
	waitRow(t, l.app, l.pr.Id, "the project runs on its standby", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.CoordinatorState == "standby"
	})
	l.co.Run()
	stack.Eventually(t, 90*time.Second, "the rows were set aside and the aside file went", func() bool {
		_, err := os.Stat(l.asideFile())
		return os.IsNotExist(err) && len(l.b.Strings(`SELECT project_id FROM public.project_asides WHERE project_id = $1`, l.pr.Id)) == 0 &&
			strings.Contains(l.b.Proc.Output(), `msg="late records reported"`) && strings.Contains(l.b.Proc.Output(), "empty=true")
	})
	if threads := l.lateThreads(t, l.app); len(threads) != 0 {
		t.Fatalf("a thread of nothing: %v", threads)
	}
	if strings.Contains(l.co.Calls()+l.linux.Calls(), "Work from ") {
		t.Fatal("the coordinator was woken for nothing")
	}
}

// After a restore from a backup (the first computer does not get the project back), its late work reaches the
// computer that runs the project.
func TestLateWorkAfterARestore(t *testing.T) {
	l := startLate(t, "-backup-every=1h")
	lm := machineNamed(t, l.app, "linux-1")
	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	l.app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})
	var kept *pb.Backup
	stack.Eventually(t, 90*time.Second, "the first backup", func() bool {
		list := l.app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		if len(list) == 1 && len(list[0].SealedKey) > 0 {
			kept = list[0]
		}
		return kept != nil
	})
	// The next backup is an hour away: what follows is in none.
	l.lateWork(t)
	l.linux.Run()

	l.co.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "the project's computer is away", func() bool {
		return !machineNamed(t, l.app, stack.CoordinatorName).Online
	})
	sk, err := hpke.NewDHKEMPrivateKey(phrase)
	if err != nil {
		t.Fatal(err)
	}
	data, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("project-backup-v1\n"+l.pr.Id), kept.SealedKey)
	if err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 60*time.Second, "linux-1 runs its project side", func() bool {
		res, err := l.app.Try(&pb.Request_BackupBox{BackupBox: &pb.BackupBox{Machine: lm.Id}})
		box := res.GetBoxKey()
		if err != nil || len(box.GetKey()) != 32 {
			return false
		}
		pk, err := hpke.DHKEM(ecdh.X25519()).NewPublicKey(box.Key)
		if err != nil {
			t.Fatal(err)
		}
		key, err := hpke.Seal(pk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("backup-restore-v1\n"+l.pr.Id+"\n"+lm.Id), data)
		if err != nil {
			t.Fatal(err)
		}
		_, err = l.app.Try(&pb.Request_BackupRestore{BackupRestore: &pb.BackupRestore{Project: l.pr.Id, Machine: lm.Id, Key: key}})
		return err == nil
	})
	waitRow(t, l.app, l.pr.Id, "the project runs where it was restored", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == "" && p.CoordinatorState == "ready"
	})

	l.co.Run()
	l.wantLateThread(t)
	if got := hostOf(l.app, l.pr.Id); got != lm.Id {
		t.Fatalf("the project went back to %q", got)
	}
}
