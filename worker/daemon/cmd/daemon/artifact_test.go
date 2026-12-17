package main

import (
	"encoding/json"
	"io"
	"testing"
)

// A script's command line is the call its agent would make: the tool and its arguments, flags before or after the
// folder or name; anything else is refused before the run's socket is asked.
func TestArtifactCommandsAreTheRunsToolCalls(t *testing.T) {
	for _, c := range []struct {
		args []string
		tool string
		in   string
	}{
		{[]string{"publish", "artifacts/q4", "-kind", "doc", "-title", "Q4 plan"}, "artifact_publish", `{"kind":"doc","path":"artifacts/q4","title":"Q4 plan"}`},
		{[]string{"publish", "-kind", "doc", "-artifact", "q4", "-base", "2", "-note", "Monday", "artifacts/q4"}, "artifact_publish", `{"artifact":"q4","base":2,"kind":"doc","note":"Monday","path":"artifacts/q4"}`},
		{[]string{"list"}, "artifact_list", `{}`},
		{[]string{"get", "q4", "-version", "1"}, "artifact_get", `{"artifact":"q4","version":1}`},
		{[]string{"rows", "board", "-set", `ship={"done":true}`, "-set", "n=3", "-delete", "old"}, "artifact_rows", `{"artifact":"board","delete":["old"],"set":{"n":3,"ship":{"done":true}}}`},
	} {
		tool, in, ok := artifactCall(c.args, io.Discard)
		b, _ := json.Marshal(in)
		if !ok || tool != c.tool || string(b) != c.in {
			t.Errorf("%q: %s %s %v", c.args, tool, b, ok)
		}
	}
	for _, bad := range [][]string{{}, {"publish"}, {"rows", "board", "-set", "ship=not json"}, {"share", "q4"}} {
		if _, _, ok := artifactCall(bad, io.Discard); ok {
			t.Errorf("%q was taken", bad)
		}
	}
	if code := artifactCLI("", []string{"list"}, io.Discard, io.Discard); code != 2 {
		t.Errorf("outside a run: exit %d, want 2", code)
	}
}
