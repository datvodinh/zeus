package artifacts

import (
	"strings"
	"testing"

	"example.com/app/shared/common/artifact"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestOnlyPlainTextWithNoSecretGoesInGitAsItIs(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		data []byte
		in   bool
	}{
		{"markdown", []byte("# Plan\n"), true},
		{"a script", []byte("console.log(1)"), true},
		{"a picture", []byte("\x89PNG\r\n\x1a\n\x00\x00"), false},
		{"invalid UTF-8", []byte{0xff, 0xfe, 'a'}, false},
		{"five megabytes", []byte(strings.Repeat("a", gitMax)), false},
		{"a key", []byte("ghp_" + strings.Repeat("a", 36)), false},
	} {
		if got := inGit(c.data); got != c.in {
			t.Errorf("%s: inGit = %v, want %v", c.name, got, c.in)
		}
		want := "a/f.bin"
		if !c.in {
			want += refExt
		}
		if got := gitPath(artifact.File{Path: "a/f.bin", Data: c.data}); got != want {
			t.Errorf("%s: kept at %s, want %s", c.name, got, want)
		}
	}
}

func TestTheManifestNamesTheVersionAndQuotesWhatPeopleWrote(t *testing.T) {
	t.Parallel()
	m := string(manifestYAML(&pb.Artifact{Kind: "doc", Title: `Q4 "plan": draft`, Version: 3, Entry: "index.md", Thread: "th_1", Note: "tighter: v3"}))
	for _, line := range []string{"kind: doc@1", `title: "Q4 \"plan\": draft"`, "version: 3", "entry: index.md", "thread: th_1", `note: "tighter: v3"`} {
		if !strings.Contains(m, line+"\n") {
			t.Errorf("manifest has no line %q:\n%s", line, m)
		}
	}
	if m := string(manifestYAML(&pb.Artifact{Kind: "html", Title: "x", Version: 1, Entry: "index.html"})); strings.Contains(m, "thread:") || strings.Contains(m, "note:") {
		t.Errorf("a manifest with no thread or note names them:\n%s", m)
	}
	ref := string(refYAML(artifact.File{Path: "shot.png", Data: []byte("png")}))
	if !strings.Contains(ref, "sha256: "+shaHex([]byte("png"))) || !strings.Contains(ref, "size: 3") || !strings.Contains(ref, "mime: image/png") {
		t.Errorf("reference = %q", ref)
	}
}
