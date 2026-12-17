package inbox

import (
	"context"
	"slices"
	"testing"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestHostOnlyLowercasesAndDropsThePort(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, want string }{
		{"plain", "example.com", "example.com"},
		{"upper case", "API.Example.COM", "api.example.com"},
		{"spaces around", "  example.com \n", "example.com"},
		{"with a port", "example.com:443", "example.com"},
		{"ipv4 with a port", "10.0.0.1:8080", "10.0.0.1"},
		{"ipv6 in brackets with a port", "[::1]:443", "::1"},
		{"ipv6 in brackets", "[2001:db8::1]", "2001:db8::1"},
		{"bare ipv6 is kept whole", "2001:db8::1", "2001:db8::1"},
		{"empty port keeps the colon", "example.com:", "example.com:"},
		{"empty", "", ""},
		{"only spaces", "   ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := hostOnly(c.in); got != c.want {
				t.Errorf("hostOnly(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestWorktreeOfFindsTheThreadsFolder(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, cwd, thread, want string }{
		{"the folder itself", "/work/thr_1", "thr_1", "/work/thr_1"},
		{"a folder inside", "/work/thr_1/src/pkg", "thr_1", "/work/thr_1"},
		{"another thread's folder", "/work/thr_2/src", "thr_1", ""},
		{"a name that only starts the same", "/work/thr_10/src", "thr_1", ""},
		{"a name that only ends the same", "/work/xthr_1", "thr_1", ""},
		{"the first match wins", "/a/thr_1/b/thr_1/c", "thr_1", "/a/thr_1"},
		{"no cwd", "", "thr_1", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := worktreeOf(c.cwd, c.thread); got != c.want {
				t.Errorf("worktreeOf(%q, %q) = %q, want %q", c.cwd, c.thread, got, c.want)
			}
		})
	}
}

func TestResolveRefusesADecisionThatIsNotAllowOrDeny(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	for _, decision := range []string{"", "ALLOW", "allowed", "maybe"} {
		err := s.Resolve(context.Background(), who.Identity{UserID: "u1"}, &pb.ApprovalResolve{Id: "ap_1", Decision: decision})
		wantCode(t, err, "bad_request")
	}
}

func TestDefaultBranchesAreAskedOnlyForAPush(t *testing.T) {
	t.Parallel()
	h := newHost()
	h.defaultBranch = "trunk"
	s := newService(h)
	ctx := context.Background()
	if got := s.defaultBranches(ctx, "p1", "npm test"); got != nil {
		t.Errorf("a command that pushes nothing = %v, want none", got)
	}
	if len(h.called("default_branch")) != 0 {
		t.Error("asked for the default branch for a command that pushes nothing")
	}
	if got := s.defaultBranches(ctx, "p1", "git push origin trunk"); !slices.Equal(got, []string{"trunk"}) {
		t.Errorf("a push = %v, want [trunk]", got)
	}
	h.defaultBranch = ""
	if got := s.defaultBranches(ctx, "p1", "git push origin trunk"); got != nil {
		t.Errorf("with no default branch known = %v, want none", got)
	}
}
