package codehost

import (
	"strings"
	"testing"
)

// The repository is written without git, so git itself has to accept it: sound, cloned, pushed to and read back.
func TestNewRepoIsARepositoryToGit(t *testing.T) {
	g := Start(t, "acme", "web")
	dir := g.bare("acme/web")
	if out := gitOut(t, dir, "fsck", "--strict", "--full"); strings.Contains(out, "error") || strings.Contains(out, "warning") {
		t.Fatalf("fsck: %s", out)
	}
	if got := g.Show("acme/web", "main", "README.md"); got != "# web\n" {
		t.Fatalf("README.md = %q", got)
	}
	if got := g.Head("acme/web", "main", "%an %ae %s"); got != "seed seed@example.com first" {
		t.Fatalf("head = %q", got)
	}
	g.Commit("acme/web", "second")
	if got := g.Log("acme/web", "main"); got != "second\nfirst\n" {
		t.Fatalf("log = %q", got)
	}
	if got := strings.TrimSpace(gitOut(t, dir, "config", "http.receivepack")); got != "true" {
		t.Fatalf("http.receivepack = %q", got)
	}
}
