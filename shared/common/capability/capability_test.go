package capability

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func orders() *pb.CapabilityCommand {
	return &pb.CapabilityCommand{
		Name: "failed_orders",
		Argv: []string{"psql", "-c", "select {{hours}} from {{env}}", "--tag={{tag}}"},
		Args: []*pb.CapabilityArg{
			{Name: "hours", Type: "int", Min: 1, Max: 48},
			{Name: "env", Type: "string", Enum: []string{"prod", "staging"}},
			{Name: "tag", Type: "string", Pattern: "[a-z]+", Optional: true},
		},
	}
}

func TestCheckAcceptsAWellFormedCommand(t *testing.T) {
	t.Parallel()
	if err := Check(orders()); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRefusesMalformedCommands(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		edit func(c *pb.CapabilityCommand)
		want string
	}{
		{"empty name", func(c *pb.CapabilityCommand) { c.Name = "" }, "command name"},
		{"upper case name", func(c *pb.CapabilityCommand) { c.Name = "Orders" }, "command name"},
		{"name starting with a digit", func(c *pb.CapabilityCommand) { c.Name = "1orders" }, "command name"},
		{"name with a dash", func(c *pb.CapabilityCommand) { c.Name = "failed-orders" }, "command name"},
		{"name of 65 characters", func(c *pb.CapabilityCommand) { c.Name = strings.Repeat("a", 65) }, "command name"},
		{"name with a newline after", func(c *pb.CapabilityCommand) { c.Name = "orders\n" }, "command name"},
		{"nothing to run", func(c *pb.CapabilityCommand) { c.Argv = nil }, "nothing to run"},
		{"bad argument name", func(c *pb.CapabilityCommand) { c.Args[0].Name = "Hours" }, "bad or repeated"},
		{"repeated argument", func(c *pb.CapabilityCommand) { c.Args[1].Name = "hours" }, "bad or repeated"},
		{"unknown type", func(c *pb.CapabilityCommand) { c.Args[0].Type = "float" }, "int or string"},
		{"empty type", func(c *pb.CapabilityCommand) { c.Args[0].Type = "" }, "int or string"},
		{"free string", func(c *pb.CapabilityCommand) { c.Args[1].Enum = nil }, "needs a pattern or an enum"},
		{"pattern that does not compile", func(c *pb.CapabilityCommand) { c.Args[2].Pattern = "[a-" }, "pattern"},
		{"placeholder with no argument", func(c *pb.CapabilityCommand) { c.Argv = append(c.Argv, "{{user}}") }, "{{user}}, which is not an argument"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := orders()
			tc.edit(c)
			err := Check(c)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Check = %v, want an error with %q", err, tc.want)
			}
		})
	}
}

func TestCheckAcceptsANameOf64Characters(t *testing.T) {
	t.Parallel()
	c := orders()
	c.Name = strings.Repeat("a", 64)
	if err := Check(c); err != nil {
		t.Fatal(err)
	}
}

