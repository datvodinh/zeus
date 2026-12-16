package bucketpath

import (
	"strings"
	"testing"
)

func TestTheFoldersOfAWorkspace(t *testing.T) {
	if Assets("w1") != "w1/assets/" || Staging("w1") != "w1/staging/" || Machine("w1", "m1") != "w1/staging/m1/" || Promoting("w1") != "w1/promoting/" {
		t.Fatal("the layout moved")
	}
	for in, want := range map[string]string{"w1/assets/": "w1", "w1/assets": "", "/assets/": "", "a/b/assets/": "", "w1/staging/": "", "../assets/": ""} {
		if got := Workspace(in); got != want {
			t.Errorf("Workspace(%q) = %q, want %q", in, got, want)
		}
	}
}

const sum = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

// A staged file's name says its workspace, computer, project, thread, the hash of its bytes and its path, and
// nothing else parses as one.
func TestAStagedNameReadsBack(t *testing.T) {
	key := Staged("w1", "m1", "p1", "thr_1", sum, "renders/a b/frame.png")
	if key != "w1/staging/m1/p1/thr_1/"+sum+"/renders/a b/frame.png" {
		t.Fatalf("staged at %q", key)
	}
	got, ok := ParseStaged(key)
	if !ok || got != (Stage{Workspace: "w1", Machine: "m1", Project: "p1", Thread: "thr_1", SHA256: sum, Path: "renders/a b/frame.png"}) {
		t.Fatalf("ParseStaged(%q) = %+v, %v", key, got, ok)
	}
	for _, bad := range []string{
		"w1/assets/p1/x.png", "w1/staging/m1/p1/thr_1/" + sum + "/", "w1/staging/m1/p1/thr_1/" + sum, "w1/staging/m1/p1/thr_1/x.png",
		"w1/staging/m1/p1/thr_1/abc/x.png", "w1/staging/m1/p1/thr_1/" + strings.ToUpper(sum) + "/x.png",
		"w1/staging/m1/p1", "/staging/m1/p1/t/" + sum + "/x", "a/b/staging/m1/p1/t/" + sum + "/x",
		"w1/staging/../p1/t/" + sum + "/x", "w1/staging/m1/./t/" + sum + "/x", "w1/staging//p1/t/" + sum + "/x", "",
	} {
		if s, ok := ParseStaged(bad); ok {
			t.Errorf("ParseStaged(%q) = %+v", bad, s)
		}
	}
}
