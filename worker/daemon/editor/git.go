package editor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/pushgate"
)

// hookNames are git's client hooks. The session's hooks folder has each, so a repository's own hooks still run.
var hookNames = []string{
	"applypatch-msg", "pre-applypatch", "post-applypatch", "pre-commit", "pre-merge-commit", "prepare-commit-msg",
	"commit-msg", "post-commit", "pre-rebase", "post-checkout", "post-merge", "pre-push", "post-rewrite",
	"push-to-checkout", "reference-transaction", "post-index-change", "fsmonitor-watchman", "sendemail-validate",
}

// HookCheck is what a session's hook asks the daemon before the repository's own hook runs.
type HookCheck struct {
	Hook  string `json:"hook"`
	Dir   string `json:"dir"`
	Input string `json:"input,omitempty"`
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Hook is the daemon's editor-hook command: it asks the session's socket whether the commit or push may go on. No
// answer refuses.
func Hook(sock, hook, dir string, stdin io.Reader) error {
	in, _ := io.ReadAll(stdin)
	q, _ := json.Marshal(HookCheck{Hook: hook, Dir: dir, Input: string(in)})
	res, err := toolsock.Call(context.Background(), sock, toolsock.Request{Op: "editor_hook", Args: q}, time.Minute)
	if err != nil {
		return err
	}
	if res.Error != "" {
		return errors.New(res.Error)
	}
	return nil
}

// gitEnv is the environment of the server and what it starts: git asks this daemon for credentials (only for the
// session's trees' repositories), runs the session's hooks, and pushes through gate, the proxy to the broker's gate.
// The person's own credential helpers and git variables are cleared first.
func gitEnv(self, sock, hooks, gate string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_CONFIG_") && !strings.HasPrefix(kv, "GIT_TERMINAL_PROMPT=") {
			env = append(env, kv)
		}
	}
	kvs := [][2]string{
		{"credential.helper", ""},
		{"credential.helper", "!" + shellQuote(self) + " git-credential --sock " + shellQuote(sock)},
		{"credential.useHttpPath", "true"},
		{"core.hooksPath", hooks},
	}
	if gate != "" {
		kvs = append(append(kvs, pushgate.GitConfig()...), pushgate.ProxyConfig(gate))
	}
	for i, kv := range kvs {
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, kv[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, kv[1]))
	}
	return append(env, fmt.Sprintf("GIT_CONFIG_COUNT=%d", len(kvs)), "GIT_TERMINAL_PROMPT=0")
}

// hookScript asks the daemon first for the two hooks it checks, then runs the repository's own hook of that name:
// from its own core.hooksPath, else its hooks folder.
func hookScript(name, self, sock string) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n# An editor session's hook, written by the daemon.\ntop=$(git rev-parse --show-toplevel 2>/dev/null || pwd)\n")
	check := shellQuote(self) + " editor-hook --sock " + shellQuote(sock) + " " + name + ` "$top"`
	switch name {
	case "pre-push":
		b.WriteString("input=$(cat)\nprintf '%s\\n' \"$input\" | " + check + " || exit 1\n")
	case "pre-commit":
		b.WriteString(check + " </dev/null || exit 1\n")
	}
	b.WriteString(`common=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || exit 0
dir=$(git config --file "$common/config" core.hooksPath)
if [ -z "$dir" ]; then dir="$common/hooks"; else case $dir in /* | [A-Za-z]:*) ;; *) dir="$top/$dir" ;; esac; fi
own="$dir/` + name + `"
[ -x "$own" ] || exit 0
`)
	if name == "pre-push" {
		b.WriteString("printf '%s\\n' \"$input\" | \"$own\" \"$@\"\n")
	} else {
		b.WriteString("exec \"$own\" \"$@\"\n")
	}
	return b.String()
}

// writeHooks writes the session's hooks folder.
func writeHooks(dir, self, sock string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, n := range hookNames {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(hookScript(n, self, sock)), 0o700); err != nil { //nolint:gosec // G306: a hook must be executable, and only the daemon's user can enter the folder
			return err
		}
	}
	return nil
}

// sameDir: two paths name one folder, links followed.
func sameDir(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}

// check answers a session's hook: a commit waits for the tree's agent to end its turn, and a push goes only to the
// thread's own branch. A folder that is none of the session's trees is not the daemon's to judge.
func (s *Service) check(se *session, c HookCheck) error {
	for _, t := range se.trees {
		dir, ok := se.dirs[t.Thread]
		if !ok || !sameDir(dir, c.Dir) {
			continue
		}
		switch c.Hook {
		case "pre-commit":
			if s.cfg.Busy != nil && s.cfg.Busy(t.Thread) {
				return fmt.Errorf("the agent of %q is working in this folder: commit when its turn ends", t.Title)
			}
		case "pre-push":
			own := "refs/heads/thread/" + t.Thread
			for line := range strings.Lines(c.Input) {
				f := strings.Fields(line)
				if len(f) == 4 && f[2] != own {
					return fmt.Errorf("push only to thread/%s, this thread's branch: %s is the coordinator's", t.Thread, strings.TrimPrefix(f[2], "refs/heads/"))
				}
			}
		}
		return nil
	}
	return nil
}

// handle answers the session's socket: git's credential helper and the session's hooks.
func (s *Service) handle(se *session) toolsock.Handler {
	return func(ctx context.Context, r toolsock.Request) toolsock.Response {
		switch r.Op {
		case "git_credential":
			var g pb.GitCredentialGet
			_ = json.Unmarshal(r.Args, &g)
			g.Run, g.Project, g.EditorSession = "", "", se.id
			if s.cfg.Call == nil {
				return toolsock.Response{Error: "no broker"}
			}
			res, err := s.cfg.Call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &g}})
			if err != nil {
				return toolsock.Response{Error: err.Error()}
			}
			b, _ := json.Marshal(res.GetGitCredential()) //nolint:gosec // G117: the git credential helper's answer, over the session's own socket
			return toolsock.Response{Text: string(b)}
		case "editor_hook":
			var c HookCheck
			if err := json.Unmarshal(r.Args, &c); err != nil {
				return toolsock.Response{Error: "bad hook check"}
			}
			if err := s.check(se, c); err != nil {
				return toolsock.Response{Error: err.Error()}
			}
			return toolsock.Response{}
		}
		return toolsock.Response{Error: "unknown op"}
	}
}
