package forge

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const pullCoord = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["chat.message","tell me"],"steps":[
   {"mcp":"post_message","args":{"text":"[Fix the total](pr:Acme/Web#1) is ready, and [theirs](pr:other/place#9) is not ours."}}]},
 {"match":["chat.message","stream it"],"steps":[{"text":"See [the fix](pr:acme/web#1) now."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const pullWorker = `{"rules":[
 {"match":["start: fix"],"steps":[{"mcp":"open_pull_request","args":{"title":"Fix the total","head":"fix-total"}},{"text":"opened"}]},
 {"match":["start: own"],"steps":[{"mcp":"report_output","args":{"kind":"pr","name":"#5 By hand","url":"%[1]s/acme/web/pull/5"}},{"text":"I also looked at %[1]s/acme/web/pull/6 and %[1]s/other/place/pull/9"}]},
 {"match":["why not"],"steps":[{"text":"because"}]}
]}`

type pullStack struct {
	b   *stack.Broker
	br  *stack.Browser
	app *stack.App
	gh  *codehost.Host
	pr  *pb.Project
	box *stack.Machine
	// checkout is the repository on the machine.
	checkout string
}

func startPulls(t *testing.T, worker string) *pullStack {
	t.Helper()
	gh := codehost.Start(t, "acme", "web", "billing")
	b := stack.StartBroker(t, stack.Options{Env: append(gh.Env(), "BROKER_PULL_POLL=1s", "BROKER_PULL_IDLE=1h")})
	br, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "Acme/Web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(pullCoord)
	checkout := gh.Checkout("acme/web")
	if strings.Contains(worker, "%[1]s") {
		worker = fmt.Sprintf(worker, gh.Web())
	}
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": checkout}})
	return &pullStack{b: b, br: br, app: app, gh: gh, pr: pr, box: box, checkout: checkout}
}

// pull is a pull request as it stands on a stream, or nil.
func pull(app *stack.App, stream string, number int32) *pb.PullRequest {
	var out *pb.PullRequest
	for _, ev := range app.Events(stream) {
		if p := ev.GetPullRequestChanged().GetPullRequest(); p != nil && p.Number == number {
			out = p
		}
	}
	return out
}

func waitPull(t *testing.T, app *stack.App, stream string, number int32, what string, f func(*pb.PullRequest) bool) *pb.PullRequest {
	t.Helper()
	var got *pb.PullRequest
	stack.Eventually(t, 20*time.Second, what, func() bool {
		got = pull(app, stream, number)
		return got != nil && f(got)
	})
	return got
}

func inState(state string) func(*pb.PullRequest) bool {
	return func(p *pb.PullRequest) bool { return p.State == state }
}

func merge(app *stack.App, project string, number int32, sha string) (*pb.PullRequest, error) {
	res, err := app.Try(&pb.Request_PrMerge{PrMerge: &pb.PrMerge{Project: project, Repo: "acme/web", Number: number, HeadSha: sha}})
	return res.GetPullRequest(), err
}

// A pull request a thread opened reaches the thread and every chat that names it as a chip's state, keeps up with
// GitHub while someone looks, and merges from the app only when it is safe.
func TestPullRequestInTheChat(t *testing.T) {
	s := startPulls(t, pullWorker)
	th := kit.StartThread(t, s.app, s.pr.Id, "start: fix")
	kit.WaitFinished(t, s.app, th.Id, 1)
	stream, chat := "thread:"+th.Id, "chat:"+s.pr.Id

	// 1. The thread has it, opened by the thread, with what GitHub says.
	p := waitPull(t, s.app, stream, 1, "the thread's pull request", inState("open"))
	if p.Repo != "acme/web" || p.Title != "Fix the total" || p.Thread != th.Id || p.ThreadTitle != "start: fix" || p.Head != "fix-total" ||
		p.Base != "zeus/integration" || p.Checks != "none" || p.HeadSha != "sha1" || !strings.HasSuffix(p.Url, "/acme/web/pull/1") {
		t.Fatalf("pull request %+v", p)
	}
	if pull(s.app, chat, 1) != nil {
		t.Fatal("the chat has it before anyone named it")
	}

	// 2. The coordinator names it: the link carries only the number, and one of another repository is a plain link.
	s.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: s.pr.Id, Text: "tell me"}})
	s.app.Wait(chat, 20*time.Second, "the coordinator's post", func(ev *pb.StreamEvent) bool {
		return ev.GetChatMessage().GetText() == "[#1](pr:acme/web#1) is ready, and [theirs]("+s.gh.Web()+"/other/place/pull/9) is not ours."
	})
	waitPull(t, s.app, chat, 1, "the chat's pull request", inState("open"))
	if pull(s.app, chat, 9) != nil {
		t.Fatal("followed a pull request of another repository")
	}
	s.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: s.pr.Id, Text: "stream it"}})
	s.app.Wait(chat, 20*time.Second, "the streamed message, settled", func(ev *pb.StreamEvent) bool {
		return ev.GetChatMessage().GetText() == "See [#1](pr:acme/web#1) now."
	})

	// 3. GitHub changes: the mark follows on both streams.
	s.gh.API.Change("acme/web#1", func(f *codehost.Pull) {
		f.Title, f.SHA = "Fix the invoice total", "sha2"
		f.Files = []map[string]any{codehost.File("a.go", "modified", 31, 9, "@@ -1 +1 @@\n-a\n+b"), codehost.File("b.go", "added", 9, 0, "@@ -0,0 +1 @@\n+b")}
		f.Runs = []map[string]any{codehost.Run("test", "completed", "success", ""), codehost.Run("lint", "completed", "skipped", ""), codehost.Run("e2e", "completed", "failure", "2 tests failed")}
		f.Statuses = []map[string]any{{"context": "deploy", "state": "pending", "description": "Waiting"}}
	})
	for _, st := range []string{stream, chat} {
		p = waitPull(t, s.app, st, 1, "failed checks on "+st, func(p *pb.PullRequest) bool { return p.Checks == "failed" })
		if p.Title != "Fix the invoice total" || p.Files != 2 || p.Additions != 40 || p.Deletions != 9 || p.HeadSha != "sha2" {
			t.Fatalf("pull request on %s: %+v", st, p)
		}
	}

	// 4. The page: its checks with the failed one first, and the files.
	cs := s.app.Do(&pb.Request_PrChecks{PrChecks: &pb.PrChecks{Project: s.pr.Id, Repo: "acme/web", Number: 1}}).GetCheckRuns()
	got := make([]string, 0, len(cs.Checks))
	for _, c := range cs.Checks {
		got = append(got, c.Name+" "+c.State+" "+c.Detail)
	}
	if want := []string{"e2e failed 2 tests failed", "deploy running Waiting", "test passed ", "lint skipped "}; !slices.Equal(got, want) || cs.Denied {
		t.Fatalf("checks %q", got)
	}
	fs := s.app.Do(&pb.Request_PrFiles{PrFiles: &pb.PrFiles{Project: s.pr.Id, Repo: "acme/web", Number: 1}}).GetChangedFiles()
	if len(fs.Files) != 2 || fs.NextPage != 0 || fs.Files[0].Path != "a.go" || fs.Files[0].Patch != "@@ -1 +1 @@\n-a\n+b" || fs.Files[1].Status != "added" {
		t.Fatalf("files %+v", fs)
	}

	// 5. Merge is refused while a check fails, while one runs, when the head moved and when GitHub says no.
	refused := func(reason string, sha string) {
		t.Helper()
		_, err := merge(s.app, s.pr.Id, 1, sha)
		if err == nil || !strings.Contains(fmt.Sprint(err), reason) {
			t.Fatalf("want %s, got %v", reason, err)
		}
	}
	refused("A check on #1 failed", "sha2")
	s.gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.Runs = f.Runs[:1] })
	refused("still running", "sha2")
	s.gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.Statuses = nil })
	refused("changed since you opened it", "sha1")
	s.gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.Draft = true })
	refused("#1 is draft", "sha2")
	s.gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.Draft, f.MergeError = false, http.StatusMethodNotAllowed })
	refused("Required review is missing", "sha2")
	s.gh.API.Change("acme/web#1", func(f *codehost.Pull) { f.MergeError = 0 })

	// 6. Then it merges: once, at the head that was shown, recorded, and both streams turn.
	p, err := merge(s.app, s.pr.Id, 1, "sha2")
	if err != nil || p.State != "merged" || p.Checks != "passed" {
		t.Fatalf("merge: %+v %v", p, err)
	}
	waitPull(t, s.app, stream, 1, "merged in the thread", inState("merged"))
	waitPull(t, s.app, chat, 1, "merged in the chat", inState("merged"))
	refused("#1 is merged", "sha2")
	s.gh.API.Mu.Lock()
	merges := slices.Clone(s.gh.API.Merges)
	s.gh.API.Mu.Unlock()
	if len(merges) != 1 || merges[0]["sha"] != "sha2" || merges[0]["merge_method"] != "merge" {
		t.Fatalf("merges %v", merges)
	}
	if n := s.b.Strings(`SELECT action FROM audit WHERE action = 'pr.merge'`); len(n) != 1 {
		t.Fatalf("audit %v", n)
	}
	// A merged pull request is not asked about again.
	s.gh.API.Mu.Lock()
	reads := s.gh.API.Reads
	s.gh.API.Mu.Unlock()
	time.Sleep(2500 * time.Millisecond)
	s.gh.API.Mu.Lock()
	defer s.gh.API.Mu.Unlock()
	if s.gh.API.Reads != reads {
		t.Fatalf("asked %d more times after the merge", s.gh.API.Reads-reads)
	}
}

