//go:build integration

package forge

import (
	"context"
	"net/http"
	"slices"
	"testing"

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

func open(n int) seam.Pull {
	return seam.Pull{
		Number: n, Title: "Add checkout", URL: "https://github.com/acme/app/pull/7", State: "open", Additions: 10, Deletions: 2, ChangedFiles: 3,
		Head: seam.Branch{Ref: "feature", SHA: "abc"}, Base: seam.Branch{Ref: "main", SHA: "base"},
	}
}

func TestGetRefusesAPullRequestThatIsNotTheProjects(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("other/repo", open(7))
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

func TestMergeRefusals(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(w *world)
		ask    *pb.PrMerge
		code   string
		reason string
	}{
		{"not one of the project's", func(*world) {}, &pb.PrMerge{Project: "p1", Repo: "other/repo", Number: 7}, "not_found", ""},
		{"already merged", func(w *world) {
			p := open(7)
			p.Merged, p.State = true, "closed"
			w.pull("acme/app", p)
		}, &pb.PrMerge{Project: "p1", Repo: "acme/app", Number: 7}, "conflict", "not_open"},
		{"a draft", func(w *world) {
			p := open(7)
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
			w.pull("acme/app", open(7))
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

func TestFilesAndChecksAreReadForTheProjectsPullRequestsOnly(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7))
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
