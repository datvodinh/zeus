package remote

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/seam"
)

func codeOf(err error) string {
	if we, ok := errors.AsType[*wire.Error](err); ok {
		return we.Code
	}
	return ""
}

// permits notes each permit given out.
type permits struct{ issued []string }

func (p *permits) Issue(machine, repo string, refs []string) string {
	p.issued = append(p.issued, machine+" "+repo+" "+strings.Join(refs, ","))
	return "permit-" + machine
}

// A project's computer commits only its project's state: one file outside .zeus/ refuses the whole commit before
// GitHub sees it.
func TestACommitOutsideTheStateFolderIsRefused(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	on := s.client.On("o/r", "tok")
	for _, p := range []string{"src/main.go", ".zeus", ".zeus/../src/a.go", "./.zeus/a", ".zeusx/a", "/.zeus/a", ".zeus//a"} {
		changes := []seam.FileChange{{Path: ".zeus/ok.md", Base: seam.NoFile}, {Path: p, Base: seam.NoFile}}
		if _, err := on.Commit(ctx, "zeus/integration", "msg", changes); codeOf(err) != "forbidden" {
			t.Fatalf("a commit with %q: %v, want forbidden", p, err)
		}
	}
	if strings.Contains(s.control.got(), "commit") {
		t.Fatalf("GitHub was asked: %s", s.control.got())
	}
}

// The broker writes a repository only for the computer Writes lets: every call that changes it asks first, and
// none that only reads does.
func TestRepositoryWritesAskWhetherTheComputerMay(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	var asked []string
	s.server.Writes = func(_ context.Context, host, repo string) error {
		asked = append(asked, host+" "+repo)
		return wire.Errf("forbidden", "%s belongs to another computer's project", repo)
	}
	on := s.client.On("O/R", "tok")
	writes := map[string]error{}
	_, writes["open"] = on.Open(ctx, seam.NewPull{Head: "a", Base: "b", Title: "t"})
	writes["merge"] = on.Merge(ctx, 1, "abc")
	writes["branch"] = on.Branch(ctx, "x")
	_, writes["commit"] = on.Commit(ctx, "zeus/integration", "m", []seam.FileChange{{Path: ".zeus/a", Base: seam.NoFile}})
	writes["branch_from"] = on.BranchFrom(ctx, "x", "main")
	writes["close"] = on.Close(ctx, 1)
	for name, err := range writes {
		if codeOf(err) != "forbidden" {
			t.Errorf("%s: %v, want forbidden", name, err)
		}
	}
	if len(asked) != len(writes) || slices.ContainsFunc(asked, func(a string) bool { return a != "host1 o/r" }) {
		t.Fatalf("asked %v", asked)
	}
	if strings.Contains(s.control.got(), "[O/R") {
		t.Fatalf("GitHub was written: %s", s.control.got())
	}
	if _, err := on.Pull(ctx, 1); err != nil {
		t.Fatalf("a read was refused: %v", err)
	}
	if _, _, err := on.ReadFile(ctx, "main", "a"); err != nil {
		t.Fatalf("a read was refused: %v", err)
	}
	if len(asked) != len(writes) {
		t.Fatalf("a read asked whether the computer may write: %v", asked)
	}
}

// A permit to push is a stand-in for the computer the question is for, given only by a computer that may write the
// repository, and only for branches.
func TestAPushPermitIsGivenToAComputerForBranchesOnly(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	p := &permits{}
	s.server.Permits = p
	v, err := s.client.PushPermit(ctx, "m1", "Acme/Web", []string{"refs/heads/thread/t1"})
	if err != nil || v != "stand(host1,m1,permit-m1)" || len(p.issued) != 1 || p.issued[0] != "m1 acme/web refs/heads/thread/t1" {
		t.Fatalf("PushPermit = %q, %v, issued %v", v, err, p.issued)
	}
	for name, refs := range map[string][]string{"none": nil, "a tag": {"refs/tags/v1"}, "a short name": {"main"}, "a dotted path": {"refs/heads/../tags/v1"}} {
		if _, err := s.client.PushPermit(ctx, "m1", "acme/web", refs); codeOf(err) != "bad_request" {
			t.Errorf("%s: %v, want bad_request", name, err)
		}
	}
	if _, err := s.client.PushPermit(ctx, "", "acme/web", []string{"refs/heads/thread/t1"}); codeOf(err) != "forbidden" {
		t.Errorf("a permit for no computer: %v", err)
	}
	s.server.Writes = func(context.Context, string, string) error { return wire.Errf("forbidden", "not this computer's") }
	if _, err := s.client.PushPermit(ctx, "m1", "acme/web", []string{"refs/heads/thread/t1"}); codeOf(err) != "forbidden" {
		t.Errorf("from a computer that may not write: %v", err)
	}
	s.server.Permits = nil
	if _, err := s.client.PushPermit(ctx, "m1", "acme/web", []string{"refs/heads/thread/t1"}); codeOf(err) != "unavailable" {
		t.Errorf("with no gate: %v", err)
	}
	if len(p.issued) != 1 {
		t.Fatalf("a refused permit was issued: %v", p.issued)
	}
}
