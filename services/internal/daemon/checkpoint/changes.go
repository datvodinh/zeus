package checkpoint

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
)

// Limits on what one answer carries: a file's patch, and all of them together.
const (
	maxPatch   = 400 << 10
	maxPatches = 8 << 20
)

// Work reads what a thread's work folder changes against its base. ok is false when the folder is not a git worktree.
func Work(dir, thread string, sc Scanner) (out *pb.ChangedFiles, ok bool, err error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return nil, false, nil //nolint:nilerr // nothing to compare
	}
	wip, m, err := WIPCommit(dir, thread, sc)
	if err != nil {
		return nil, true, err
	}
	out, err = changes(dir, m.Base, wip)
	if err != nil {
		return nil, true, err
	}
	if b, err := git(dir, nil, "symbolic-ref", "--short", "-q", "HEAD"); err == nil {
		out.Branch = b
	}
	out.Pushed = pushed(dir, m.Base)
	return out, true, nil
}

// pushed says everything in the folder is on the code host: nothing uncommitted, and a remote branch has its head.
func pushed(dir, base string) bool {
	if st, err := git(dir, nil, "status", "--porcelain"); err != nil || st != "" {
		return false
	}
	head, err := git(dir, nil, "rev-parse", "HEAD")
	if err != nil || head == base {
		return false
	}
	refs, err := git(dir, nil, "branch", "-r", "--contains", head)
	return err == nil && refs != ""
}

// changes lists the files that differ between two commits, with their hunks.
func changes(dir, base, to string) (*pb.ChangedFiles, error) {
	out := &pb.ChangedFiles{Base: base}
	stat, err := diff(dir, "--numstat", "-z", base, to)
	if err != nil {
		return nil, err
	}
	names, err := diff(dir, "--name-status", "-z", base, to)
	if err != nil {
		return nil, err
	}
	patch, err := diff(dir, "--patch", base, to)
	if err != nil {
		return nil, err
	}
	out.Files = statuses(names)
	counts(stat, out.Files)
	patches(patch, out.Files)
	out.Total = int32(len(out.Files))
	for _, f := range out.Files {
		out.Additions += f.Additions
		out.Deletions += f.Deletions
	}
	return out, nil
}

func diff(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{
		"-C", dir, "-c", "core.quotepath=false", "-c", "diff.noprefix=false", "-c", "diff.mnemonicPrefix=false",
		"diff", "--no-color", "--no-ext-diff", "--no-textconv", "-M", "--ignore-submodules",
	}, args...)...)
	var b, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &b, &e
	if err := cmd.Run(); err != nil {
		return "", &exec.Error{Name: "git diff", Err: err}
	}
	return b.String(), nil
}

// statuses reads git's name-status list: a letter, then one path, or two for a rename.
func statuses(z string) []*pb.ChangedFile {
	var out []*pb.ChangedFile
	parts := strings.Split(strings.TrimSuffix(z, "\x00"), "\x00")
	for i := 0; i+1 < len(parts); i += 2 {
		f := &pb.ChangedFile{Path: parts[i+1], Status: "modified"}
		switch parts[i][:1] {
		case "A":
			f.Status = "added"
		case "D":
			f.Status = "removed"
		case "R":
			if i+2 >= len(parts) {
				return out
			}
			f.Status, f.OldPath, f.Path = "renamed", parts[i+1], parts[i+2]
			i++
		}
		out = append(out, f)
	}
	return out
}

// counts fills in the lines of each file from git's numstat list, in the same order.
func counts(z string, files []*pb.ChangedFile) {
	parts := strings.Split(z, "\x00")
	i := 0
	for _, f := range files {
		if i >= len(parts) {
			return
		}
		cols := strings.SplitN(parts[i], "\t", 3)
		if len(cols) < 3 {
			return
		}
		if cols[0] == "-" {
			f.Binary = true
		} else {
			a, _ := strconv.Atoi(cols[0])
			d, _ := strconv.Atoi(cols[1])
			f.Additions, f.Deletions = int32(a), int32(d)
		}
		i++
		if cols[2] == "" {
			// A rename: its two paths follow.
			i += 2
		}
	}
}

// patches cuts git's patch into each file's hunks, in the same order.
func patches(all string, files []*pb.ChangedFile) {
	const head = "diff --git "
	left := maxPatches
	rest := all
	for _, f := range files {
		if !strings.HasPrefix(rest, head) {
			return
		}
		one := rest
		if n := strings.Index(rest, "\n"+head); n >= 0 {
			one, rest = rest[:n], rest[n+1:]
		} else {
			rest = ""
		}
		at := strings.Index(one, "\n@@ ")
		if at < 0 || f.Binary {
			continue
		}
		hunks := strings.TrimSuffix(one[at+1:], "\n")
		limit := min(maxPatch, left)
		if len(hunks) > limit {
			f.Truncated = true
			hunks = hunks[:limit]
			if i := strings.LastIndexByte(hunks, '\n'); i >= 0 {
				hunks = hunks[:i]
			} else {
				hunks = ""
			}
		}
		left -= len(hunks)
		f.Patch = hunks
	}
}
