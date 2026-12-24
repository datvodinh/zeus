package settings

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func given(paths ...string) *pb.MachineSettings {
	c := &pb.MachineCheckouts{}
	for _, p := range paths {
		c.Checkouts = append(c.Checkouts, &pb.MachineCheckout{Path: p})
	}
	return &pb.MachineSettings{Checkouts: c}
}

// gitIn makes dir a repository, with an origin when one is given.
func gitIn(t *testing.T, dir, origin string) string {
	t.Helper()
	cmds := [][]string{{"init", "-q", dir}}
	if origin != "" {
		cmds = append(cmds, []string{"-C", dir, "remote", "add", "origin", origin})
	}
	for _, c := range cmds {
		if out, err := exec.Command("git", c...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", c, err, out)
		}
	}
	return dir
}

func TestOnlyTheTopOfARepositoryOfYourOwnIsACheckout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("its paths and links are others")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	in := func(p ...string) string { return filepath.Join(append([]string{root}, p...)...) }
	home, state := in("home", "dana"), in("home", "dana", "state")
	t.Setenv("HOME", home)
	gitIn(t, in("home"), "")
	gitIn(t, home, "")
	web := gitIn(t, filepath.Join(home, "web"), "")
	clone := gitIn(t, filepath.Join(state, "work", "repos", "acme", "web"), "")
	tree, out := filepath.Join(home, "tree"), filepath.Join(home, "out")
	for _, d := range []string{filepath.Join(web, "src"), tree, out, filepath.Join(home, "plain")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for p, body := range map[string]string{filepath.Join(home, "file"): "", filepath.Join(tree, ".git"): "gitdir: " + web + "/.git/worktrees/tree"} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{filepath.Join(home, "link"): web, filepath.Join(home, "around"): in("home"), filepath.Join(out, ".git"): filepath.Join(web, ".git")} {
		if err := os.Symlink(to, link); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ path, why string }{
		{web, ""},
		{"web", "whole path"},
		{web + "/../web", "whole path"},
		{web + "/", "whole path"},
		{filepath.Join(home, "gone"), "no such folder"},
		{filepath.Join(home, "file"), "a file"},
		{filepath.Join(home, "plain"), "no git repository"},
		{filepath.Join(web, "src"), "no git repository"},
		{home, "home folder"},
		{in("home"), "home folder"},
		{filepath.Join(home, "link"), "a link"},
		{filepath.Join(home, "around", "dana", "web"), "a link"},
		{tree, "worktree"},
		{out, "leads out"},
		{clone, "daemon keeps"},
		{"/", "home folder"},
	} {
		s := computer(filepath.Join(state, "settings.json"), Local{}, new(int))
		s.Take(t.Context(), given(c.path))
		st, held := s.State(), s.Checkouts()
		why := st.Errors["checkouts:"+c.path]
		if c.why == "" && (why != "" || held["web"] != c.path || st.Applied.Checkouts.Checkouts[0].GetPath() != c.path) {
			t.Errorf("%s: refused with %q, holds %v", c.path, why, held)
		}
		if c.why != "" && (!strings.Contains(why, c.why) || len(held)+len(st.Applied.Checkouts.Checkouts) != 0) {
			t.Errorf("%s: %q, want %q; holds %v", c.path, why, c.why, held)
		}
	}
	if os.Getuid() != 0 {
		s := computer(filepath.Join(state, "settings.json"), Local{}, new(int))
		if err := s.checkout("/usr"); err == nil || !strings.Contains(err.Error(), "another user") {
			t.Errorf("another user's folder: %v", err)
		}
	}
}

func TestACheckoutIsNamedAsAThreadNamesItsRepository(t *testing.T) {
	t.Parallel()
	for origin, want := range map[string]string{
		"https://github.com/Acme/Web.git":               "acme/web",
		"https://x-access-token:s3cret@github.com/a/b/": "a/b",
		"git@github.com:acme/web.git":                   "acme/web",
		"ssh://git@github.com:22/acme/web":              "acme/web",
		"":                                              "mine",
	} {
		if got := repository(gitIn(t, filepath.Join(t.TempDir(), "Mine"), origin)); got != want {
			t.Errorf("%q is %q, want %q", origin, got, want)
		}
	}
}

// Two folders of one repository: the first holds. A flag's checkouts are the only ones, and a folder that goes is no
// longer offered after the next look.
func TestWhichCheckoutsHold(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	one := gitIn(t, filepath.Join(root, "one"), "https://github.com/acme/web")
	two := gitIn(t, filepath.Join(root, "two"), "https://github.com/acme/web")
	file := filepath.Join(t.TempDir(), "settings.json")
	s := computer(file, Local{}, new(int))
	s.Take(t.Context(), given(one, two))
	if h := s.Checkouts(); len(h) != 1 || h["acme/web"] != one || !strings.Contains(s.State().Errors["checkouts:"+two], one) {
		t.Fatalf("holds %v, says %v", h, s.State())
	}
	if h := computer(file, Local{}, new(int)).Checkouts(); h["acme/web"] != one {
		t.Fatalf("after a start: %v", h)
	}
	flags := computer(file, Local{Checkouts: map[string]string{"docs": "/srv/docs"}}, new(int))
	if h := flags.Checkouts(); len(h) != 1 || h["docs"] != "/srv/docs" || len(flags.State().Errors) != 0 {
		t.Fatalf("with a flag: %v, says %v", h, flags.State())
	}
	if err := os.RemoveAll(one); err != nil {
		t.Fatal(err)
	}
	if s.look(); s.Checkouts()["acme/web"] != two {
		t.Fatalf("after the first went: %v", s.Checkouts())
	}
}
