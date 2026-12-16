//go:build integration

package forge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// answer reads a tool's JSON answer.
func answer(t *testing.T, s string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		t.Fatalf("answer %q is not JSON: %v", s, err)
	}
	return out
}

// withRun gives the fake host a run of thr_1 on machine m1.
func (w *world) withRun() *computers.Machine {
	w.h.run = store.Run{ID: "run_1", ThreadID: "thr_1"}
	return &computers.Machine{ID: "m1"}
}

func TestOpenPullRequestRefusesBeforeAskingAnyone(t *testing.T) {
	cases := []struct {
		name, args, want string
	}{
		{"no title", `{"repo":"acme/app","head":"feature"}`, "needs a title"},
		{"a blank title", `{"repo":"acme/app","title":"  ","head":"feature"}`, "needs a title"},
		{"no head", `{"repo":"acme/app","title":"Add"}`, "push a branch first"},
		{"HEAD as head", `{"repo":"acme/app","title":"Add","head":"HEAD"}`, "push a branch first"},
		{"no repository among several", `{"title":"Add","head":"feature"}`, "name the repository"},
		{"another repository", `{"repo":"other/repo","title":"Add","head":"feature"}`, "not one of this task's repositories"},
		{"malformed arguments", `{"repo":`, "needs a title"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			d := w.withRun()
			out, err := w.s.OpenPullRequest(context.Background(), d, &pb.AgentToolCall{Run: "run_1", ArgsJson: c.args})
			if err != nil {
				t.Fatalf("OpenPullRequest: %v", err)
			}
			got := answer(t, out)
			if got["ok"] != false || !strings.Contains(got["error"].(string), c.want) {
				t.Errorf("answer = %v, want a refusal with %q", got, c.want)
			}
			if len(w.h.asked) != 0 || len(w.gh.repo("acme/app").opened) != 0 {
				t.Error("a refused pull request still asked for approval or reached GitHub")
			}
		})
	}
}

func TestOpenPullRequestOpensAfterApprovalAndFollowsIt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	d := w.withRun()
	w.h.decision = &pb.ApprovalDecision{Decision: "allow"}
	r := w.gh.repo("acme/app")
	r.openAs = seam.Opened{Number: 7, URL: "https://github.com/acme/app/pull/7"}
	w.pull("acme/app", open(7, "abc"))

	out, err := w.s.OpenPullRequest(ctx, d, &pb.AgentToolCall{Run: "run_1", ArgsJson: `{"repo":"Acme/App.git","title":"Add checkout","head":"feature","body":"why"}`})
	if err != nil {
		t.Fatalf("OpenPullRequest: %v", err)
	}
	got := answer(t, out)
	if got["ok"] != true || got["number"] != float64(7) || got["link"] != "[#7](pr:acme/app#7)" {
		t.Errorf("answer = %v", got)
	}
	if len(r.opened) != 1 || r.opened[0].Base != stategit.IntegrationBranch || r.opened[0].Head != "feature" || r.opened[0].Body != "why" {
		t.Errorf("opened = %+v, want one into the integration branch", r.opened)
	}
	if len(w.h.asked) != 1 || w.h.asked[0].Approval.Action != "push" || !strings.Contains(w.h.asked[0].Approval.Detail, stategit.IntegrationBranch) {
		t.Errorf("asked = %v, want one push approval naming the base", w.h.asked)
	}
	row := w.stored(7)
	if row.ThreadID != "thr_1" || row.State != "open" {
		t.Errorf("stored row = %+v, want it owned by thr_1 and open", row)
	}
	if n := w.count(`SELECT count(*) FROM pull_request_streams WHERE number = 7 AND stream = 'thread:thr_1'`); n != 1 {
		t.Errorf("the thread's stream follows the pull request %d times, want 1", n)
	}
	var output bool
	for _, e := range w.h.events {
		if o := e.ev.GetOutputAdded().GetOutput(); o != nil && o.Kind == "pr" && e.stream == "thread:thr_1" {
			output = true
		}
	}
	if !output {
		t.Error("the thread got no pull request output")
	}
	if !slices.Contains(w.h.actions(), "github.pull_request") {
		t.Errorf("audits = %v", w.h.actions())
	}
}

