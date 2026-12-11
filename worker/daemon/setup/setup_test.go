package setup

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func is(on, known bool) func() (bool, bool) { return func() (bool, bool) { return on, known } }

func keys(items []*pb.SetupItem) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Key)
	}
	return out
}

func TestSetupListsWhatIsMissing(t *testing.T) {
	t.Parallel()
	done := Env{OS: "linux", Service: "systemd", User: "deploy", Linger: is(true, true), Harnesses: []string{"claude-code"}}
	cases := []struct {
		name string
		edit func(e *Env)
		want []string
	}{
		{"all set", func(*Env) {}, nil},
		{"no service", func(e *Env) { e.Service = "" }, []string{"service"}},
		{"linger off", func(e *Env) { e.Linger = is(false, true) }, []string{"linger"}},
		{"linger unknown", func(e *Env) { e.Linger = is(false, false) }, nil},
		{"no harness CLI", func(e *Env) { e.Harnesses = nil }, []string{"harness"}},
		{"a Mac without automatic login", func(e *Env) { e.OS, e.Service, e.AutoLogin = "darwin", "launchd", is(false, true) }, []string{"autologin"}},
		{"a Mac with automatic login", func(e *Env) { e.OS, e.Service, e.AutoLogin = "darwin", "launchd", is(true, true) }, nil},
		{"Windows that cannot tell", func(e *Env) { e.OS, e.Service, e.AutoLogin = "windows", "task", is(false, false) }, nil},
		{"a Mac never asked about linger", func(e *Env) { e.OS, e.AutoLogin, e.Linger = "darwin", is(true, true), is(false, true) }, nil},
		{"everything", func(e *Env) { e.Service, e.Linger, e.Harnesses = "", is(false, true), nil }, []string{"service", "linger", "harness"}},
	}
	for _, c := range cases {
		e := done
		c.edit(&e)
		if got := keys(List(e)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEachItemSaysWhatToDo(t *testing.T) {
	t.Parallel()
	items := List(Env{OS: "linux", User: "deploy", Linger: is(false, true), InstallURL: "https://b.example.com/"})
	want := map[string][2]string{
		"service": {"It won't come back after a reboot", "curl -fsSL https://b.example.com/v1/install.sh | sh -s -- --service"},
		"linger":  {"It stops when you log out", "sudo loginctl enable-linger deploy"},
		"harness": {"It can't run a coordinator yet", ""},
	}
	for _, it := range items {
		w, ok := want[it.Key]
		if !ok || it.Title != w[0] || it.Command != w[1] || it.Text == "" {
			t.Errorf("%s: %q %q %q", it.Key, it.Title, it.Text, it.Command)
		}
	}
	if !strings.Contains(items[2].Text, "for the account deploy") {
		t.Errorf("harness text %q", items[2].Text)
	}
	if c := ServiceCommand("windows", "https://b.example.com"); c != "$env:INSTALL_SERVICE_ONLY=1; irm https://b.example.com/v1/install.ps1 | iex" {
		t.Errorf("windows command %q", c)
	}
	if c := ServiceCommand("darwin", ""); c != "" {
		t.Errorf("a command without the broker's address: %q", c)
	}
}

// The install script ends with the list as the prototype draws it; nothing at all when it is empty.
func TestPrintEndsTheInstallScript(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	Print(&b, nil)
	if b.String() != "" {
		t.Fatalf("an empty list printed %q", b.String())
	}
	Print(&b, List(Env{OS: "linux", Service: "systemd", User: "deploy", Linger: is(false, true)}))
	want := `
Finish setup:
  - It stops when you log out. Run this once on this computer; it
    needs sudo:
      sudo loginctl enable-linger deploy
  - It can't run a coordinator yet. Install Claude Code, Codex or
    another harness CLI for the account deploy.
`
	if b.String() != want {
		t.Fatalf("printed:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestLingerIsTheFileLogindKeeps(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	booted, dir := filepath.Join(root, "run"), filepath.Join(root, "linger")
	if on, known := linger(booted, dir, "deploy"); on || known {
		t.Fatal("without systemd linger was told")
	}
	for _, d := range []string{booted, dir} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if on, known := linger(booted, dir, "deploy"); on || !known {
		t.Fatalf("off: %v %v", on, known)
	}
	if err := os.WriteFile(filepath.Join(dir, "deploy"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if on, known := linger(booted, dir, "deploy"); !on || !known {
		t.Fatalf("on: %v %v", on, known)
	}
}
