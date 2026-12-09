//go:build integration

package forge

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// world is a forge on a real database: project p1 owns acme/app and also works in acme/lib.
type world struct {
	t      *testing.T
	s      *Service
	h      *fakeHost
	gh     *fakeGitHub
	q      *store.Queries
	pool   *pgxpool.Pool
	online *computers.Online
	blobs  *blob.Store
}

func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open blobs: %v", err)
	}
	w := &world{
		t: t, pool: pool, q: store.New(pool), gh: newGitHub(true), online: computers.NewOnline(), blobs: blobs,
		h: &fakeHost{repos: map[string]string{}, names: map[string]string{}},
	}
	w.s = New(w.q, w.gh, fakeLeases{}, nil, w.online, blobs, quiet(), w.h)
	w.exec(`INSERT INTO projects (id, name, repository, repos) VALUES ('p1', 'Shop', 'acme/app', '{Acme/Lib.git}'), ('p2', 'Bare', '', '{}')`)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('thr_1', 'p1', 'Ship it', '', 'working')`)
	return w
}

func (w *world) exec(sql string) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql); err != nil {
		w.t.Fatalf("exec %s: %v", sql, err)
	}
}

// pull puts a pull request on the fake GitHub.
func (w *world) pull(repo string, p seam.Pull) {
	r := w.gh.repo(repo)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pulls[p.Number] = &p
}

// stored is the pull request's row, or fails when there is none.
func (w *world) stored(number int32) store.PullRequest {
	w.t.Helper()
	const repo = "acme/app"
	row, err := w.q.GetPullRequest(context.Background(), store.GetPullRequestParams{ProjectID: "p1", Repo: repo, Number: number})
	if err != nil {
		w.t.Fatalf("pull request %s#%d is not stored: %v", repo, number, err)
	}
	return row
}

func (w *world) count(sql string) int {
	w.t.Helper()
	var n int
	if err := w.pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		w.t.Fatalf("count %s: %v", sql, err)
	}
	return n
}

func open(n int, head string) seam.Pull {
	return seam.Pull{
		Number: n, Title: "Add checkout", URL: "https://github.com/acme/app/pull/7", State: "open", Additions: 10, Deletions: 2, ChangedFiles: 3,
		Head: seam.Branch{Ref: "feature", SHA: head}, Base: seam.Branch{Ref: "main", SHA: "base"},
	}
}

func TestGetStoresWhatGitHubSaysAndFollowsThePullRequest(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	w.gh.repo("acme/app").checks = []seam.Check{{Name: "build", State: "passed"}}

	got, err := w.s.Get(ctx, &pb.PrGet{Project: "p1", Repo: "Acme/App.git", Number: 7})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.State != "open" || got.Checks != "passed" || got.HeadSha != "abc" || got.Base != "main" || got.Files != 3 || got.Project != "p1" || got.Repo != "acme/app" {
		t.Errorf("pull request = %v", got)
	}
	if got.CheckedMs == 0 {
		t.Error("a pull request just read carries no time it was checked")
	}
	row := w.stored(7)
	if row.State != "open" || !row.CheckedAt.Valid || !strings.Contains(string(row.Body), "abc") {
		t.Errorf("stored row = %+v, body %s", row, row.Body)
	}
}

func TestGetRefusesAPullRequestThatIsNotTheProjects(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("other/repo", open(7, "abc"))
	cases := []struct {
		name string
		ask  *pb.PrGet
	}{
		{"another repository", &pb.PrGet{Project: "p1", Repo: "other/repo", Number: 7}},
		{"not a repository name", &pb.PrGet{Project: "p1", Repo: "acme", Number: 7}},
		{"number zero", &pb.PrGet{Project: "p1", Repo: "acme/app", Number: 0}},
		{"a negative number", &pb.PrGet{Project: "p1", Repo: "acme/app", Number: -1}},
		{"a project without repositories", &pb.PrGet{Project: "p2", Repo: "acme/app", Number: 7}},
		{"an unknown project", &pb.PrGet{Project: "nope", Repo: "acme/app", Number: 7}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := w.s.Get(ctx, c.ask)
			wantCode(t, err, "not_found")
		})
	}
	if n := w.count(`SELECT count(*) FROM pull_requests`); n != 0 {
		t.Errorf("%d pull requests stored by refused questions", n)
	}
}

func TestGetOfAPullRequestGitHubDoesNotHaveIsNotFound(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.Get(context.Background(), &pb.PrGet{Project: "p1", Repo: "acme/app", Number: 99})
	wantCode(t, err, "not_found")
}

func TestGetWhenGitHubIsDownIsUnavailableAndKeepsTheStoredState(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	if _, err := w.s.Get(ctx, &pb.PrGet{Project: "p1", Repo: "acme/app", Number: 7}); err != nil {
		t.Fatalf("Get: %v", err)
	}
	w.gh.repo("acme/app").pullErr = &seam.GitHubError{Status: http.StatusBadGateway, Message: "bad gateway"}
	_, err := w.s.Get(ctx, &pb.PrGet{Project: "p1", Repo: "acme/app", Number: 7})
	wantCode(t, err, "unavailable")
	if row := w.stored(7); row.State != "open" {
		t.Errorf("stored state = %q after an outage, want open", row.State)
	}
}

func TestRefreshTellsTheStreamsOnlyWhenThePullRequestChanged(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	k := key{"p1", "acme/app", 7}
	w.s.track(ctx, k, "", "chat:p1", "thread:thr_1")
	if got := len(w.h.changed()); got != 2 {
		t.Fatalf("%d streams told about a new pull request, want 2", got)
	}
	if _, err := w.s.refresh(ctx, k); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if got := len(w.h.changed()); got != 2 {
		t.Errorf("an unchanged pull request was announced again: %d events", got)
	}
	r := w.gh.repo("acme/app")
	r.mu.Lock()
	r.pulls[7].Merged, r.pulls[7].State = true, "closed"
	r.mu.Unlock()
	out, err := w.s.refresh(ctx, k)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if out.State != "merged" {
		t.Errorf("state = %q, want merged", out.State)
	}
	evs := w.h.changed()
	if len(evs) != 4 {
		t.Fatalf("%d events after a merge, want 4", len(evs))
	}
	var streams []string
	for _, e := range evs[2:] {
		streams = append(streams, e.stream)
		if e.ev.GetPullRequestChanged().PullRequest.State != "merged" || e.ev.Id != "pr:acme/app#7" {
			t.Errorf("event = %v", e.ev)
		}
	}
	slices.Sort(streams)
	if !slices.Equal(streams, []string{"chat:p1", "thread:thr_1"}) {
		t.Errorf("streams told = %v", streams)
	}
}

func TestTrackKeepsTheThreadThatOpenedAPullRequest(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	k := key{"p1", "acme/app", 7}
	w.s.track(ctx, k, "", "chat:p1")
	if row := w.stored(7); row.ThreadID != "" {
		t.Fatalf("thread = %q before any thread claimed it", row.ThreadID)
	}
	w.s.track(ctx, k, "thr_1", "thread:thr_1")
	if row := w.stored(7); row.ThreadID != "thr_1" {
		t.Errorf("thread = %q, want thr_1", row.ThreadID)
	}
	got, err := w.s.refresh(ctx, k)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if got.Thread != "thr_1" || got.ThreadTitle != "Ship it" {
		t.Errorf("view names thread %q %q", got.Thread, got.ThreadTitle)
	}
	if n := w.count(`SELECT count(*) FROM pull_request_streams WHERE number = 7`); n != 2 {
		t.Errorf("%d streams follow the pull request, want 2", n)
	}
}

func TestTrackTellsALateStreamTheStateAlreadyKnown(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	k := key{"p1", "acme/app", 7}
	w.s.track(ctx, k, "", "chat:p1")
	asks := w.gh.repo("acme/app").pullAsks
	w.s.track(ctx, k, "", "thread:thr_1")
	if got := w.gh.repo("acme/app").pullAsks; got != asks {
		t.Errorf("GitHub was asked again for a known pull request: %d -> %d", asks, got)
	}
	evs := w.h.changed()
	if len(evs) != 2 || evs[1].stream != "thread:thr_1" {
		t.Fatalf("events = %v", evs)
	}
	w.s.track(ctx, k, "", "thread:thr_1")
	if got := len(w.h.changed()); got != 2 {
		t.Errorf("a stream that already follows it was told again: %d events", got)
	}
}

func TestMergeRefusals(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(w *world)
		ask    *pb.PrMerge
		code   string
		reason string
	}{
		{"not one of the project's", func(*world) {}, &pb.PrMerge{Project: "p1", Repo: "other/repo", Number: 7}, "not_found", ""},
		{"production without a passkey", func(w *world) { w.exec(`UPDATE projects SET env = 'prod' WHERE id = 'p1'`) }, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "forbidden", "passkey"},
		{"already merged", func(w *world) {
			p := open(7, "abc")
			p.Merged, p.State = true, "closed"
			w.pull("acme/app", p)
		}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "not_open"},
		{"a draft", func(w *world) {
			p := open(7, "abc")
			p.Draft = true
			w.pull("acme/app", p)
		}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "not_open"},
		{"the head moved", func(*world) {}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7, HeadSha: "old"}, "conflict", "head_moved"},
		{"a failed check", func(w *world) { w.gh.repo("acme/app").checks = []seam.Check{{Name: "build", State: "failed"}} }, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "checks_failed"},
		{"a running check", func(w *world) { w.gh.repo("acme/app").checks = []seam.Check{{Name: "build", State: "running"}} }, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "checks_running"},
		{"GitHub says the head moved", func(w *world) {
			w.gh.repo("acme/app").mergeErr = &seam.GitHubError{Status: http.StatusConflict, Message: "sha mismatch"}
		}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "head_moved"},
		{"GitHub blocks the merge", func(w *world) {
			w.gh.repo("acme/app").mergeErr = &seam.GitHubError{Status: http.StatusMethodNotAllowed, Message: "review required"}
		}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "blocked"},
		{"GitHub is down", func(w *world) {
			w.gh.repo("acme/app").mergeErr = &seam.GitHubError{Status: http.StatusBadGateway, Message: "bad gateway"}
		}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "unavailable", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.pull("acme/app", open(7, "abc"))
			c.setup(w)
			_, err := w.s.Merge(context.Background(), who.Identity{UserID: "u1"}, c.ask)
			if we := wireErr(t, err, c.code); we.Reason != c.reason {
				t.Errorf("reason = %q, want %q", we.Reason, c.reason)
			}
			if got := w.gh.repo("acme/app").merged; len(got) != 0 {
				t.Errorf("a refused merge reached GitHub: %v", got)
			}
			if slices.Contains(w.h.actions(), "pr.merge") {
				t.Error("a refused merge was audited as a merge")
			}
		})
	}
}

func TestMergeMergesTheHeadTheAppSawAndStoresTheResult(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`UPDATE projects SET env = 'prod' WHERE id = 'p1'`)
	w.h.steppedUp = true
	w.pull("acme/app", open(7, "abc"))
	w.s.track(ctx, key{"p1", "acme/app", 7}, "", "chat:p1")

	got, err := w.s.Merge(ctx, who.Identity{UserID: "u1"}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7, HeadSha: "abc"})
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if got.State != "merged" {
		t.Errorf("state = %q, want merged", got.State)
	}
	if m := w.gh.repo("acme/app").merged; !slices.Equal(m, []string{"abc"}) {
		t.Errorf("merged heads = %v, want [abc]", m)
	}
	if row := w.stored(7); row.State != "merged" {
		t.Errorf("stored state = %q", row.State)
	}
	if !slices.Contains(w.h.actions(), "pr.merge") {
		t.Errorf("audits = %v, want pr.merge", w.h.actions())
	}
	evs := w.h.changed()
	if last := evs[len(evs)-1]; last.stream != "chat:p1" || last.ev.GetPullRequestChanged().PullRequest.State != "merged" {
		t.Errorf("the chat was not told of the merge: %v", last.ev)
	}
}

func TestMergeBlockedByGitHubIsAudited(t *testing.T) {
	w := newWorld(t)
	w.pull("acme/app", open(7, "abc"))
	w.gh.repo("acme/app").mergeErr = &seam.GitHubError{Status: http.StatusForbidden, Message: "protected branch"}
	_, err := w.s.Merge(context.Background(), who.Identity{UserID: "u1"}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7})
	if we := wireErr(t, err, "conflict"); !strings.Contains(we.Message, "protected branch") {
		t.Errorf("message = %q, want GitHub's reason", we.Message)
	}
	if !slices.Contains(w.h.actions(), "pr.merge_refused") {
		t.Errorf("audits = %v, want pr.merge_refused", w.h.actions())
	}
}

func TestFilesAndChecksAreReadForTheProjectsPullRequestsOnly(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	r := w.gh.repo("acme/app")
	r.files = map[int][]seam.File{7: {{Path: "a.go", Status: "modified", Additions: 1, Patch: "@@ -1 +1 @@\n-a\n+b"}}}
	r.checks = []seam.Check{{Name: "lint", State: "passed"}, {Name: "build", State: "failed"}}

	fs, err := w.s.Files(ctx, &pb.PrFiles{Project: "p1", Repo: "acme/app", Number: 7})
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if len(fs.Files) != 1 || fs.Files[0].Path != "a.go" {
		t.Errorf("files = %v", fs.Files)
	}
	if !slices.Equal(r.pages, []int{1}) {
		t.Errorf("pages asked = %v, want [1] for page 0", r.pages)
	}
	cs, err := w.s.Checks(ctx, &pb.PrChecks{Project: "p1", Repo: "acme/app", Number: 7})
	if err != nil {
		t.Fatalf("Checks: %v", err)
	}
	if len(cs.Checks) != 2 || cs.Checks[0].Name != "build" {
		t.Errorf("checks = %v, want the failed one first", cs.Checks)
	}
	_, err = w.s.Files(ctx, &pb.PrFiles{Project: "p1", Repo: "other/repo", Number: 7})
	wantCode(t, err, "not_found")
	_, err = w.s.Checks(ctx, &pb.PrChecks{Project: "p2", Repo: "acme/app", Number: 7})
	wantCode(t, err, "not_found")
}

func TestChecksTheAppMayNotReadAreReportedAsDenied(t *testing.T) {
	w := newWorld(t)
	w.pull("acme/app", open(7, "abc"))
	w.gh.repo("acme/app").checksErr = &seam.GitHubError{Status: http.StatusForbidden, Message: "Resource not accessible"}
	cs, err := w.s.Checks(context.Background(), &pb.PrChecks{Project: "p1", Repo: "acme/app", Number: 7})
	if err != nil {
		t.Fatalf("Checks: %v", err)
	}
	if !cs.Denied || len(cs.Checks) != 0 {
		t.Errorf("checks = %v, want denied", cs)
	}
}

func TestPollRefreshesAPullRequestThatCanStillChange(t *testing.T) {
	w := newWorld(t)
	w.pull("acme/app", open(7, "abc"))
	k := key{"p1", "acme/app", 7}
	w.s.track(context.Background(), k, "", "chat:p1")
	r := w.gh.repo("acme/app")
	r.mu.Lock()
	r.pulls[7].Merged, r.pulls[7].State = true, "closed"
	r.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.s.Poll(ctx, 20*time.Millisecond, time.Millisecond)
	}()
	deadline := time.Now().Add(10 * time.Second)
	for w.stored(7).State != "merged" {
		if time.Now().After(deadline) {
			t.Fatal("the poll never stored the merge")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	evs := w.h.changed()
	if last := evs[len(evs)-1]; last.ev.GetPullRequestChanged().PullRequest.State != "merged" {
		t.Errorf("last event = %v, want the merge", last.ev)
	}
}
