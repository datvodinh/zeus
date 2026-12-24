package editor

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// knockArg makes the test binary somebody else on this computer, who tries to open each pipe given and says so in
// the file that comes first.
const knockArg = "editor-knock"

func init() {
	if len(os.Args) < 4 || os.Args[1] != knockArg {
		return
	}
	var said strings.Builder
	for _, p := range os.Args[3:] {
		if c, err := dial(p); err == nil {
			_ = c.Close()
			said.WriteString("opened " + p + "\n")
		} else {
			said.WriteString("refused " + p + ": " + err.Error() + "\n")
		}
	}
	_ = os.WriteFile(os.Args[2], []byte(said.String()), 0o600)
	os.Exit(0)
}

// VS Code's own server, as the daemon runs it on Windows (native.yml, editor-windows): a browser that the broker joins
// to it shows the thread's folder and a workspace of trees, and another account of the computer cannot open its pipes.
func TestRealEditor(t *testing.T) {
	name, password := os.Getenv("REAL_EDITOR"), os.Getenv("EDITOR_OTHER_PASSWORD")
	if name == "" || password == "" {
		t.Skip("REAL_EDITOR and EDITOR_OTHER_PASSWORD name an editor and another account's password")
	}
	// The runner's temporary folder has a short name (RUNNER~1), which no worker's folder has.
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(tmp, "work")
	tree := filepath.Join(work, "th_1")
	if err := os.MkdirAll(tree, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tree, "only-in-this-tree.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	joined := make(chan net.Conn)
	reports := make(chan *pb.EditorReport, 2)
	s := New(Config{
		Cmd: func() []string { return []string{name, "serve-web", "--accept-server-license-terms"} }, WorkDir: work,
		DataDir: filepath.Join(t.TempDir(), "data"), Self: os.Args[0], Log: slog.New(slog.DiscardHandler),
		Report: func(_ context.Context, r *pb.EditorReport) { reports <- r },
		Dial: func(context.Context, string) (net.Conn, error) {
			near, far := net.Pipe()
			joined <- far
			return near, nil
		},
	})
	t.Cleanup(s.StopAll)
	for session, st := range map[string]*pb.EditorStart{
		"ses_folder": {Thread: "th_1"},
		"ses_trees":  {Trees: []*pb.EditorTree{{Thread: "th_1", Title: "Fix login"}}},
	} {
		st.Session, st.BasePath = session, "/e/"+session
		s.Start(t.Context(), st)
		rep := <-reports
		if rep.Error != "" {
			t.Fatalf("%s: %s", session, rep.Error)
		}
		at := serve(t, s, session, joined) + st.BasePath + "/"
		ready(t, at)
		pipes := editorPipes(t, s, session)
		if said := knock(t, password, pipes); strings.Contains(said, "opened") || strings.Count(said, "refused") != len(pipes) {
			t.Fatalf("another account of this computer: %s", said)
		}
		for _, p := range pipes {
			c, err := dial(p)
			if err != nil {
				t.Fatalf("the daemon's own user is refused at %s: %v", p, err)
			}
			_ = c.Close()
		}
		query, want := "?folder="+url.QueryEscape(rep.Folder), "only-in-this-tree.txt"
		if rep.Workspace {
			query, want = "?workspace="+url.QueryEscape(rep.Folder), "Fix login"
		}
		shows(t, filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"), at+query, want)
		s.Stop(session)
		gone(t, pipes)
	}
}

// gone waits until none of a stopped editor's pipes can be opened: Windows ends a killed process a moment later.
func gone(t *testing.T, pipes []string) {
	t.Helper()
	from := time.Now()
	for _, p := range pipes {
		for {
			c, err := dial(p)
			if err != nil {
				break
			}
			_ = c.Close()
			if time.Since(from) > 15*time.Second {
				out, _ := exec.Command("pwsh", "-NoProfile", "-NonInteractive", "-Command", `Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -match 'serve-web|server-main' } | Format-List ProcessId,ParentProcessId,CreationDate,CommandLine`).CombinedOutput()
				t.Fatalf("a stopped editor still listens at %s:\n%s", p, out)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	t.Logf("the stopped editor's %d pipes were gone after %s", len(pipes), time.Since(from))
}

// serve joins each connection of a browser to the session's editor, as the broker does, and returns its address.
func serve(t *testing.T, s *Service, session string, joined <-chan net.Conn) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.Dial(t.Context(), &pb.EditorDial{Session: session, Conn: "c"})
			far := <-joined
			go func() { _, _ = io.Copy(far, c); _ = far.Close() }()
			go func() { _, _ = io.Copy(c, far); _ = c.Close() }()
		}
	}()
	return "http://" + ln.Addr().String()
}

// ready waits for the workbench: the first start fetches the server and answers 202 until it is there.
func ready(t *testing.T, at string) {
	t.Helper()
	last := ""
	for end := time.Now().Add(5 * time.Minute); time.Now().Before(end); time.Sleep(time.Second) {
		res, err := http.Get(at) //nolint:noctx // a test's own address
		if err != nil {
			last = err.Error()
			continue
		}
		_ = res.Body.Close()
		if last = res.Status; res.StatusCode == http.StatusOK {
			return
		}
	}
	t.Fatalf("the workbench never came: %s", last)
}

// editorPipes are the session's own pipe, then the ones VS Code's server opened for itself.
func editorPipes(t *testing.T, s *Service, session string) []string {
	t.Helper()
	out, err := exec.Command("pwsh", "-NoProfile", "-NonInteractive", "-Command", `[IO.Directory]::GetFiles('\\.\pipe\') -match '\\code-'`).Output()
	if err != nil {
		t.Fatal(err)
	}
	inner := strings.Fields(string(out))
	if len(inner) == 0 {
		t.Fatal("VS Code's server has no pipe of its own any more: see what it listens on now")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{s.run[session].sock}, inner...)
}

// knock tries the pipes as the account editor-other, from a folder it can enter.
func knock(t *testing.T, password string, pipes []string) string {
	t.Helper()
	dir, err := os.MkdirTemp(os.Getenv("PUBLIC"), "knock-") //nolint:usetesting // the other account cannot enter t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	exe, said := filepath.Join(dir, "knock.exe"), filepath.Join(dir, "said.txt")
	b, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, b, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("icacls", dir, "/grant", "editor-other:(OI)(CI)M").CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v\n%s", err, out)
	}
	// PowerShell 7, as the job's own shell: the older one cannot load its modules from there, and asks for a password.
	ctx, stop := context.WithTimeout(t.Context(), time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, "pwsh", "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference = "Stop"
$p = ConvertTo-SecureString $env:EDITOR_OTHER_PASSWORD -AsPlainText -Force
$c = New-Object pscredential("$env:COMPUTERNAME\editor-other", $p)
Start-Process -Wait -FilePath $env:KNOCK -WorkingDirectory (Split-Path $env:KNOCK) -Credential $c -ArgumentList ($env:KNOCK_ARGS -split ' ')`)
	c.Env = append(os.Environ(), "EDITOR_OTHER_PASSWORD="+password, "KNOCK="+exe, "KNOCK_ARGS="+strings.Join(append([]string{knockArg, said}, pipes...), " "))
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("run as editor-other: %v\n%s", err, out)
	}
	got, err := os.ReadFile(said)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}