// Pull requests reported as outputs or named by address are followed too; what no app looks at is asked about rarely;
// and each app request stays inside its project.
func TestPullRequestsNamedByAddress(t *testing.T) {
	s := startPulls(t, pullWorker)
	for _, n := range []string{"5", "6", "7"} {
		s.gh.API.Put("acme/web#"+n, codehost.Pull{Title: "By hand", Head: "x", Base: "main", SHA: "s" + n})
	}
	th := kit.StartThread(t, s.app, s.pr.Id, "start: own")
	kit.WaitFinished(t, s.app, th.Id, 1)
	stream, chat := "thread:"+th.Id, "chat:"+s.pr.Id
	if p := waitPull(t, s.app, stream, 5, "the reported one", inState("open")); p.Thread != th.Id {
		t.Fatalf("reported: %+v", p)
	}
	if p := waitPull(t, s.app, stream, 6, "the one it named", inState("open")); p.Thread != "" {
		t.Fatalf("named: %+v", p)
	}
	s.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: s.pr.Id, Text: "what about " + s.gh.Web() + "/acme/web/pull/7?"}})
	waitPull(t, s.app, chat, 7, "the one you named", inState("open"))

	// Nobody has the chat open any more: #7 stays as it was until an app asks for it.
	s.app.Do(&pb.Request_Unsubscribe{Unsubscribe: &pb.Unsubscribe{Streams: []string{chat}}})
	s.gh.API.Change("acme/web#7", func(f *codehost.Pull) { f.Closed = true })
	s.gh.API.Change("acme/web#5", func(f *codehost.Pull) { f.Draft = true })
	waitPull(t, s.app, stream, 5, "a watched one follows", inState("draft"))
	time.Sleep(1500 * time.Millisecond)
	state := func() string {
		return s.b.Strings(`SELECT state FROM pull_requests WHERE number = 7`)[0]
	}
	if st := state(); st != "open" {
		t.Fatalf("an unwatched pull request was asked about: %s", st)
	}
	if p := s.app.Do(&pb.Request_PrGet{PrGet: &pb.PrGet{Project: s.pr.Id, Repo: "acme/web", Number: 7}}).GetPullRequest(); p.State != "closed" || state() != "closed" {
		t.Fatalf("pr.get: %+v", p)
	}

	// Another project's, a repository outside, and a number GitHub does not have.
	other := s.app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Other"}}).GetProject().GetProject()
	for _, g := range []*pb.PrGet{
		{Project: other.Id, Repo: "acme/web", Number: 7},
		{Project: s.pr.Id, Repo: "acme/billing", Number: 1},
		{Project: s.pr.Id, Repo: "acme/web", Number: 404},
		{Project: s.pr.Id, Repo: "../web", Number: 7},
	} {
		if _, err := s.app.Try(&pb.Request_PrGet{PrGet: g}); err == nil || !strings.Contains(fmt.Sprint(err), "not_found") {
			t.Fatalf("%v: %v", g, err)
		}
	}
	if _, err := merge(s.app, other.Id, 5, ""); err == nil {
		t.Fatal("merged through another project")
	}
}

