package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"example.com/app/shared/common/toolsock"
)

const artifactUsage = `usage, inside a run (its scripts and schedules):
  daemon artifact publish <folder> -kind <kind> [-title <title>] [-artifact <name> -base <version>] [-note <note>]
  daemon artifact list
  daemon artifact get <name> [-version <version>]
  daemon artifact rows <name> [-set key=<json>]... [-delete key]...`

// artifactCLI is a run's scripts' way to its artifact tools (docs/product/artifacts.md, Scripts and schedules): the
// calls its agent makes, over the run's socket, each answered with the tool's JSON on stdout.
func artifactCLI(sock string, args []string, out, errOut io.Writer) int {
	if sock == "" {
		_, _ = fmt.Fprintln(errOut, "daemon artifact works inside a run, where $DAEMON_SOCK is set")
		return 2
	}
	tool, in, ok := artifactCall(args, errOut)
	if !ok {
		_, _ = fmt.Fprintln(errOut, artifactUsage)
		return 2
	}
	b, _ := json.Marshal(in)
	res, err := toolsock.Call(context.Background(), sock, toolsock.Request{Op: "tool", Tool: tool, Args: b}, 5*time.Minute)
	if err == nil && res.Error != "" {
		err = fmt.Errorf("%s", res.Error)
	}
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "error:", err)
		return 1
	}
	_, _ = fmt.Fprintln(out, res.Text)
	return 0
}

// artifactCall is the tool a command line names and its arguments.
func artifactCall(args []string, errOut io.Writer) (string, map[string]any, bool) {
	if len(args) == 0 {
		return "", nil, false
	}
	fs := flag.NewFlagSet("artifact "+args[0], flag.ContinueOnError)
	fs.SetOutput(errOut)
	kind := fs.String("kind", "", "doc | html | deck | table | chart | diagram | media")
	title := fs.String("title", "", "a few words; needed for a new artifact")
	name := fs.String("artifact", "", "the artifact's name, to publish its next version")
	base := fs.Int("base", 0, "the version the change was made from, with -artifact")
	note := fs.String("note", "", "one line on what this version changes")
	version := fs.Int("version", 0, "a version; the live one when left out")
	var set, del multi
	fs.Var(&set, "set", "key=<json>, a row's new value (repeatable)")
	fs.Var(&del, "delete", "a row's key to take away (repeatable)")
	// Flags may come before or after the folder or name.
	rest, pos := args[1:], []string{}
	for len(rest) > 0 {
		if err := fs.Parse(rest); err != nil {
			return "", nil, false
		}
		if rest = fs.Args(); len(rest) > 0 {
			pos, rest = append(pos, rest[0]), rest[1:]
		}
	}
	in := map[string]any{}
	put := func(k, v string) {
		if v != "" {
			in[k] = v
		}
	}
	switch {
	case args[0] == "publish" && len(pos) == 1:
		put("path", pos[0])
		put("kind", *kind)
		put("title", *title)
		put("artifact", *name)
		put("note", *note)
		if *base > 0 {
			in["base"] = *base
		}
		return "artifact_publish", in, true
	case args[0] == "list" && len(pos) == 0:
		return "artifact_list", in, true
	case args[0] == "get" && len(pos) == 1:
		in["artifact"] = pos[0]
		if *version > 0 {
			in["version"] = *version
		}
		return "artifact_get", in, true
	case args[0] == "rows" && len(pos) == 1:
		in["artifact"] = pos[0]
		rows := map[string]json.RawMessage{}
		for _, kv := range set {
			k, v, ok := strings.Cut(kv, "=")
			if !ok || !json.Valid([]byte(v)) {
				_, _ = fmt.Fprintf(errOut, "-set %q is key=<json>, e.g. -set 'visits={\"count\": 3}'\n", kv)
				return "", nil, false
			}
			rows[k] = json.RawMessage(v)
		}
		if len(rows) > 0 {
			in["set"] = rows
		}
		if len(del) > 0 {
			in["delete"] = []string(del)
		}
		return "artifact_rows", in, true
	}
	return "", nil, false
}