func TestOpenPullRequestKeepsTheBaseTheThreadNames(t *testing.T) {
	w := newWorld(t)
	d := w.withRun()
	w.h.decision = &pb.ApprovalDecision{Decision: "allow"}
	lib := w.gh.repo("acme/lib")
	lib.openAs = seam.Opened{Number: 3}
	w.pull("acme/lib", open(3, "abc"))
	args := `{"repo":"acme/lib","title":"Add","head":"feature"}`
	if _, err := w.s.OpenPullRequest(context.Background(), d, &pb.AgentToolCall{Run: "run_1", ArgsJson: args}); err != nil {
		t.Fatalf("OpenPullRequest: %v", err)
	}
	if len(lib.opened) != 1 || lib.opened[0].Base != "" {
		t.Errorf("opened = %+v, want the default branch of a repository that is not the project's own", lib.opened)
	}
	app := w.gh.repo("acme/app")
	app.openAs = seam.Opened{Number: 8}
	args = `{"repo":"acme/app","title":"Add","head":"feature","base":"release"}`
	if _, err := w.s.OpenPullRequest(context.Background(), d, &pb.AgentToolCall{Run: "run_1", ArgsJson: args}); err != nil {
		t.Fatalf("OpenPullRequest: %v", err)
	}
	if len(app.opened) != 1 || app.opened[0].Base != "release" {
		t.Errorf("opened = %+v, want base release", app.opened)
	}
}

func TestOpenPullRequestStopsWhenNotApprovedOrGitHubRefuses(t *testing.T) {
	args := `{"repo":"acme/app","title":"Add","head":"feature"}`
	t.Run("denied", func(t *testing.T) {
		w := newWorld(t)
		d := w.withRun()
		w.h.decision = &pb.ApprovalDecision{Decision: "deny", Reason: "not now"}
		out, err := w.s.OpenPullRequest(context.Background(), d, &pb.AgentToolCall{Run: "run_1", ArgsJson: args})
		if err != nil {
			t.Fatal(err)
		}
		if got := answer(t, out); got["ok"] != false || !strings.Contains(got["error"].(string), "not now") {
			t.Errorf("answer = %v", got)
		}
		if len(w.gh.repo("acme/app").opened) != 0 {
			t.Error("a denied pull request was opened")
		}
	})
	t.Run("the approval fails", func(t *testing.T) {
		w := newWorld(t)
		d := w.withRun()
		w.h.askErr = errors.New("expired")
		if _, err := w.s.OpenPullRequest(context.Background(), d, &pb.AgentToolCall{Run: "run_1", ArgsJson: args}); err == nil {
			t.Error("a failed approval was answered without an error")
		}
	})
	t.Run("GitHub refuses", func(t *testing.T) {
		w := newWorld(t)
		d := w.withRun()
		w.h.decision = &pb.ApprovalDecision{Decision: "allow"}
		w.gh.repo("acme/app").openErr = &seam.GitHubError{Status: http.StatusUnprocessableEntity, Message: "no commits between"}
		out, err := w.s.OpenPullRequest(context.Background(), d, &pb.AgentToolCall{Run: "run_1", ArgsJson: args})
		if err != nil {
			t.Fatal(err)
		}
		if got := answer(t, out); got["ok"] != false || !strings.Contains(got["error"].(string), "no commits between") {
			t.Errorf("answer = %v", got)
		}
		if n := w.count(`SELECT count(*) FROM pull_requests`); n != 0 {
			t.Errorf("%d pull requests stored after GitHub refused", n)
		}
	})
}

func TestGitCredentialIsGivenOnlyForTheRunsRepositories(t *testing.T) {
	cases := []struct {
		name  string
		ask   *pb.GitCredentialGet
		token bool
		audit string
	}{
		{"the project's repository", &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "github.com", Path: "acme/app.git"}, true, "git.credential"},
		{"mixed case and slashes", &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "GitHub.com", Path: "/Acme/Lib/"}, true, "git.credential"},
		{"another repository", &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "github.com", Path: "other/repo.git"}, false, "git.credential_refused"},
		{"another host", &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "evil.example", Path: "acme/app.git"}, false, ""},
		{"plain http", &pb.GitCredentialGet{Run: "run_1", Protocol: "http", Host: "github.com", Path: "acme/app.git"}, false, ""},
		{"an empty path", &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "github.com"}, false, "git.credential_refused"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			d := w.withRun()
			got, err := w.s.GitCredential(context.Background(), d, c.ask)
			if err != nil {
				t.Fatalf("GitCredential: %v", err)
			}
			if c.token != (got.Password == "read-token") || c.token != (got.Username == "x-access-token") || len(w.gh.tokens) != 0 {
				t.Errorf("credential = %v, want a token: %v", got, c.token)
			}
			if c.token && got.ExpiresMs == 0 {
				t.Error("a token without the time it expires")
			}
			if c.audit == "" && len(w.h.actions()) != 0 || c.audit != "" && !slices.Contains(w.h.actions(), c.audit) {
				t.Errorf("audits = %v, want %q", w.h.actions(), c.audit)
			}
		})
	}
}