// Many files come in pages; a huge patch is cut, a binary file says so. A repository that allows only squashing is
// squashed. Without permission to read checks the app is told, and nothing else breaks. Production takes the passkey.
func TestPullRequestPagesAndPermissions(t *testing.T) {
	s := startPulls(t, pullWorker)
	s.gh.API.Mu.Lock()
	s.gh.API.NoChecks, s.gh.API.SquashOnly = true, true
	s.gh.API.Mu.Unlock()
	fs := []map[string]any{
		codehost.File("big.txt", "modified", 60000, 0, "@@ -1 +1,60000 @@\n"+strings.Repeat("+0123456789\n", 60000)),
		codehost.File("logo.png", "added", 0, 0, ""), codehost.File("huge.txt", "modified", 9, 9, ""),
		{"filename": "new.go", "previous_filename": "old.go", "status": "renamed", "additions": 0, "deletions": 0, "changes": 0},
	}
	for i := len(fs); i < 120; i++ {
		fs = append(fs, codehost.File(fmt.Sprintf("f%03d.go", i), "modified", 1, 1, "@@ -1 +1 @@\n-a\n+b"))
	}
	s.gh.API.Put("acme/web#1", codehost.Pull{Title: "Wide", Head: "wide", Base: "main", SHA: "w1", Files: fs})
	get := &pb.PrGet{Project: s.pr.Id, Repo: "acme/web", Number: 1}
	p := s.app.Do(&pb.Request_PrGet{PrGet: get}).GetPullRequest()
	if p.Files != 120 || p.Checks != "unknown" {
		t.Fatalf("pull request %+v", p)
	}
	var all []*pb.ChangedFile
	for page := int32(1); page != 0; {
		r := s.app.Do(&pb.Request_PrFiles{PrFiles: &pb.PrFiles{Project: s.pr.Id, Repo: "acme/web", Number: 1, Page: page}}).GetChangedFiles()
		all = append(all, r.Files...)
		page = r.NextPage
	}
	if len(all) != 120 || all[119].Path != "f119.go" {
		t.Fatalf("%d files", len(all))
	}
	if b := all[0]; !b.Truncated || len(b.Patch) > 400<<10 || len(b.Patch) < 300<<10 || !strings.HasSuffix(b.Patch, "+0123456789") {
		t.Fatalf("big: truncated %v, %d bytes", b.Truncated, len(b.Patch))
	}
	if !all[1].Binary || all[1].Truncated || all[2].Binary || !all[2].Truncated || all[3].OldPath != "old.go" || all[3].Binary || all[3].Truncated {
		t.Fatalf("odd files %+v %+v %+v", all[1], all[2], all[3])
	}
	cs := s.app.Do(&pb.Request_PrChecks{PrChecks: &pb.PrChecks{Project: s.pr.Id, Repo: "acme/web", Number: 1}}).GetCheckRuns()
	if !cs.Denied || len(cs.Checks) != 0 {
		t.Fatalf("checks %+v", cs)
	}

	// On production the app confirms with the passkey first.
	s.app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: s.pr.Id, Name: "Web", Repos: s.pr.Repos, Env: "prod"}})
	if _, err := merge(s.app, s.pr.Id, 1, "w1"); err == nil || !strings.Contains(fmt.Sprint(err), "passkey") {
		t.Fatalf("merged production without the passkey: %v", err)
	}
	kit.StepUp(t, s.br)
	if p, err := merge(s.app, s.pr.Id, 1, "w1"); err != nil || p.State != "merged" {
		t.Fatalf("merge: %+v %v", p, err)
	}
	s.gh.API.Mu.Lock()
	defer s.gh.API.Mu.Unlock()
	if len(s.gh.API.Merges) != 1 || s.gh.API.Merges[0]["merge_method"] != "squash" {
		t.Fatalf("merges %v", s.gh.API.Merges)
	}
}

