package fleet

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeDaemon records how it was called instead of pairing; "paired" fails when UNPAIRED is set.
const fakeDaemon = "#!/bin/sh\necho \"$@\" >>\"$HOME/calls\"\n[ \"$1\" != paired ] || [ -z \"${UNPAIRED:-}\" ]\n"

// shellPath is a PATH folder holding only the tools install.sh may use, with one sha256 tool: sha256sum (Linux) or
// shasum (macOS). It is "" when this computer has not got that tool.
func shellPath(t *testing.T, hasher string) string {
	t.Helper()
	dir := t.TempDir()
	for _, tool := range []string{"sh", "uname", "tr", "mkdir", "curl", "chmod", "mv", "rm", "nohup", hasher} {
		p, err := exec.LookPath(tool)
		if err != nil {
			if tool == hasher {
				return ""
			}
			t.Fatalf("%s: %v", tool, err)
		}
		if err := os.Symlink(p, filepath.Join(dir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// install.sh runs the daemon only when the download matches the sum it carries, with either OS's sha256 tool; a
// binary swapped on the way (a cache, a proxy) is removed and nothing runs.
func TestTheShellScriptRunsOnlyAMatchingDownload(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("install.sh is for Linux and macOS")
	}
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	for _, hasher := range []string{"sha256sum", "shasum"} {
		for _, c := range []struct {
			name             string
			signed, swapped  bool
			wantOut, wantErr string
		}{
			{"signed", true, false, "The daemon is running.", ""},
			{"unsigned, allowed", false, false, unsignedNote, ""},
			{"swapped on the way", true, true, "", mismatchSigned},
			{"unsigned, swapped on the way", false, true, "", mismatchUnsigned},
		} {
			t.Run(hasher+"/"+c.name, func(t *testing.T) {
				path := shellPath(t, hasher)
				if path == "" {
					t.Skip(hasher + " is not on this computer")
				}
				dir := t.TempDir()
				cfg := InstallConfig{DaemonURL: "wss://daemon.example.com", DownloadDir: dir, ReleaseKey: releasePub}
				if c.signed {
					signFolder(t, dir, releaseKey, "1.0.0", map[string]string{name: fakeDaemon})
				} else {
					writeBins(t, dir, map[string]string{name: fakeDaemon})
					cfg.Unsigned = true
				}
				s := installs(cfg)
				mux := http.NewServeMux()
				mux.HandleFunc("GET /v1/install.sh", s.Script)
				mux.HandleFunc("GET /v1/download/{file}", func(w http.ResponseWriter, r *http.Request) {
					if c.swapped {
						_, _ = w.Write([]byte("#!/bin/sh\necho swapped >>\"$HOME/calls\"\n"))
						return
					}
					s.Download(w, r)
				})
				srv := httptest.NewServer(mux)
				defer srv.Close()
				s.cfg.PublicURL = srv.URL

				home := t.TempDir()
				cmd := exec.Command(filepath.Join(path, "sh"), "-c", "curl -fsSL "+srv.URL+"/v1/install.sh | sh -s -- CODE-1#fp")
				cmd.Env = []string{"HOME=" + home, "PATH=" + path, "INSTALL_DIR=" + filepath.Join(home, "bin")}
				var stdout, stderr strings.Builder
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				err := cmd.Run()
				calls, _ := os.ReadFile(filepath.Join(home, "calls"))
				_, installed := os.Stat(filepath.Join(home, "bin", "daemon"))
				_, tmp := os.Stat(filepath.Join(home, "bin", "daemon.tmp"))
				if c.wantErr != "" {
					if err == nil || !strings.Contains(stderr.String(), c.wantErr) || len(calls) > 0 || installed == nil || tmp == nil {
						t.Fatalf("a swapped download: err %v, calls %q, installed %v, tmp left %v\n%s%s", err, calls, installed == nil, tmp == nil, stdout.String(), stderr.String())
					}
					return
				}
				if err != nil || !strings.Contains(stdout.String(), c.wantOut) || !strings.HasPrefix(string(calls), "pair wss://daemon.example.com CODE-1#fp\n") {
					t.Fatalf("err %v, calls %q\n%s%s", err, calls, stdout.String(), stderr.String())
				}
				if !strings.Contains(string(calls), "setup -install-url "+srv.URL+"\n") {
					t.Fatalf("the script did not end with daemon setup: %q", calls)
				}
				// The daemon started in the background writes to the home too: let it before the home goes.
				for end := time.Now().Add(5 * time.Second); time.Now().Before(end) && !strings.Contains(string(calls), "run\n"); time.Sleep(20 * time.Millisecond) {
					calls, _ = os.ReadFile(filepath.Join(home, "calls"))
				}
			})
		}
	}
}