func TestProjectCredentialGoesOnlyToTheCoordinatorsComputerAndItsStandby(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`UPDATE projects SET coordinator_machine = 'm1', coordinator_standby = 'm3' WHERE id IN ('p1', 'p2')`)
	if got, err := w.s.GitCredential(ctx, &computers.Machine{ID: "m3"}, &pb.GitCredentialGet{Project: "p1"}); err != nil || got.Password != "read-token" {
		t.Errorf("the standby got %v, %v", got, err)
	}

	got, err := w.s.GitCredential(ctx, &computers.Machine{ID: "m1"}, &pb.GitCredentialGet{Project: "p1"})
	if err != nil {
		t.Fatalf("GitCredential: %v", err)
	}
	if got.Password != "read-token" || got.Url != "https://github.com/acme/app.git" {
		t.Errorf("credential = %v", got)
	}
	got, err = w.s.GitCredential(ctx, &computers.Machine{ID: "m2"}, &pb.GitCredentialGet{Project: "p1"})
	if err != nil || got.Password != "" {
		t.Errorf("another computer got %v, %v", got, err)
	}
	if !slices.Contains(w.h.actions(), "git.credential_refused") {
		t.Errorf("audits = %v, want the refusal", w.h.actions())
	}
	if got, err = w.s.GitCredential(ctx, &computers.Machine{ID: "m1"}, &pb.GitCredentialGet{Project: "p2"}); err != nil || got.Password != "" {
		t.Errorf("a project without a repository got %v, %v", got, err)
	}
	_, err = w.s.GitCredential(ctx, &computers.Machine{ID: "m1"}, &pb.GitCredentialGet{Project: "nope"})
	wantCode(t, err, "not_found")
}

func TestIntegrationReportsTheBranchAndItsOpenPullRequest(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.gh.repo("acme/app")
	r.base, r.ahead = "main", 4

	got, err := w.s.Integration(ctx, "p1")
	if err != nil {
		t.Fatalf("Integration: %v", err)
	}
	if got.Branch != stategit.IntegrationBranch || got.Base != "main" || got.Ahead != 4 || got.PullRequest != nil || got.Repository != "acme/app" {
		t.Errorf("integration = %v", got)
	}
	p := open(9, "abc")
	p.Head.Ref = stategit.IntegrationBranch
	w.pull("acme/app", p)
	r.mu.Lock()
	r.openPull = 9
	r.mu.Unlock()
	if got, err = w.s.Integration(ctx, "p1"); err != nil || got.PullRequest.GetNumber() != 9 {
		t.Fatalf("integration = %v, %v, want pull request 9", got, err)
	}
	if row := w.stored(9); row.State != "open" {
		t.Errorf("stored row = %+v", row)
	}
	_, err = w.s.Integration(ctx, "p2")
	wantCode(t, err, "no_repository")
	_, err = w.s.Integration(ctx, "nope")
	wantCode(t, err, "not_found")
	r.aheadErr = &seam.GitHubError{Status: http.StatusBadGateway, Message: "down"}
	_, err = w.s.Integration(ctx, "p1")
	wantCode(t, err, "unavailable")
}

func TestProposeIntegrationOpensOnePullRequestAndOnlyWhenAhead(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.gh.repo("acme/app")
	r.base = "main"
	_, err := w.s.ProposeIntegration(ctx, who.Identity{UserID: "u1"}, "p1")
	wantCode(t, err, "nothing_to_merge")
	if len(r.opened) != 0 {
		t.Fatal("a pull request with nothing in it was opened")
	}

	r.ahead, r.openAs = 2, seam.Opened{Number: 9}
	w.pull("acme/app", open(9, "abc"))
	got, err := w.s.ProposeIntegration(ctx, who.Identity{UserID: "u1"}, "p1")
	if err != nil {
		t.Fatalf("ProposeIntegration: %v", err)
	}
	if got.PullRequest.GetNumber() != 9 || len(r.opened) != 1 || r.opened[0].Head != stategit.IntegrationBranch || r.opened[0].Base != "main" {
		t.Errorf("integration = %v, opened = %+v", got, r.opened)
	}
	if !slices.Contains(w.h.actions(), "integration.propose") {
		t.Errorf("audits = %v", w.h.actions())
	}
	r.mu.Lock()
	r.openPull = 9
	r.mu.Unlock()
	if got, err = w.s.ProposeIntegration(ctx, who.Identity{UserID: "u1"}, "p1"); err != nil || got.PullRequest.GetNumber() != 9 {
		t.Fatalf("second proposal = %v, %v", got, err)
	}
	if len(r.opened) != 1 {
		t.Errorf("%d pull requests opened, want the open one answered as it is", len(r.opened))
	}
}

