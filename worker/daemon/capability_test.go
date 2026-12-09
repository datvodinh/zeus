package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func commandsFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "commands.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestACommandsFileIsReadAsItDeclaresItsCommands(t *testing.T) {
	t.Setenv("CAPABILITY_TEST_TOKEN", "s3cret")
	cmds, err := LoadCommands(commandsFile(t, `{"commands":[
		{"name":"failed_orders","description":"Orders that failed","args":[{"name":"hours","type":"int","min":1,"max":48},{"name":"shop","type":"string","enum":["a","b"],"optional":true}],
		 "run":["/usr/bin/orders","--hours","{{hours}}","--shop={{shop}}"],"secrets":["CAPABILITY_TEST_TOKEN"],"timeout_s":5,"max_rows":20,"write":true},
		{"name":"uptime","run":["uptime"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 2 || cmds[0].Name != "failed_orders" || cmds[0].TimeoutS != 5 || cmds[0].maxRows() != 20 || cmds[1].maxRows() != 100 {
		t.Fatalf("read %+v", cmds)
	}
	spec := cmds[0].spec()
	if !spec.Write || len(spec.Args) != 2 || spec.Args[0].Max != 48 || !spec.Args[1].Optional || spec.Argv[3] != "--shop={{shop}}" || spec.Secrets[0] != "CAPABILITY_TEST_TOKEN" {
		t.Fatalf("spec %v", spec)
	}
	if spec.Returns != "rows, max 20" || cmds[1].spec().Returns != "rows, max 100" {
		t.Fatalf("what a command with no word for it returns: %q, %q", spec.Returns, cmds[1].spec().Returns)
	}
	if got := (Command{Name: "x", Returns: "one number"}).spec().Returns; got != "one number" {
		t.Fatalf("a command's own word for what it returns became %q", got)
	}
}

func TestACommandsFileIsRefused(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, body, want string }{
		{"empty", ``, "EOF"},
		{"not JSON", `commands: []`, "invalid character"},
		{"cut short", `{"commands":[{"name":"uptime","run":["upt`, "EOF"},
		{"a list where the object goes", `[{"name":"uptime","run":["uptime"]}]`, "cannot unmarshal"},
		{"a field no command has", `{"commands":[{"name":"uptime","run":["uptime"],"shell":true}]}`, "unknown field"},
		{"a top-level field that is not commands", `{"commands":[],"version":2}`, "unknown field"},
		{"a name with capitals", `{"commands":[{"name":"Uptime","run":["uptime"]}]}`, "lower case"},
		{"nothing to run", `{"commands":[{"name":"uptime"}]}`, "nothing to run"},
		{"an argument of a type that is not one", `{"commands":[{"name":"a","args":[{"name":"n","type":"float"}],"run":["a"]}]}`, "int or string"},
		{"a free string argument", `{"commands":[{"name":"a","args":[{"name":"q","type":"string"}],"run":["a","{{q}}"]}]}`, "pattern or an enum"},
		{"a pattern that does not compile", `{"commands":[{"name":"a","args":[{"name":"q","type":"string","pattern":"("}],"run":["a"]}]}`, "pattern"},
		{"a placeholder that is not an argument", `{"commands":[{"name":"a","run":["a","{{q}}"]}]}`, "not an argument"},
		{"an argument declared twice", `{"commands":[{"name":"a","args":[{"name":"n","type":"int"},{"name":"n","type":"int"}],"run":["a"]}]}`, "repeated"},
		{"a command declared twice", `{"commands":[{"name":"a","run":["a"]},{"name":"a","run":["b"]}]}`, "declared twice"},
		{"a secret the daemon was not given", `{"commands":[{"name":"a","run":["a"],"secrets":["CAPABILITY_TEST_UNSET_VARIABLE"]}]}`, "CAPABILITY_TEST_UNSET_VARIABLE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			path := commandsFile(t, c.body)
			cmds, err := LoadCommands(path)
			if err == nil || cmds != nil {
				t.Fatalf("read as %+v", cmds)
			}
			if !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), path) {
				t.Fatalf("err %q, want one that names the file and says %q", err, c.want)
			}
		})
	}
	if _, err := LoadCommands(filepath.Join(t.TempDir(), "none.json")); !os.IsNotExist(err) {
		t.Fatalf("a missing file: %v", err)
	}
}

func TestACommandsFileWithNoCommandsIsRead(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`{}`, `{"commands":[]}`, `{"commands":null}`} {
		if cmds, err := LoadCommands(commandsFile(t, body)); err != nil || len(cmds) != 0 {
			t.Fatalf("%s: %v, %v", body, cmds, err)
		}
	}
}