func TestArgsReturnsCheckedArgumentsAsText(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  map[string]any
		want map[string]string
	}{
		{"json number", map[string]any{"hours": float64(3), "env": "prod"}, map[string]string{"hours": "3", "env": "prod", "tag": ""}},
		{"json.Number", map[string]any{"hours": json.Number("48"), "env": "staging"}, map[string]string{"hours": "48", "env": "staging", "tag": ""}},
		{"number as text", map[string]any{"hours": "1", "env": "prod", "tag": "abc"}, map[string]string{"hours": "1", "env": "prod", "tag": "abc"}},
		{"optional given as null", map[string]any{"hours": float64(2), "env": "prod", "tag": nil}, map[string]string{"hours": "2", "env": "prod", "tag": ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Args(orders(), tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("Args = %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Fatalf("Args[%s] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestArgsRefusesWhatTheCommandDoesNotAllow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  map[string]any
		want string
	}{
		{"unknown argument", map[string]any{"hours": float64(1), "env": "prod", "user": "x"}, "has no argument user"},
		{"missing required", map[string]any{"env": "prod"}, "needs hours"},
		{"required given as null", map[string]any{"hours": nil, "env": "prod"}, "needs hours"},
		{"nothing at all", nil, "needs hours"},
		{"fraction", map[string]any{"hours": 1.5, "env": "prod"}, "whole number"},
		{"json.Number fraction", map[string]any{"hours": json.Number("1.5"), "env": "prod"}, "whole number"},
		{"text that is not a number", map[string]any{"hours": "1; rm -rf /", "env": "prod"}, "whole number"},
		{"bool for an int", map[string]any{"hours": true, "env": "prod"}, "whole number"},
		{"list for an int", map[string]any{"hours": []any{1}, "env": "prod"}, "whole number"},
		{"below min", map[string]any{"hours": float64(0), "env": "prod"}, "from 1 to 48"},
		{"above max", map[string]any{"hours": float64(49), "env": "prod"}, "from 1 to 48"},
		{"number too large for int64", map[string]any{"hours": "99999999999999999999", "env": "prod"}, "whole number"},
		{"number for a string", map[string]any{"hours": float64(1), "env": float64(1)}, "env is text"},
		{"outside the enum", map[string]any{"hours": float64(1), "env": "dev"}, "one of prod, staging"},
		{"enum is case sensitive", map[string]any{"hours": float64(1), "env": "Prod"}, "one of prod, staging"},
		{"pattern not matched", map[string]any{"hours": float64(1), "env": "prod", "tag": "ab1"}, "does not match"},
		{"pattern must match whole", map[string]any{"hours": float64(1), "env": "prod", "tag": "abc; id"}, "does not match"},
		{"pattern with a newline after", map[string]any{"hours": float64(1), "env": "prod", "tag": "abc\n"}, "does not match"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Args(orders(), tc.raw)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Args = %v, %v; want an error with %q", got, err, tc.want)
			}
			if got != nil {
				t.Fatalf("a refusal still returned arguments: %v", got)
			}
		})
	}
}

func TestArgsAlternationPatternCannotMatchPartOfTheText(t *testing.T) {
	t.Parallel()
	c := &pb.CapabilityCommand{Name: "c", Argv: []string{"x"}, Args: []*pb.CapabilityArg{{Name: "a", Type: "string", Pattern: "ab|cd"}}}
	for in, ok := range map[string]bool{"ab": true, "cd": true, "abx": false, "xcd": false, "abcd": false, "": false} {
		_, err := Args(c, map[string]any{"a": in})
		if (err == nil) != ok {
			t.Errorf("%q: err = %v, want accepted = %v", in, err, ok)
		}
	}
}

func TestArgsIntWithoutBoundsTakesAnyWholeNumber(t *testing.T) {
	t.Parallel()
	c := &pb.CapabilityCommand{Name: "c", Argv: []string{"x"}, Args: []*pb.CapabilityArg{{Name: "n", Type: "int"}}}
	got, err := Args(c, map[string]any{"n": float64(-7)})
	if err != nil || got["n"] != "-7" {
		t.Fatalf("Args = %v, %v", got, err)
	}
}

func TestArgvFillsEveryPlaceholderAndKeepsEachPartOnePart(t *testing.T) {
	t.Parallel()
	got := Argv(orders(), map[string]string{"hours": "3", "env": "prod", "tag": ""})
	want := []string{"psql", "-c", "select 3 from prod", "--tag="}
	if !slices.Equal(got, want) {
		t.Fatalf("Argv = %q, want %q", got, want)
	}
	c := &pb.CapabilityCommand{Name: "c", Argv: []string{"echo", "{{a}}"}}
	if got := Argv(c, map[string]string{"a": "x y; {{a}}"}); len(got) != 2 || got[1] != "x y; {{a}}" {
		t.Fatalf("a value with spaces was split or filled again: %q", got)
	}
}

func TestCallReadsLikeAFunctionCall(t *testing.T) {
	t.Parallel()
	c := orders()
	cases := []struct {
		args map[string]string
		want string
	}{
		{map[string]string{"hours": "1", "env": "prod", "tag": ""}, `failed_orders(hours: 1, env: "prod")`},
		{map[string]string{"hours": "1", "env": "prod", "tag": "x"}, `failed_orders(hours: 1, env: "prod", tag: "x")`},
		{map[string]string{"env": `a"b`}, `failed_orders(env: "a\"b")`},
		{nil, "failed_orders()"},
	}
	for _, tc := range cases {
		if got := Call(c, tc.args); got != tc.want {
			t.Errorf("Call(%v) = %s, want %s", tc.args, got, tc.want)
		}
	}
}

func TestQuote(t *testing.T) {
	t.Parallel()
	cases := []struct {
		argv []string
		want string
	}{
		{nil, ""},
		{[]string{"ls", "-la"}, "ls -la"},
		{[]string{"echo", ""}, "echo ''"},
		{[]string{"echo", "a b"}, "echo 'a b'"},
		{[]string{"echo", "it's"}, `echo 'it'\''s'`},
		{[]string{"sh", "-c", "a|b"}, "sh -c 'a|b'"},
		{[]string{"echo", "$HOME"}, "echo '$HOME'"},
		{[]string{"echo", "a\nb"}, "echo 'a\nb'"},
		{[]string{"echo", "`id`", "a;b", "x&y", "<in", ">out", "(x)", "*", "?", `a\b`, `"q"`}, "echo '`id`' 'a;b' 'x&y' '<in' '>out' '(x)' '*' '?' 'a\\b' '\"q\"'"},
	}
	for _, tc := range cases {
		if got := Quote(tc.argv); got != tc.want {
			t.Errorf("Quote(%q) = %s, want %s", tc.argv, got, tc.want)
		}
	}
}

func TestFindAndNames(t *testing.T) {
	t.Parallel()
	cmds := []*pb.CapabilityCommand{{Name: "zeta"}, {Name: "alpha"}, {Name: "mid"}}
	if c := Find(cmds, "alpha"); c != cmds[1] {
		t.Fatalf("Find(alpha) = %v", c)
	}
	if c := Find(cmds, "Alpha"); c != nil {
		t.Fatalf("Find is not exact: %v", c)
	}
	if c := Find(nil, "alpha"); c != nil {
		t.Fatalf("Find in nothing = %v", c)
	}
	if got := Names(cmds); !slices.Equal(got, []string{"alpha", "mid", "zeta"}) {
		t.Fatalf("Names = %v", got)
	}
	if cmds[0].Name != "zeta" {
		t.Fatal("Names reordered its input")
	}
}