func TestCoordinatorMergeMergesOnlyIntoTheIntegrationBranch(t *testing.T) {
	into := func(base string) seam.Pull {
		p := open(7, "abc")
		p.Base.Ref = base
		return p
	}
	cases := []struct {
		name    string
		project string
		setup   func(w *world)
		args    string
		ok      bool
		want    string
	}{
		{"into the integration branch", "p1", func(w *world) { w.pull("acme/app", into(stategit.IntegrationBranch)) }, `{"number":7}`, true, ""},
		{"into the default branch", "p1", func(w *world) { w.pull("acme/app", into("main")) }, `{"repo":"acme/app","number":7}`, false, "only the person merges"},
		{"on another of the project's repositories", "p1", func(w *world) { w.pull("acme/lib", into(stategit.IntegrationBranch)) }, `{"repo":"acme/lib","number":7}`, false, "you merge only into"},
		{"a repository that is not the project's", "p1", func(*world) {}, `{"repo":"other/repo","number":7}`, false, "no such pull request"},
		{"no number", "p1", func(*world) {}, `{}`, false, "no such pull request"},
		{"malformed arguments", "p1", func(*world) {}, `nope`, false, "no such pull request"},
		{"a project without a repository", "p2", func(*world) {}, `{"number":7}`, false, "no repository"},
		{"already merged", "p1", func(w *world) {
			p := into(stategit.IntegrationBranch)
			p.Merged = true
			w.pull("acme/app", p)
		}, `{"number":7}`, false, "#7 is merged"},
		{"a failed check", "p1", func(w *world) {
			w.pull("acme/app", into(stategit.IntegrationBranch))
			w.gh.repo("acme/app").checks = []seam.Check{{Name: "build", State: "failed"}}
		}, `{"number":7}`, false, "a check on #7 failed"},
		{"a conflict", "p1", func(w *world) {
			w.pull("acme/app", into(stategit.IntegrationBranch))
			w.gh.repo("acme/app").mergeErr = &seam.GitHubError{Status: http.StatusMethodNotAllowed, Message: "not mergeable"}
		}, `{"number":7}`, false, "conflicts with"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			c.setup(w)
			got := answer(t, w.s.CoordinatorMerge(context.Background(), c.project, c.args))
			if got["ok"] != c.ok {
				t.Fatalf("answer = %v, want ok %v", got, c.ok)
			}
			if !c.ok {
				if !strings.Contains(got["error"].(string), c.want) {
					t.Errorf("error = %q, want %q in it", got["error"], c.want)
				}
				if len(w.gh.repo("acme/app").merged)+len(w.gh.repo("acme/lib").merged) != 0 {
					t.Error("a refused merge reached GitHub")
				}
				if c.name == "a conflict" && got["conflict"] != true {
					t.Errorf("answer = %v, want conflict", got)
				}
				return
			}
			if got["state"] != "merged" || got["link"] != "[#7](pr:acme/app#7)" {
				t.Errorf("answer = %v", got)
			}
			if row := w.stored(7); row.State != "merged" {
				t.Errorf("stored state = %q", row.State)
			}
			if !slices.Contains(w.h.actions(), "pr.merge") {
				t.Errorf("audits = %v", w.h.actions())
			}
		})
	}
}

func TestLinksKeepsChipsOfTheProjectAndTurnsTheRestIntoPlainLinks(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	text := "see [the fix](pr:Acme/App#7), [lib](pr:acme/lib#2) and [theirs](pr:other/repo#3)"
	want := "see [#7](pr:acme/app#7), [#2](pr:acme/lib#2) and [theirs](https://github.com/other/repo/pull/3)"
	if got := w.s.Links(ctx, "p1", text); got != want {
		t.Errorf("Links = %q\nwant    %q", got, want)
	}
	if got := w.s.Links(ctx, "p2", "[x](pr:acme/app#7)"); got != "[x](https://github.com/acme/app/pull/7)" {
		t.Errorf("a project without the repository keeps a chip: %q", got)
	}
}

