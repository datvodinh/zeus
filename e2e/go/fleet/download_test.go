package fleet

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const noSignedRelease = "This server has no signed release for machines"

// signDownloads signs the binaries in dl with a new release key, as an operator does, and returns its public key.
func signDownloads(t *testing.T, dl string) string {
	t.Helper()
	rel := stack.Bin(t, "release")
	key := filepath.Join(t.TempDir(), "release.key")
	pub := runOut(t, rel, "keygen", "-out", key)
	runOut(t, rel, "sign", "-key", key, "-version", "1.0.0", dl)
	return pub
}

func fileSum(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func httpGet(t *testing.T, url string) (int, string) {
	t.Helper()
	r, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Body.Close() }()
	body, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(body)
}

// swapping is a cache on the way that hands out other bytes for every download from the broker at origin.
func swapping(t *testing.T, origin string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res, err := http.Get(origin + r.URL.Path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer func() { _ = res.Body.Close() }()
		w.WriteHeader(res.StatusCode)
		_, _ = io.Copy(w, res.Body)
		_, _ = w.Write([]byte("swapped"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// runScript runs an install script given on stdin, as `curl | sh -s -- code` does, in a home of its own.
func runScript(t *testing.T, script, code string) (out, home string, err error) {
	t.Helper()
	home = t.TempDir()
	cmd := exec.Command("sh", "-s", "--", code)
	cmd.Stdin = strings.NewReader(script)
	cmd.Env = append(os.Environ(), "HOME="+home, "INSTALL_DIR="+filepath.Join(home, "bin"), "INSTALL_SERVICE=none", "PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin")
	b, err := cmd.CombinedOutput()
	return string(b), home, err
}

// The install script carries the sha256 of the signed release for each system and checks the download against it
// before anything is made executable or run: a binary swapped on the way, or in the downloads folder after the
// broker checked it, is never run.
func TestInstallScriptChecksTheDownload(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the shell installer runs on Linux and macOS")
	}
	dl := t.TempDir()
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	bin, err := os.ReadFile(stack.Bin(t, "daemon"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dl, name), bin, 0o755); err != nil {
		t.Fatal(err)
	}
	pub := signDownloads(t, dl)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	_, app := b.Owner()

	// 1. The script names the signed sha256 for this system.
	st, script := httpGet(t, b.URL+"/v1/install.sh")
	if st != 200 || !strings.Contains(script, ") sum="+fileSum(t, filepath.Join(dl, name))+" ;;") {
		t.Fatalf("install.sh %d:\n%s", st, script)
	}

	// 2. Swapped on the way: the script stops and leaves nothing behind.
	onTheWay := strings.ReplaceAll(script, b.URL+"/v1/download/", swapping(t, b.URL).URL+"/v1/download/")
	out, home, err := runScript(t, onTheWay, "CODE-0000#fp")
	if err == nil || !strings.Contains(out, "The download does not match the signed release; nothing was installed") {
		t.Fatalf("a swapped download: %v\n%s", err, out)
	}
	for _, f := range []string{"daemon", "daemon.tmp"} {
		if _, err := os.Stat(filepath.Join(home, "bin", f)); err == nil {
			t.Fatalf("%s left after a swapped download", f)
		}
	}

	// 3. Swapped in the folder after the broker checked it: nothing is served, the scripts and the pairing screen
	// refuse, until the signed binary is back.
	if err := os.WriteFile(filepath.Join(dl, name), append(append([]byte{}, bin...), "swapped"...), 0o755); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 10*time.Second, "the swapped binary refused", func() bool {
		st, _ := httpGet(t, b.URL+"/v1/download/"+name)
		return st == 404
	})
	if _, s := httpGet(t, b.URL+"/v1/install.sh"); !strings.Contains(s, noSignedRelease) {
		t.Fatalf("install.sh after the swap:\n%s", s)
	}
	if _, err := app.Try(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "box"}}); err == nil || !strings.Contains(err.Error(), noSignedRelease) {
		t.Fatalf("a setup code with a swapped release: %v", err)
	}
	if !strings.Contains(b.Proc.Output(), name+" does not match the signed release") {
		t.Fatalf("the broker's log does not say why:\n%s", b.Proc.Output())
	}
	if err := os.WriteFile(filepath.Join(dl, name), bin, 0o755); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 10*time.Second, "the signed binary served again", func() bool {
		st, _ := httpGet(t, b.URL+"/v1/download/"+name)
		return st == 200
	})
	app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "box"}})
}

