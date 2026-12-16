// Package bucketpath lays out a workspace's part of the bucket: assets/<project>/, which only the broker writes;
// staging/<machine>/, the only place a computer's keys write; and promoting/, where the broker checks a staged file
// before it copies it in.
package bucketpath

import "strings"

// Assets is the workspace's assets folder, with its slash.
func Assets(workspace string) string { return workspace + "/assets/" }

// Staging is the folder every computer of the workspace stages under.
func Staging(workspace string) string { return workspace + "/staging/" }

// Machine is one computer's staging folder.
func Machine(workspace, machine string) string { return Staging(workspace) + machine + "/" }

// Promoting is where the broker keeps its copy of a staged file while it checks it.
func Promoting(workspace string) string { return workspace + "/promoting/" }

// Staged is where machine stages p of project for thread, the bytes whose SHA-256 is sum (hex): a new version has a
// new name, so one the broker is taking in is never written over by the next.
func Staged(workspace, machine, project, thread, sum, p string) string {
	return Machine(workspace, machine) + project + "/" + thread + "/" + sum + "/" + p
}

// Workspace is the workspace of an assets folder (Assets), or "" for anything else.
func Workspace(assets string) string {
	ws, ok := strings.CutSuffix(assets, "/assets/")
	if !ok || !plain(ws) {
		return ""
	}
	return ws
}

// Stage is what a staged file's name says: whose it is, the hash of its bytes and where it goes.
type Stage struct {
	Workspace, Machine, Project, Thread, SHA256, Path string
}

// ParseStaged reads a name Staged made; false for any other. The path is as named: the caller checks it is clean.
func ParseStaged(key string) (Stage, bool) {
	ws, rest, ok := strings.Cut(key, "/staging/")
	parts := strings.SplitN(rest, "/", 5)
	if !ok || !plain(ws) || len(parts) != 5 || !plain(parts[0]) || !plain(parts[1]) || !plain(parts[2]) || !hexSum(parts[3]) ||
		parts[4] == "" {
		return Stage{}, false
	}
	return Stage{Workspace: ws, Machine: parts[0], Project: parts[1], Thread: parts[2], SHA256: parts[3], Path: parts[4]}, true
}

// hexSum is a SHA-256 in lower-case hex.
func hexSum(s string) bool {
	return len(s) == 64 && strings.Trim(s, "0123456789abcdef") == ""
}

// plain is one name: not empty, no slash, not a dot.
func plain(s string) bool { return s != "" && s != "." && s != ".." && !strings.Contains(s, "/") }