func TestNoticeFollowsOnlyThePullRequestsOfTheProject(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	w.s.Notice(ctx, "p1", "chat:p1", "look at https://github.com/acme/app/pull/7 and https://github.com/other/repo/pull/3 and https://evil.example/acme/app/pull/8")
	if n := w.count(`SELECT count(*) FROM pull_requests`); n != 1 {
		t.Fatalf("%d pull requests followed, want 1", n)
	}
	if row := w.stored(7); row.State != "open" || row.ThreadID != "" {
		t.Errorf("stored row = %+v", row)
	}
	if evs := w.h.changed(); len(evs) != 1 || evs[0].stream != "chat:p1" {
		t.Errorf("events = %v, want one on the chat", evs)
	}
}

func TestSeenFollowsWhatAnEventNames(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	w.pull("acme/app", open(8, "def"))
	wait := func(what, sql string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for w.count(sql) == 0 {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	w.s.Seen(ctx, "chat:p1", &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Text: "[#7](pr:acme/app#7)"}}})
	wait("the chat's pull request", `SELECT count(*) FROM pull_request_streams WHERE number = 7 AND stream = 'chat:p1'`)

	out := &pb.Output{Kind: "pr", Url: "https://github.com/acme/app/pull/8"}
	w.s.Seen(ctx, "thread:thr_1", &pb.StreamEvent{Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: out}}})
	wait("the thread's pull request", `SELECT count(*) FROM pull_requests WHERE number = 8 AND thread_id = 'thr_1' AND state = 'open'`)

	w.s.Seen(ctx, "thread:thr_1", &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: "https://github.com/acme/app/pull/7"}}})
	wait("the thread naming the chat's pull request", `SELECT count(*) FROM pull_request_streams WHERE number = 7 AND stream = 'thread:thr_1'`)
	if row := w.stored(7); row.ThreadID != "" {
		t.Errorf("a thread that only named #7 became its owner: %q", row.ThreadID)
	}
}

func TestThreadDiffComesFromTheLastCheckpointWhenNoMachineAnswers(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	_, err := w.s.ThreadDiff(ctx, "nope")
	wantCode(t, err, "not_found")

	got, err := w.s.ThreadDiff(ctx, "thr_1")
	if err != nil {
		t.Fatalf("ThreadDiff: %v", err)
	}
	if got.Source != "none" || got.MachineOnline || len(got.Files) != 0 {
		t.Errorf("diff of a thread that never ran = %v", got)
	}

	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'laptop', 'code', 'key', 'approved')`)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('run_1', 'thr_1', 'm1', 'done', 'claude', '')`)
	w.exec(`INSERT INTO checkpoints (id, thread_id, run_id, machine_id, size, meta) VALUES ('cp_1', 'thr_1', 'run_1', 'm1', 1, '{}')`)
	b := archive(t, entry{"meta.json", `{}`}, entry{"changes.json", changesJSON})
	if _, err := w.blobs.Put("p1", "cp_1", bytes.NewReader(b), 1<<20); err != nil {
		t.Fatalf("store the checkpoint: %v", err)
	}
	w.h.repos["thr_1"], w.h.names["m1"] = "acme/app", "laptop"
	if got, err = w.s.ThreadDiff(ctx, "thr_1"); err != nil {
		t.Fatalf("ThreadDiff: %v", err)
	}
	if got.Source != "saved" || len(got.Files) != 1 || got.Files[0].Path != "a.go" || got.Repo != "acme/app" || got.MachineName != "laptop" || got.MachineOnline || got.AsOfMs == 0 {
		t.Errorf("saved diff = %v", got)
	}

	link := &fakeLink{}
	link.onPush = func(ev *pb.Event) {
		w.s.DiffReport(&computers.Machine{ID: "m1"}, &pb.DiffReport{Id: ev.GetDiffGet().Id, Found: true, Changes: &pb.ChangedFiles{Files: []*pb.ChangedFile{{Path: "live.go"}}}})
	}
	w.online.Add(&computers.Machine{ID: "m1", Conn: link})
	if got, err = w.s.ThreadDiff(ctx, "thr_1"); err != nil {
		t.Fatalf("ThreadDiff: %v", err)
	}
	if got.Source != "live" || len(got.Files) != 1 || got.Files[0].Path != "live.go" || !got.MachineOnline {
		t.Errorf("live diff = %v", got)
	}
}