// A broker whose downloads have no signed release refuses to pair through them, on the pairing screen and in both
// scripts; started with -unsigned-downloads it installs them, checked against its own sha256, and says so (D4).
func TestUnsignedReleaseFollowsTheOperator(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the shell installer runs on Linux and macOS")
	}
	dl := t.TempDir()
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	bin, err := os.ReadFile(stack.Bin(t, "daemon"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dl, name), bin, 0o755); err != nil {
		t.Fatal(err)
	}
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl}})
	br, app := b.Owner()

	// 1. Refused everywhere.
	if _, err := app.Try(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "box"}}); err == nil || !strings.Contains(err.Error(), noSignedRelease) {
		t.Fatalf("a setup code from unsigned downloads: %v", err)
	}
	for _, p := range []string{"/v1/download/" + name, "/v1/download/release.json"} {
		if st, _ := httpGet(t, b.URL+p); st != 404 {
			t.Fatalf("%s: %d", p, st)
		}
	}
	_, sh := httpGet(t, b.URL+"/v1/install.sh")
	if out, home, err := runScript(t, sh, "CODE-0000#fp"); err == nil || !strings.Contains(out, noSignedRelease+"; nothing was installed") {
		t.Fatalf("install.sh: %v\n%s", err, out)
	} else if _, err := os.Stat(filepath.Join(home, "bin")); err == nil {
		t.Fatal("the refusing script made the install folder")
	}
	if _, ps1 := httpGet(t, b.URL+"/v1/install.ps1"); !strings.Contains(ps1, "throw '"+noSignedRelease+"; nothing was installed'") {
		t.Fatalf("install.ps1:\n%s", ps1)
	}

	// 2. The operator allows unsigned downloads: the printed command installs, checked against this broker only.
	b.RestartWith("-unsigned-downloads")
	app = br.Open()
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "unsigned-box", Role: "code"}}).GetSetupCode()
	if st, _ := httpGet(t, b.URL+"/v1/download/release.json"); st != 404 {
		t.Fatalf("release.json of an unsigned folder: %d", st)
	}
	home := t.TempDir()
	cmd := exec.Command("sh", "-c", sc.Command)
	cmd.Env = append(os.Environ(), "HOME="+home, "INSTALL_DIR="+filepath.Join(home, "bin"), "INSTALL_SERVICE=none", "PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin")
	out := &strings.Builder{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", filepath.Join(home, "bin", "daemon")).Run() })
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	b.ApprovePairing(app, "unsigned-box")
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("install: %v\n%s", err, out)
		}
	case <-time.After(60 * time.Second):
		t.Fatalf("install did not finish\n%s", out)
	}
	if !strings.Contains(out.String(), "Not signed: checked against this broker only") || !strings.Contains(out.String(), "The daemon is running.") {
		t.Fatalf("install output %s", out)
	}
}

// install.ps1 carries the sha256 for each Windows architecture and stops before it touches the running daemon when
// the download differs. Where PowerShell runs, a download swapped on the way is refused and nothing is installed.
func TestWindowsInstallChecksTheDownload(t *testing.T) {
	dl := t.TempDir()
	for _, arch := range []string{"amd64", "arm64"} {
		if err := os.WriteFile(filepath.Join(dl, "daemon-windows-"+arch+".exe"), []byte("MZ windows "+arch), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pub := signDownloads(t, dl)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	_, ps1 := httpGet(t, b.URL+"/v1/install.ps1")
	for _, arch := range []string{"amd64", "arm64"} {
		if want := "'" + arch + "' = '" + fileSum(t, filepath.Join(dl, "daemon-windows-"+arch+".exe")) + "'"; !strings.Contains(ps1, want) {
			t.Fatalf("install.ps1 lacks %s:\n%s", want, ps1)
		}
	}
	shell, _ := exec.LookPath("pwsh")
	if shell == "" {
		shell, _ = exec.LookPath("powershell")
	}
	if shell == "" {
		t.Skip("PowerShell is not on this computer")
	}
	onTheWay := strings.ReplaceAll(ps1, b.URL+"/v1/download/", swapping(t, b.URL).URL+"/v1/download/")
	local := t.TempDir()
	// The whole script at once, as irm | iex runs it, not line by line from stdin as if typed.
	script := filepath.Join(t.TempDir(), "install.ps1")
	if err := os.WriteFile(script, []byte(onTheWay), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-File", script)
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+local, "SETUP_CODE=CODE-0000#fp")
	out, err := cmd.CombinedOutput()
	if !strings.Contains(string(out), "The download does not match the signed release; nothing was installed") {
		t.Fatalf("a swapped download: %v\n%s", err, out)
	}
	for _, f := range []string{"daemon.exe", "daemon.new.exe"} {
		if _, err := os.Stat(filepath.Join(local, "daemon", f)); err == nil {
			t.Fatalf("%s left after a swapped download", f)
		}
	}
}
