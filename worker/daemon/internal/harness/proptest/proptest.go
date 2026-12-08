// Package proptest holds the generators the adapters' property tests share. Only tests import it.
package proptest

import (
	"fmt"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/internal/harness"
)

// Spec draws a session spec with every shape of MCP server: none, HTTP or stdio, with nil, empty and filled maps
// and argument lists.
func Spec(t *rapid.T) harness.Spec {
	var s harness.Spec
	if rapid.Bool().Draw(t, "limit tools") {
		s.AllowedTools = rapid.SliceOfN(rapid.SampledFrom([]string{"Read", "Bash", "mcp__agent__post_progress"}), 0, 3).Draw(t, "tools")
		if s.AllowedTools == nil {
			s.AllowedTools = []string{}
		}
	}
	if rapid.IntRange(0, 9).Draw(t, "no server") == 0 {
		return s
	}
	m := &harness.MCPServer{Name: rapid.StringMatching(`[a-z]{1,8}`).Draw(t, "name")}
	if rapid.Bool().Draw(t, "http") {
		m.URL = "http://127.0.0.1/" + rapid.StringMatching(`[a-z0-9]{0,8}`).Draw(t, "path")
		m.Headers = stringMap(t, "headers")
	} else {
		m.Command = rapid.StringMatching(`/[a-z/]{1,12}`).Draw(t, "command")
		m.Args = maybeNil(t, "args", rapid.SliceOfN(rapid.String(), 0, 4))
		m.Env = stringMap(t, "env")
	}
	s.MCP = m
	return s
}

// stringMap is nil, empty or filled.
func stringMap(t *rapid.T, label string) map[string]string {
	switch rapid.IntRange(0, 2).Draw(t, label+" shape") {
	case 0:
		return nil
	case 1:
		return map[string]string{}
	}
	return rapid.MapOfN(rapid.StringMatching(`[A-Z_]{1,8}`), rapid.String(), 1, 4).Draw(t, label)
}

func maybeNil(t *rapid.T, label string, g *rapid.Generator[[]string]) []string {
	if rapid.Bool().Draw(t, label+" nil") {
		return nil
	}
	return g.Draw(t, label)
}

// NullPath returns where a decoded JSON value holds a null, or "".
func NullPath(v any, at string) string {
	switch x := v.(type) {
	case nil:
		return at
	case map[string]any:
		for k, c := range x {
			if p := NullPath(c, at+"."+k); p != "" {
				return p
			}
		}
	case []any:
		for i, c := range x {
			if p := NullPath(c, fmt.Sprintf("%s[%d]", at, i)); p != "" {
				return p
			}
		}
	}
	return ""
}
