package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestSemverTakesThreeNonNegativeNumbersAndALeadingV(t *testing.T) {
	t.Parallel()
	good := map[string][3]int{"1.2.3": {1, 2, 3}, "v1.2.3": {1, 2, 3}, "0.0.0": {0, 0, 0}, "10.20.30": {10, 20, 30}, "01.2.3": {1, 2, 3}}
	for in, want := range good {
		if got, ok := semver(in); !ok || got != want {
			t.Errorf("semver(%q) = %v, %v, want %v", in, got, ok, want)
		}
	}
	bad := []string{"", "dev", "1", "1.2", "1.2.3.4", "1.2.x", "1.2.-3", "1.2.3-rc1", "1.2.3+build", "a.b.c", "1..3", " 1.2.3", "1.2.3 ", "vv1.2.3", "1.2.99999999999999999999"}
	for _, in := range bad {
		if _, ok := semver(in); ok {
			t.Errorf("semver(%q) is accepted", in)
		}
	}
}

func TestNewerComparesMajorThenMinorThenPatch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b [3]int
		want bool
	}{
		{[3]int{1, 2, 3}, [3]int{1, 2, 3}, false},
		{[3]int{1, 2, 4}, [3]int{1, 2, 3}, true},
		{[3]int{1, 2, 3}, [3]int{1, 2, 4}, false},
		{[3]int{1, 3, 0}, [3]int{1, 2, 9}, true},
		{[3]int{2, 0, 0}, [3]int{1, 9, 9}, true},
		{[3]int{1, 9, 9}, [3]int{2, 0, 0}, false},
		{[3]int{1, 10, 0}, [3]int{1, 9, 0}, true},
	}
	for _, c := range cases {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestBinaryNameIsThisMachinesOSAndArchitecture(t *testing.T) {
	t.Parallel()
	got := binaryName()
	if !strings.HasPrefix(got, "daemon-"+runtime.GOOS+"-"+runtime.GOARCH) {
		t.Fatalf("binaryName = %q", got)
	}
	if (runtime.GOOS == "windows") != strings.HasSuffix(got, ".exe") {
		t.Fatalf("binaryName = %q on %s", got, runtime.GOOS)
	}
}

func TestPinReleaseKeyKeepsTheFirstKeyAndRefusesWhatIsNotOne(t *testing.T) {
	t.Parallel()
	pub, _, _ := ed25519.GenerateKey(nil)
	other, _, _ := ed25519.GenerateKey(nil)
	first := base64.StdEncoding.EncodeToString(pub)
	dir := t.TempDir()
	if ReleaseKey(dir) != nil {
		t.Fatal("a key before any was pinned")
	}
	if err := PinReleaseKey(dir, ""); err != nil || ReleaseKey(dir) != nil {
		t.Fatalf("an empty key: err %v, pinned %v", err, ReleaseKey(dir))
	}
	for _, bad := range []string{"not base64!", base64.StdEncoding.EncodeToString([]byte("too short")), base64.StdEncoding.EncodeToString(make([]byte, 64))} {
		if err := PinReleaseKey(dir, bad); err == nil {
			t.Errorf("PinReleaseKey(%q) gave no error", bad)
		}
		if ReleaseKey(dir) != nil {
			t.Fatalf("a bad key %q was pinned", bad)
		}
	}
	if err := PinReleaseKey(dir, "  "+first+"\n"); err != nil {
		t.Fatal(err)
	}
	if !pub.Equal(ReleaseKey(dir)) {
		t.Fatal("the pinned key is not the one given")
	}
	if err := PinReleaseKey(dir, base64.StdEncoding.EncodeToString(other)); err != nil {
		t.Fatal(err)
	}
	if !pub.Equal(ReleaseKey(dir)) {
		t.Fatal("a later key replaced the pinned one")
	}
	if err := PinReleaseKey(dir, "not base64!"); err != nil {
		t.Fatalf("once a key is pinned a later one is not even read: %v", err)
	}
}

func TestReleaseKeyIsNilWhenTheFileIsNotAKey(t *testing.T) {
	t.Parallel()
	for _, content := range []string{"", "garbage", base64.StdEncoding.EncodeToString(make([]byte, 31)), base64.StdEncoding.EncodeToString(make([]byte, 33))} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "release.pub"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if ReleaseKey(dir) != nil {
			t.Errorf("release.pub holding %q counts as a key", content)
		}
	}
}

func TestPinReleaseKeyFailsWhenTheStateFolderIsMissing(t *testing.T) {
	t.Parallel()
	pub, _, _ := ed25519.GenerateKey(nil)
	if err := PinReleaseKey(filepath.Join(t.TempDir(), "missing"), base64.StdEncoding.EncodeToString(pub)); err == nil {
		t.Fatal("no error")
	}
}

func TestRefusedVersionsAreRememberedInOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if got := refused(dir); len(got) != 0 {
		t.Fatalf("refused before any: %v", got)
	}
	refuse(dir, "1.3.0")
	refuse(dir, "1.4.0")
	if got := refused(dir); !slices.Equal(got, []string{"1.3.0", "1.4.0"}) {
		t.Fatalf("refused = %v", got)
	}
}
