// Package capability checks typed command arguments and renders a command the same way on the broker and the node.
package capability

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
)

// MaxOutput caps what a node sends back for one call.
const MaxOutput = 256 << 10

var namePat = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// Check reports what is wrong with a command a node declares.
func Check(c *pb.CapabilityCommand) error {
	if !namePat.MatchString(c.Name) {
		return fmt.Errorf("command name %q must be lower case letters, digits and _", c.Name)
	}
	if len(c.Argv) == 0 {
		return fmt.Errorf("%s has nothing to run", c.Name)
	}
	seen := map[string]bool{}
	for _, a := range c.Args {
		if !namePat.MatchString(a.Name) || seen[a.Name] {
			return fmt.Errorf("%s: bad or repeated argument %q", c.Name, a.Name)
		}
		seen[a.Name] = true
		if a.Type != "int" && a.Type != "string" {
			return fmt.Errorf("%s: argument %s is int or string", c.Name, a.Name)
		}
		if a.Type == "string" && a.Pattern == "" && len(a.Enum) == 0 {
			return fmt.Errorf("%s: string argument %s needs a pattern or an enum", c.Name, a.Name)
		}
		if a.Pattern != "" {
			if _, err := regexp.Compile(a.Pattern); err != nil {
				return fmt.Errorf("%s: argument %s pattern: %v", c.Name, a.Name, err)
			}
		}
	}
	for _, part := range c.Argv {
		for _, m := range placeholder.FindAllStringSubmatch(part, -1) {
			if !seen[m[1]] {
				return fmt.Errorf("%s runs {{%s}}, which is not an argument", c.Name, m[1])
			}
		}
	}
	return nil
}

var placeholder = regexp.MustCompile(`\{\{([a-z][a-z0-9_]*)\}\}`)

// Args checks raw arguments against the command and returns them as text, ready to render.
func Args(c *pb.CapabilityCommand, raw map[string]any) (map[string]string, error) {
	out := map[string]string{}
	for k := range raw {
		if !slices.ContainsFunc(c.Args, func(a *pb.CapabilityArg) bool { return a.Name == k }) {
			return nil, fmt.Errorf("%s has no argument %s", c.Name, k)
		}
	}
	for _, a := range c.Args {
		v, ok := raw[a.Name]
		if !ok || v == nil {
			if a.Optional {
				out[a.Name] = ""
				continue
			}
			return nil, fmt.Errorf("%s needs %s", c.Name, a.Name)
		}
		s, err := one(a, v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.Name, err)
		}
		out[a.Name] = s
	}
	return out, nil
}

func one(a *pb.CapabilityArg, v any) (string, error) {
	switch a.Type {
	case "int":
		var n int64
		switch x := v.(type) {
		case float64:
			if x != float64(int64(x)) {
				return "", fmt.Errorf("%s is a whole number", a.Name)
			}
			n = int64(x)
		case json.Number:
			i, err := x.Int64()
			if err != nil {
				return "", fmt.Errorf("%s is a whole number", a.Name)
			}
			n = i
		case string:
			i, err := strconv.ParseInt(x, 10, 64)
			if err != nil {
				return "", fmt.Errorf("%s is a whole number", a.Name)
			}
			n = i
		default:
			return "", fmt.Errorf("%s is a whole number", a.Name)
		}
		if (a.Min != 0 || a.Max != 0) && (n < a.Min || n > a.Max) {
			return "", fmt.Errorf("%s is from %d to %d", a.Name, a.Min, a.Max)
		}
		return strconv.FormatInt(n, 10), nil
	default:
		s, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("%s is text", a.Name)
		}
		if len(a.Enum) > 0 && !slices.Contains(a.Enum, s) {
			return "", fmt.Errorf("%s is one of %s", a.Name, strings.Join(a.Enum, ", "))
		}
		if a.Pattern != "" && !regexp.MustCompile(`^(?:`+a.Pattern+`)$`).MatchString(s) {
			return "", fmt.Errorf("%s does not match %s", a.Name, a.Pattern)
		}
		return s, nil
	}
}

// Argv fills the command's placeholders with checked arguments.
func Argv(c *pb.CapabilityCommand, args map[string]string) []string {
	out := make([]string, len(c.Argv))
	for i, part := range c.Argv {
		out[i] = placeholder.ReplaceAllStringFunc(part, func(m string) string { return args[m[2:len(m)-2]] })
	}
	return out
}

// Call is how a call reads, e.g. failed_orders(hours: 1).
func Call(c *pb.CapabilityCommand, args map[string]string) string {
	var parts []string
	for _, a := range c.Args {
		v, ok := args[a.Name]
		if !ok || (a.Optional && v == "") {
			continue
		}
		if a.Type == "string" {
			v = strconv.Quote(v)
		}
		parts = append(parts, a.Name+": "+v)
	}
	return c.Name + "(" + strings.Join(parts, ", ") + ")"
}

// Signature is how a command reads in a list, e.g. failed_orders(hours).
func Signature(c *pb.CapabilityCommand) string {
	var names []string
	for _, a := range c.Args {
		names = append(names, a.Name)
	}
	return c.Name + "(" + strings.Join(names, ", ") + ")"
}

// Quote renders argv as one line a person can read, quoting parts with spaces.
func Quote(argv []string) string {
	out := make([]string, len(argv))
	for i, a := range argv {
		if a == "" || strings.ContainsAny(a, " \t\n'\"\\$`;|&<>()*?") {
			a = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
		out[i] = a
	}
	return strings.Join(out, " ")
}

// Find returns the named command.
func Find(cmds []*pb.CapabilityCommand, name string) *pb.CapabilityCommand {
	for _, c := range cmds {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Names lists commands by name, sorted.
func Names(cmds []*pb.CapabilityCommand) []string {
	var out []string
	for _, c := range cmds {
		out = append(out, c.Name)
	}
	sort.Strings(out)
	return out
}