func TestACallIsRefusedBeforeAnythingRuns(t *testing.T) {
	t.Parallel()
	marker := filepath.Join(t.TempDir(), "ran")
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{{
		Name: "touch", Run: []string{"touch", marker, "{{n}}", "{{kind}}"},
		Args: []Arg{{Name: "n", Type: "int", Min: 1, Max: 9}, {Name: "kind", Type: "string", Enum: []string{"a", "b"}, Optional: true}},
	}}}}
	cases := []struct {
		name string
		run  *pb.CapabilityRun
		want string
	}{
		{"a command this node does not have", &pb.CapabilityRun{Command: "rm"}, "no command rm"},
		{"no command", &pb.CapabilityRun{}, "no command"},
		{"an argument that is missing", &pb.CapabilityRun{Command: "touch"}, "needs n"},
		{"an argument the command does not have", &pb.CapabilityRun{Command: "touch", Args: map[string]string{"n": "1", "path": "/etc"}}, "no argument path"},
		{"a number out of range", &pb.CapabilityRun{Command: "touch", Args: map[string]string{"n": "10"}}, "from 1 to 9"},
		{"a number that is not one", &pb.CapabilityRun{Command: "touch", Args: map[string]string{"n": "1; rm -rf /"}}, "whole number"},
		{"a value outside the enum", &pb.CapabilityRun{Command: "touch", Args: map[string]string{"n": "1", "kind": "c"}}, "one of a, b"},
	}
	for _, c := range cases {
		res := d.runCommand(t.Context(), c.run)
		if res.Exit != -1 || !strings.Contains(res.Error, c.want) || len(res.Rows) != 0 {
			t.Errorf("%s: exit %d, error %q, rows %v", c.name, res.Exit, res.Error, res.Rows)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused call ran the program")
	}
}

func TestAProgramThatIsNotThereAnswersWithAnError(t *testing.T) {
	t.Parallel()
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{{Name: "gone", Run: []string{filepath.Join(t.TempDir(), "no-such-program")}}}}}
	res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "gone"})
	if res.Exit != -1 || res.Error == "" {
		t.Fatalf("exit %d, error %q", res.Exit, res.Error)
	}
}

func TestTheLastLineOfWhatAProgramSaid(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"", ""},
		{"one", "one"},
		{"first\nsecond\n", "second"},
		{"\n\nfirst\n  last  \n\n ", "  last"},
		{"a\r\nb\r\n", "b"},
	} {
		if got := lastLine(c[0]); got != c[1] {
			t.Errorf("%q: %q, want %q", c[0], got, c[1])
		}
	}
}

func TestWhatAProgramPrintsToStderrIsKeptOnlyUpToTheCap(t *testing.T) {
	t.Parallel()
	c := capped{max: 10}
	for _, p := range []string{"0123", "4567", "89abcdef", "more"} {
		if n, err := c.Write([]byte(p)); n != len(p) || err != nil {
			t.Fatalf("a write past the cap was reported short: %d, %v", n, err)
		}
	}
	if c.String() != "0123456789" {
		t.Fatalf("kept %q", c.String())
	}
}
