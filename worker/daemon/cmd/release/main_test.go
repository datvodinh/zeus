package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// mainVar makes the test binary the release command itself: main runs with the arguments it was given.
const mainVar = "RELEASE_TEST_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(mainVar) != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// release runs the command and returns what it printed and its exit code.
func release(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), mainVar+"=1")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("release %v: %v", args, err)
	}
	return out.String(), errb.String(), code
}

// keygen makes a key file and returns its path and the public key the command printed.
func keygen(t *testing.T) (string, ed25519.PublicKey) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "release.key")
	out, stderr, code := release(t, "keygen", "-out", path)
	if code != 0 {
		t.Fatalf("keygen exited %d: %s", code, stderr)
	}
	pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("keygen printed %q, want a base64 ed25519 public key", out)
	}
	return path, pub
}

func downloads(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestKeygenWritesAPrivateKeyThatMatchesThePublicKeyItPrints(t *testing.T) {
	t.Parallel()
	path, pub := keygen(t)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		t.Fatalf("the key file holds %q, want a base64 seed", raw)
	}
	if !ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey).Equal(pub) {
		t.Fatal("the printed public key is not the key file's")
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("the private key is readable by others: %v", st.Mode())
	}
}

func TestKeygenFailsWhenTheKeyCannotBeWritten(t *testing.T) {
	t.Parallel()
	_, stderr, code := release(t, "keygen", "-out", filepath.Join(t.TempDir(), "missing", "release.key"))
	if code != 1 || !strings.Contains(stderr, "error:") {
		t.Fatalf("keygen into a missing folder exited %d: %q", code, stderr)
	}
}

func TestSignWritesAManifestOfTheDaemonBinariesThatThePublicKeyVerifies(t *testing.T) {
	t.Parallel()
	key, pub := keygen(t)
	dir := downloads(t, map[string]string{
		"daemon-linux-amd64": "linux", "daemon-darwin-arm64": "mac", "daemon-windows-amd64.exe": "windows",
		"daemon-linux-amd64.sha256": "skip", "daemon-linux": "skip", "notes.txt": "skip",
		"daemon-linux-amd64.exe.bak": "skip", "release.json": "an older manifest",
	})
	if err := os.Mkdir(filepath.Join(dir, "daemon-linux-arm64"), 0o700); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := release(t, "sign", "-key", key, "-version", "1.2.0", dir)
	if code != 0 || out != "signed 3 binaries as 1.2.0\n" {
		t.Fatalf("sign exited %d, printed %q: %s", code, out, stderr)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, "release.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rel struct {
		Version string            `json:"version"`
		Files   map[string]string `json:"files"`
	}
	if err := json.Unmarshal(manifest, &rel); err != nil {
		t.Fatal(err)
	}
	sum := func(s string) string {
		h := sha256.Sum256([]byte(s))
		return hex.EncodeToString(h[:])
	}
	want := map[string]string{"daemon-linux-amd64": sum("linux"), "daemon-darwin-arm64": sum("mac"), "daemon-windows-amd64.exe": sum("windows")}
	if rel.Version != "1.2.0" || len(rel.Files) != len(want) {
		t.Fatalf("manifest = %+v", rel)
	}
	for name, s := range want {
		if rel.Files[name] != s {
			t.Errorf("%s is listed with %q, want its sha256 %q", name, rel.Files[name], s)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "release.json.sig"))
	if err != nil {
		t.Fatal(err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("the signature file is not base64: %q", raw)
	}
	if !ed25519.Verify(pub, manifest, sig) {
		t.Fatal("the signature does not verify the manifest with the public key keygen printed")
	}
	if ed25519.Verify(pub, append(manifest, ' '), sig) {
		t.Fatal("the signature verifies a changed manifest")
	}
}

func TestSignRefusals(t *testing.T) {
	t.Parallel()
	key, _ := keygen(t)
	dir := downloads(t, map[string]string{"daemon-linux-amd64": "linux"})
	empty := downloads(t, map[string]string{"notes.txt": "nothing to sign"})
	write := func(body string) string {
		p := filepath.Join(t.TempDir(), "k")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no version", []string{"sign", "-key", key, dir}, 2, "usage:"},
		{"a version with a v", []string{"sign", "-key", key, "-version", "v1.2.0", dir}, 2, "usage:"},
		{"a version of two numbers", []string{"sign", "-key", key, "-version", "1.2", dir}, 2, "usage:"},
		{"a version with a suffix", []string{"sign", "-key", key, "-version", "1.2.0-rc1", dir}, 2, "usage:"},
		{"no folder", []string{"sign", "-key", key, "-version", "1.2.0"}, 2, "usage:"},
		{"two folders", []string{"sign", "-key", key, "-version", "1.2.0", dir, dir}, 2, "usage:"},
		{"a key file that is missing", []string{"sign", "-key", filepath.Join(dir, "none.key"), "-version", "1.2.0", dir}, 1, "error:"},
		{"a key file that is not base64", []string{"sign", "-key", write("not a key!"), "-version", "1.2.0", dir}, 1, "error:"},
		{"a truncated key", []string{"sign", "-key", write(base64.StdEncoding.EncodeToString(make([]byte, 16))), "-version", "1.2.0", dir}, 1, "is not a release key"},
		{"a public key in place of the seed plus more", []string{"sign", "-key", write(base64.StdEncoding.EncodeToString(make([]byte, 64))), "-version", "1.2.0", dir}, 1, "is not a release key"},
		{"an empty key file", []string{"sign", "-key", write(""), "-version", "1.2.0", dir}, 1, "is not a release key"},
		{"a folder that is missing", []string{"sign", "-key", key, "-version", "1.2.0", filepath.Join(dir, "none")}, 1, "error:"},
		{"a folder with no daemon binaries", []string{"sign", "-key", key, "-version", "1.2.0", empty}, 1, "no daemon-<os>-<arch> binaries"},
		{"no command", nil, 2, "usage:"},
		{"an unknown command", []string{"verify"}, 2, "usage:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			out, stderr, code := release(t, c.args...)
			if code != c.code || !strings.Contains(stderr, c.want) || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q: want exit %d saying %q", code, out, stderr, c.code, c.want)
			}
		})
	}
	for _, d := range []string{dir, empty} {
		if _, err := os.Stat(filepath.Join(d, "release.json")); err == nil {
			t.Errorf("a refused sign left a manifest in %s", d)
		}
	}
}

func TestBinaryNamesAndVersionsTheCommandTakes(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"daemon-linux-amd64": true, "daemon-windows-arm64.exe": true, "daemon-darwin-arm64": true,
		"daemon-linux-amd64.sig": false, "daemon--amd64": false, "daemon-linux-": false, "xdaemon-linux-amd64": false,
		"daemon-linux-amd64\n": false, "daemon-Linux-amd64": false, "": false,
	} {
		if binName.MatchString(name) != want {
			t.Errorf("binary name %q: taken = %v, want %v", name, !want, want)
		}
	}
	for v, want := range map[string]bool{"1.2.0": true, "0.0.0": true, "10.20.30": true, "1.2": false, "1.2.0.1": false, "v1.2.0": false, "1.2.x": false, "": false} {
		if semver.MatchString(v) != want {
			t.Errorf("version %q: taken = %v, want %v", v, !want, want)
		}
	}
	if padded := " " + "1.2.0"; semver.MatchString(padded) {
		t.Errorf("version %q with a space before it was taken", padded)
	}
}
