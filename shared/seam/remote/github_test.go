package remote

import (
	"strings"
	"testing"

	"example.com/app/shared/seam"
)

func TestEveryRepositoryQuestionReachesGitHubWithItsArguments(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	on := s.client.On("o/r", "tok")
	opened, err := on.Open(ctx, seam.NewPull{Head: "fix", Base: "main", Title: "Fix it", Body: "line\ntwo", Draft: true})
	if err != nil || opened != (seam.Opened{Number: 7, URL: "https://github.com/o/r/pull/7"}) {
		t.Fatalf("Open = %+v, %v", opened, err)
	}
	pull, err := on.Pull(ctx, 12)
	if err != nil || pull.Number != 12 || pull.Title != "Fix" || pull.Additions != 3 || pull.Head != (seam.Branch{Ref: "fix", SHA: "abc"}) {
		t.Fatalf("Pull = %+v, %v", pull, err)
	}
	files, err := on.Files(ctx, 12, 3)
	if err != nil || len(files) != 1 || files[0].Path != "b.go" || files[0].OldPath != "a.go" || files[0].Patch != "@@" {
		t.Fatalf("Files = %+v, %v", files, err)
	}
	checks, err := on.Checks(ctx, "abc")
	if err != nil || len(checks) != 1 || checks[0] != (seam.Check{Name: "ci", State: "failed", Detail: "lint", URL: "u"}) {
		t.Fatalf("Checks = %+v, %v", checks, err)
	}
	if err := on.Merge(ctx, 12, "abc"); err != nil {
		t.Fatal(err)
	}
	if ok, err := on.CanPush(ctx); err != nil || !ok {
		t.Fatalf("CanPush = %v, %v", ok, err)
	}
	if b, err := on.DefaultBranch(ctx); err != nil || b != "main" {
		t.Fatalf("DefaultBranch = %q, %v", b, err)
	}
	if err := on.Branch(ctx, "work"); err != nil {
		t.Fatal(err)
	}
	if n, err := on.Ahead(ctx, "main", "work"); err != nil || n != 4 {
		t.Fatalf("Ahead = %d, %v", n, err)
	}
	if n, err := on.OpenPull(ctx, "work", "main"); err != nil || n != 9 {
		t.Fatalf("OpenPull = %d, %v", n, err)
	}
	body, found, err := on.ReadFile(ctx, "main", "a.bin")
	if err != nil || !found || string(body) != "\x00\x01\xff" {
		t.Fatalf("ReadFile = %q, %v, %v", body, found, err)
	}
	if body, found, err := on.ReadFile(ctx, "main", "missing"); err != nil || found || len(body) != 0 {
		t.Fatalf("ReadFile of a missing file = %q, %v, %v", body, found, err)
	}
	sha, err := on.Commit(ctx, "work", "msg", []seam.FileChange{{Path: ".zeus/a", Body: []byte{0xff, 0}, Base: seam.NoFile}, {Path: ".zeus/b", Delete: true, Base: "b1"}})
	if err != nil || sha != "sha1" {
		t.Fatalf("Commit = %q, %v", sha, err)
	}
	if blob, err := on.Blob(ctx, "b1"); err != nil || string(blob) != "\xff\x00\x01" {
		t.Fatalf("Blob = %q, %v", blob, err)
	}
	list, err := on.ListFiles(ctx, "main", ".state/")
	if err != nil || len(list) != 1 || list[".state/a"] != "blob1" {
		t.Fatalf("ListFiles = %v, %v", list, err)
	}
	if err := on.BranchFrom(ctx, "new", "main"); err != nil {
		t.Fatal(err)
	}
	if err := on.Close(ctx, 12); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		`open fix>main "Fix it" "line\ntwo" draft=true`,
		"pull 12",
		"files 12 page 3",
		"checks abc",
		"merge 12 abc",
		"can_push",
		"default_branch",
		"branch work",
		"ahead main work",
		"open_pull work main",
		"read main a.bin",
		"read main missing",
		`commit work "msg" .zeus/a "\xff\x00" delete=false base=` + seam.NoFile,
		`commit work "msg" .zeus/b "" delete=true base=b1`,
		"blob b1",
		"list main .state/",
		"branch_from new main",
		"close 12",
	}, "\n")
	got := strings.ReplaceAll(s.got(), "[o/r tok] ", "")
	if got != want {
		t.Fatalf("GitHub got:\n%s\nwant:\n%s", got, want)
	}
	if strings.Count(s.got(), "[o/r tok] ") != 18 {
		t.Fatalf("a call went to another repository or token:\n%s", s.got())
	}
}

func TestARepositoryIsReachedWithTheValueBehindTheAskersStandIn(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	tok, _, err := s.client.AppToken(ctx, []string{"o/r"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(tok, "ghs_") {
		t.Fatalf("the token itself crossed: %q", tok)
	}
	if _, err := s.client.On("o/r", tok).DefaultBranch(ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.got(), "[o/r ghs_app_o/r] default_branch") {
		t.Fatalf("GitHub was reached with: %s", s.got())
	}
	// Another computer's stand-in is not this asker's to use: it stays a stand-in.
	other := newSide(t)
	other.from = "host2"
	if _, err := other.client.On("o/r", tok).DefaultBranch(ctx); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(other.got(), "ghs_app_o/r] default_branch") {
		t.Fatalf("another computer used the stand-in: %s", other.got())
	}
}

func TestRepositoryQuestionsWorkWithNoStandsSetUp(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	s.server.Stands = nil
	if b, err := s.client.On("o/r", "plain").DefaultBranch(ctx); err != nil || b != "main" {
		t.Fatalf("DefaultBranch = %q, %v", b, err)
	}
	if !strings.Contains(s.got(), "[o/r plain]") {
		t.Fatalf("the token changed: %s", s.got())
	}
	s.server.Fill("host1", "m1", nil)
}
