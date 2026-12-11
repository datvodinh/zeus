package fleet

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The Windows pairing command: the broker serves the PowerShell installer and the Windows daemon it downloads. On a
// Windows computer with PowerShell the printed command itself runs: it downloads the daemon, pairs it once you allow
// it in the Inbox and starts it.
func TestWindowsInstallScript(t *testing.T) {
	dl := t.TempDir()
	exe := filepath.Join(dl, "daemon-windows-"+runtime.GOARCH+".exe")
	build := exec.Command("go", "build", "-o", exe, "./cmd/daemon")
	build.Dir = filepath.Join(stack.Root, "worker", "daemon")
	build.Env = append(os.Environ(), "GOOS=windows", "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the Windows daemon: %v\n%s", err, out)
	}
	pub := signDownloads(t, dl)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	_, app := b.Owner()
	app.Subscribe("fleet")
	kit.NewProject(t, app, "Ops")
	get := func(path string) (int, []byte) {
		r, err := http.Get(b.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Body.Close() }()
		body, _ := io.ReadAll(r.Body)
		return r.StatusCode, body
	}

	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "win-laptop", Role: "computer"}}).GetSetupCode()
	if want := "$env:SETUP_CODE='" + sc.Code + "'; irm " + b.URL + "/v1/install.ps1 | iex"; sc.WindowsCommand != want {
		t.Fatalf("windows command %q", sc.WindowsCommand)
	}
	st, script := get("/v1/install.ps1")
	if st != 200 {
		t.Fatalf("install.ps1: %d", st)
	}
	for _, want := range []string{
		b.URL + "/v1/download/daemon-windows-$arch.exe",
		`pair "` + b.DaemonURL + `" $env:SETUP_CODE`,
		"Stop-Process",
		"Get-FileHash",
		"Register-ScheduledTask",
		"-ExecutionTimeLimit ([TimeSpan]::Zero)",
		"$env:INSTALL_SERVICE_ONLY",
		"& $new paired",
		"$LASTEXITCODE",
		"daemon.log",
	} {
		if !bytes.Contains(script, []byte(want)) {
			t.Fatalf("install.ps1 lacks %q:\n%s", want, script)
		}
	}
	st, bin := get("/v1/download/" + filepath.Base(exe))
	if st != 200 || !bytes.HasPrefix(bin, []byte("MZ")) {
		t.Fatalf("windows daemon download %d, %d bytes", st, len(bin))
	}

	t.Run("runs", func(t *testing.T) {
		shell, _ := exec.LookPath("pwsh")
		if shell == "" {
			shell, _ = exec.LookPath("powershell")
		}
		if runtime.GOOS != "windows" || shell == "" {
			t.Skip("the PowerShell installer runs on Windows")
		}
		local := t.TempDir()
		cmd := exec.Command(shell, "-NoProfile", "-Command", sc.WindowsCommand)
		cmd.Env = append(os.Environ(), "LOCALAPPDATA="+local, "INSTALL_SERVICE=none")
		out := &strings.Builder{}
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// Only the daemon this test installed: another daemon.exe on the computer may be someone's own.
		installed := filepath.Join(local, "daemon", "daemon.exe")
		t.Cleanup(func() {
			stop := "Get-Process -Name daemon -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $env:TEST_DAEMON } | Stop-Process -Force"
			kill := exec.Command(shell, "-NoProfile", "-Command", stop)
			kill.Env = append(os.Environ(), "TEST_DAEMON="+installed)
			_ = kill.Run()
		})
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		b.ApprovePairing(app, "win-laptop")
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("install: %v\n%s", err, out)
			}
		case <-time.After(90 * time.Second):
			t.Fatalf("install did not finish\n%s", out)
		}
		if !strings.Contains(out.String(), "The daemon is running.") {
			t.Fatalf("install output %s", out)
		}
		app.Wait("fleet", 30*time.Second, "win-laptop online", func(ev *pb.StreamEvent) bool {
			c := ev.GetComputer()
			return c != nil && c.Machine.GetName() == "win-laptop" && c.Machine.Online && c.Machine.Os == "windows"
		})
	})
}
