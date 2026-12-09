package github

import (
	"context"
	"reflect"
	"testing"

	"example.com/app/shared/seam"
)

func TestPullReadsOnePullRequest(t *testing.T) {
	t.Parallel()
	h := newHub(t).on("GET /repos/acme/api/pulls/5", 200, `{"number":5,"title":"Fix","html_url":"u","state":"open","draft":true,
		"merged":false,"additions":3,"deletions":1,"changed_files":2,"head":{"ref":"feat","sha":"abc"},"base":{"ref":"main","sha":"def"}}`)
	p, err := h.repo().Pull(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	want := &seam.Pull{
		Number: 5, Title: "Fix", URL: "u", State: "open", Draft: true, Additions: 3, Deletions: 1, ChangedFiles: 2,
		Head: seam.Branch{Ref: "feat", SHA: "abc"}, Base: seam.Branch{Ref: "main", SHA: "def"},
	}
	if !reflect.DeepEqual(p, want) {
		t.Fatalf("got %+v, want %+v", p, want)
	}
	if p.Lifecycle() != "draft" {
		t.Fatalf("lifecycle is %q", p.Lifecycle())
	}
}

func TestPullThatIsNotThereIsAnErrorAndNoPull(t *testing.T) {
	t.Parallel()
	p, err := newHub(t).repo().Pull(context.Background(), 5)
	if p != nil || err == nil {
		t.Fatalf("Pull = %v, %v", p, err)
	}
}

func TestFilesAsksForOnePageOfFiftyFiles(t *testing.T) {
	t.Parallel()
	route := "GET /repos/acme/api/pulls/5/files?per_page=50&page=3"
	h := newHub(t).on(route, 200, `[{"filename":"a.go","previous_filename":"b.go","status":"renamed","additions":1,"deletions":2,"changes":3,"patch":"@@"}]`)
	got, err := h.repo().Files(context.Background(), 5, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []seam.File{{Path: "a.go", OldPath: "b.go", Status: "renamed", Additions: 1, Deletions: 2, Changes: 3, Patch: "@@"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if _, err := h.repo().Files(context.Background(), 6, 1); err == nil {
		t.Fatal("files of a missing pull request gave no error")
	}
}

func TestCheckStateNamesEveryOutcome(t *testing.T) {
	t.Parallel()
	cases := []struct{ status, conclusion, want string }{
		{"queued", "", "running"},
		{"in_progress", "", "running"},
		{"in_progress", "success", "running"},
		{"completed", "success", "passed"},
		{"completed", "neutral", "skipped"},
		{"completed", "skipped", "skipped"},
		{"completed", "stale", "skipped"},
		{"completed", "failure", "failed"},
		{"completed", "cancelled", "failed"},
		{"completed", "timed_out", "failed"},
		{"completed", "action_required", "failed"},
		{"completed", "", "failed"},
	}
	for _, c := range cases {
		if got := checkState(c.status, c.conclusion); got != c.want {
			t.Errorf("checkState(%q, %q) = %q, want %q", c.status, c.conclusion, got, c.want)
		}
	}
}

const (
	runsRoute   = "GET /repos/acme/api/commits/abc/check-runs?per_page=100&filter=latest"
	statusRoute = "GET /repos/acme/api/commits/abc/status?per_page=100"
)

func TestChecksListsCheckRunsThenStatuses(t *testing.T) {
	t.Parallel()
	h := newHub(t).
		on(runsRoute, 200, `{"check_runs":[
			{"name":"build","status":"completed","conclusion":"success","html_url":"u1","output":{"title":"ok"}},
			{"name":"lint","status":"in_progress","html_url":"u2","output":{}}]}`).
		on(statusRoute, 200, `{"statuses":[
			{"context":"ci/a","state":"success","description":"fine","target_url":"s1"},
			{"context":"ci/b","state":"failure","description":"red","target_url":"s2"},
			{"context":"ci/c","state":"error"},
			{"context":"ci/d","state":"pending"}]}`)
	got, err := h.repo().Checks(context.Background(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	want := []seam.Check{
		{Name: "build", State: "passed", Detail: "ok", URL: "u1"},
		{Name: "lint", State: "running", URL: "u2"},
		{Name: "ci/a", State: "passed", Detail: "fine", URL: "s1"},
		{Name: "ci/b", State: "failed", Detail: "red", URL: "s2"},
		{Name: "ci/c", State: "failed"},
		{Name: "ci/d", State: "running"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestChecksOfACommitWithNoneIsEmptyNotNil(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(runsRoute, 200, `{"check_runs":[]}`).on(statusRoute, 200, `{"statuses":[]}`)
	got, err := h.repo().Checks(context.Background(), "abc")
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("Checks = %#v, %v", got, err)
	}
}

func TestChecksFailsWhenEitherListDoes(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(runsRoute, 403, `{"message":"Resource not accessible by integration"}`)
	if got, err := h.repo().Checks(context.Background(), "abc"); err == nil || got != nil {
		t.Fatalf("check runs refused: Checks = %v, %v", got, err)
	}
	h = newHub(t).on(runsRoute, 200, `{"check_runs":[{"name":"build","status":"completed","conclusion":"success"}]}`)
	if got, err := h.repo().Checks(context.Background(), "abc"); err == nil || got != nil {
		t.Fatalf("statuses missing: Checks = %v, %v", got, err)
	}
}

func TestMergeUsesTheFirstWayTheRepositoryAllows(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, repo, want string }{
		{"merge commits allowed", `{"allow_merge_commit":true,"allow_squash_merge":true}`, "merge"},
		{"a token that cannot see the settings merges plainly", `{}`, "merge"},
		{"squash when merge commits are off", `{"allow_merge_commit":false,"allow_squash_merge":true}`, "squash"},
		{"rebase when both are off", `{"allow_merge_commit":false,"allow_squash_merge":false}`, "rebase"},
		{"rebase when squash is unknown", `{"allow_merge_commit":false}`, "rebase"},
	}
	for _, c := range cases {
		h := newHub(t).on("GET /repos/acme/api", 200, c.repo).on("PUT /repos/acme/api/pulls/9/merge", 200, `{"merged":true}`)
		if err := h.repo().Merge(context.Background(), 9, " abc123\n"); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		b := h.last("PUT /repos/acme/api/pulls/9/merge").Body
		if b["merge_method"] != c.want || b["sha"] != "abc123" {
			t.Errorf("%s: sent %v, want method %s on abc123", c.name, b, c.want)
		}
	}
}

func TestMergeRefusals(t *testing.T) {
	t.Parallel()
	h := newHub(t)
	if err := h.repo().Merge(context.Background(), 9, "abc"); err == nil {
		t.Fatal("merged without reading the repository")
	}
	if h.count("PUT /repos/acme/api/pulls/9/merge") != 0 {
		t.Fatal("a merge was asked for")
	}
	h = newHub(t).on("GET /repos/acme/api", 200, `{}`).on("PUT /repos/acme/api/pulls/9/merge", 409, `{"message":"Head branch was modified"}`)
	mustContain(t, h.repo().Merge(context.Background(), 9, "abc"), "Head branch was modified (409)")
}
