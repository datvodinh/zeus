package fleet

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const helloFrom = `{"rules":[{"match":["chat.message"],"steps":[{"text":"Hello from %s."}]}]}`

// One broker serves several workspaces (ADR 0007), each apart from the others by construction: its own schema in
// the database, its own data folder, its own CA and vault key. The operator makes a workspace and its one-time
// link claims it, unless the broker was told to serve only its first. Two owners on one broker each pair a computer and run a
// project there; neither sees, reaches or is told of anything of the other's, by its id or otherwise.
func TestTwoWorkspacesOnOneBroker(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s", "-workspaces=false"}})
	dana, mine := b.Owner()
	mine.Subscribe("fleet", "projects", "inbox")

	// A broker told to serve one keeps to its first workspace: the link claims nothing.
	link := b.AddWorkspace("Riley's")
	riley := b.NewBrowser()
	if st, _ := riley.Register("Riley", link); st != 403 {
		t.Fatalf("a second workspace was claimed on a broker of one: %d", st)
	}
	b.RestartWith("-workspaces=true")
	mine = dana.Open()
	mine.Subscribe("fleet", "projects", "inbox")
	if st, codes := riley.Register("Riley", link); st != 200 || len(codes) != 8 {
		t.Fatalf("claim the second workspace: status %d", st)
	}
	// The link worked once, and the first workspace's own link is spent too.
	for _, token := range []string{link, b.SetupToken()} {
		if st, _ := b.NewBrowser().Register("Mallory", token); st != 403 {
			t.Fatalf("a spent setup link made an owner: %d", st)
		}
	}
	theirs := riley.Open()
	theirs.Subscribe("fleet", "projects", "inbox")

	// Each pairs a computer: the setup code names the workspace's own CA, and the computer lands in it.
	b.Pair(mine, stack.MachineOpts{Name: "dana-box", Role: "code", Scenario: strings.Replace(helloFrom, "%s", "dana-box", 1)})
	b.Pair(theirs, stack.MachineOpts{Name: "riley-box", Role: "code", Scenario: strings.Replace(helloFrom, "%s", "riley-box", 1)})
	names := func(app *stack.App) []string {
		var out []string
		for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			out = append(out, m.Name)
		}
		return out
	}
	if a, r := names(mine), names(theirs); !slices.Equal(a, []string{"dana-box"}) || !slices.Equal(r, []string{"riley-box"}) {
		t.Fatalf("each owner's computers: %v and %v", a, r)
	}
	danaBox, rileyBox := machineNamed(t, mine, "dana-box"), machineNamed(t, theirs, "riley-box")

	// Each runs a project on their computer, and it answers.
	run := func(app *stack.App, create *pb.ProjectCreate, machine, from string) string {
		t.Helper()
		name := create.Name
		create.Env, create.CoordinatorMachine = "dev", machine
		pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: create}).GetProject().GetProject()
		app.Subscribe("chat:" + pr.Id)
		stack.Eventually(t, 60*time.Second, "send in "+name, func() bool {
			_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Hi from " + name}})
			return err == nil
		})
		app.Wait("chat:"+pr.Id, 30*time.Second, "an answer in "+name, func(ev *pb.StreamEvent) bool {
			return ev.GetChatMessage().GetAuthor() == "coordinator" && ev.GetChatMessage().GetText() == "Hello from "+from+"."
		})
		return pr.Id
	}
	billing := run(mine, &pb.ProjectCreate{Repository: stack.NewRepository("billing"), MakeRepository: true, Name: "Billing"}, danaBox, "dana-box")
	// Only the broker's first workspace may make a repository through the App: Riley names one their own GitHub
	// account can push to.
	gardenRepo := b.GitHub.NewRepo("garden")
	b.GitHub.Mu.Lock()
	b.GitHub.Tokens["gho_riley"] = []string{gardenRepo}
	b.GitHub.Mu.Unlock()
	theirs.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_riley"}})
	garden := run(theirs, &pb.ProjectCreate{Repository: gardenRepo, Name: "Garden"}, rileyBox, "riley-box")

	// Riley's list, streams and Inbox have nothing of Dana's.
	for _, p := range theirs.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id != garden {
			t.Fatalf("Riley's projects have %q", p.Name)
		}
	}
	for _, stream := range []string{"fleet", "projects", "inbox"} {
		for _, ev := range theirs.Events(stream) {
			if s := ev.String(); strings.Contains(s, "dana-box") || strings.Contains(s, "Billing") || strings.Contains(s, billing) || strings.Contains(s, danaBox) {
				t.Fatalf("Riley's %s stream has Dana's: %s", stream, s)
			}
		}
	}

	// Asked for by id, Dana's project and computer are not there for Riley.
	no := func(what string, p any) {
		t.Helper()
		if res, err := theirs.Try(p); err == nil {
			t.Fatalf("%s across workspaces was answered: %v", what, res)
		}
	}
	no("a message", &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: billing, Text: "Let me in"}})
	no("a call to the project's computer", hostInfo(billing))
	no("a project on the other's computer", &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Squat", Env: "dev", CoordinatorMachine: danaBox}})
	no("removing the other's computer", &pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: danaBox, Decision: "revoke"}})
	no("a move onto the own computer", &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: billing, CoordinatorMachine: rileyBox}})
	theirs.SubscribeFrom("chat:"+billing, 0)
	time.Sleep(2 * time.Second)
	if evs := theirs.Events("chat:" + billing); len(evs) != 0 {
		t.Fatalf("Riley reads Dana's chat: %d events", len(evs))
	}
	if got := mine.Text("chat:" + billing); slices.Contains(got, "Let me in") {
		t.Fatalf("Dana's chat took Riley's message: %q", got)
	}

	// Backups are one workspace's: its key, its list, its sealed copies.
	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	mine.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})
	stack.Eventually(t, 60*time.Second, "Dana's backup", func() bool {
		st, _ := dana.Get("/v1/backups/" + billing)
		return st == 200
	})
	if list := theirs.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups(); list.GetPublicKey() != "" || len(list.GetBackups()) != 0 {
		t.Fatalf("Riley's backups: %v", list)
	}
	if st, _ := riley.Get("/v1/backups/" + billing); st == 200 {
		t.Fatal("Riley downloads Dana's backup")
	}

	// Where it is kept: Riley's rows in a schema of their own, Riley's keys in a folder of their own.
	schemas := b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_schema LIKE 'ws\_%' AND table_name = 'machines'`)
	if len(schemas) != 1 {
		t.Fatalf("one schema for the second workspace: %v", schemas)
	}
	if rows := b.Strings(`SELECT name FROM ` + schemas[0] + `.machines`); !slices.Equal(rows, []string{"riley-box"}) {
		t.Fatalf("the second workspace's computers: %v", rows)
	}
	if rows := b.Strings(`SELECT name FROM public.machines`); !slices.Equal(rows, []string{"dana-box"}) {
		t.Fatalf("the first workspace's computers: %v", rows)
	}
	folders, _ := filepath.Glob(filepath.Join(b.DataDir, "workspaces", "*"))
	if len(folders) != 1 {
		t.Fatalf("one data folder for the second workspace: %v", folders)
	}
	for _, f := range []string{"ca.pem", "ca.key", "vault.key"} {
		first, err1 := os.ReadFile(filepath.Join(b.DataDir, f))
		second, err2 := os.ReadFile(filepath.Join(folders[0], f))
		if err1 != nil || err2 != nil || bytes.Equal(first, second) {
			t.Fatalf("%s is not each workspace's own: %v %v", f, err1, err2)
		}
	}

	// A workspace is claimed by an email code as well, once: the same link sends no code to a second address.
	third := b.AddWorkspace("")
	sam := b.NewBrowser()
	if st, body := sam.Post("/v1/auth/email/start", map[string]string{"email": "sam@example.com", "setupToken": third}); st != 200 {
		t.Fatalf("email start with a setup link: %d %s", st, body)
	}
	if st, body := sam.Post("/v1/auth/email/finish", map[string]string{"email": "sam@example.com", "code": b.MailCode("sam@example.com")}); st != 200 {
		t.Fatalf("email finish with a setup link: %d %s", st, body)
	}
	if got := names(sam.Open()); len(got) != 0 {
		t.Fatalf("a new workspace has computers: %v", got)
	}
	_, _ = b.NewBrowser().Post("/v1/auth/email/start", map[string]string{"email": "eve@example.com", "setupToken": third})
	if code := b.MailCode("eve@example.com"); code != "" {
		t.Fatalf("a spent setup link mailed a code: %q", code)
	}
	if n := b.Strings(`SELECT count(*)::text FROM public.users WHERE workspace_id <> ''`); n[0] != "3" {
		t.Fatalf("three owners, each with a workspace: %v", n)
	}

	// Both go on after the broker restarts: every workspace with an owner is opened again.
	b.Restart()
	for _, o := range []struct {
		br            *stack.Browser
		project, from string
	}{{dana, billing, "dana-box"}, {riley, garden, "riley-box"}} {
		app := o.br.Open()
		app.Subscribe("chat:" + o.project)
		stack.Eventually(t, 60*time.Second, "send after the restart", func() bool {
			_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: o.project, Text: "Still there?"}})
			return err == nil
		})
		stack.Eventually(t, 60*time.Second, "an answer after the restart", func() bool {
			got := app.Text("chat:" + o.project)
			return len(slices.DeleteFunc(got, func(s string) bool { return s != "Hello from "+o.from+"." })) == 2
		})
	}
}