// Asking a thread about lines of a diff: the message keeps the lines, and the agent reads them before the words.
func TestAskAboutLines(t *testing.T) {
	s := startPulls(t, pullWorker)
	th := kit.StartThread(t, s.app, s.pr.Id, "start: fix")
	kit.WaitFinished(t, s.app, th.Id, 1)
	q := &pb.Quote{Path: "src/refunds.ts", StartLine: 46, EndLine: 48, Side: "new", Text: "for (const l of lines) {\n  total += l.amount\n}"}
	s.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "why not round each line?", Quote: q}})
	ev := s.app.Wait("thread:"+th.Id, 10*time.Second, "the message", func(ev *pb.StreamEvent) bool { return ev.GetUserMessage().GetQuote() != nil })
	if m := ev.GetUserMessage(); m.Text != "why not round each line?" || !proto.Equal(m.Quote, q) {
		t.Fatalf("message %+v", m)
	}
	kit.WaitFinished(t, s.app, th.Id, 2)
	want := "(About src/refunds.ts, lines 46-48)\\n\\u003e for (const l of lines) {\\n\\u003e   total += l.amount\\n\\u003e }\\n\\nwhy not round each line?"
	if calls := s.box.Calls(); !strings.Contains(calls, want) && !strings.Contains(calls, strings.ReplaceAll(want, "\\u003e", ">")) {
		t.Fatalf("the agent read: %s", calls)
	}
	for _, bad := range []*pb.Quote{{Path: "", StartLine: 1, EndLine: 1}, {Path: "a", StartLine: 0, EndLine: 1}, {Path: "a", StartLine: 5, EndLine: 4}} {
		if _, err := s.app.Try(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "x", Quote: bad}}); err == nil {
			t.Fatalf("took a bad quote %+v", bad)
		}
	}
}
