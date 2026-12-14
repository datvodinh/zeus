//go:build !windows

package editor

import (
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// fakeArg makes the test binary an editor server instead of the tests: fakeArg, how it behaves, then the flags the
// service adds. A copy named code-server is one too.
const fakeArg = "editor-fake"

func TestMain(m *testing.M) {
	if len(os.Args) > 5 && os.Args[1] == "editor-hook" {
		// The test binary is the daemon too, for the session's hooks: editor-hook --sock <sock> <hook> <dir>.
		if err := Hook(os.Args[3], os.Args[4], os.Args[5], os.Stdin); err != nil {
			_, _ = os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) > 2 && os.Args[1] == fakeArg {
		fakeEditor(os.Args[2], os.Args[3:])
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeEditor(mode string, flags []string) {
	sock := ""
	for i, f := range flags {
		if (f == "--socket-path" || f == "--socket") && i+1 < len(flags) {
			sock = flags[i+1]
		}
	}
	switch mode {
	case "exit":
		_, _ = os.Stderr.WriteString(strings.Repeat("noise ", 500) + "\nthe license was not accepted\n")
		os.Exit(1)
	case "hang":
		time.Sleep(5 * time.Minute)
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		os.Exit(1)
	}
	cwd, _ := os.Getwd()
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = c.Close() }()
			buf := make([]byte, 1024)
			n, err := c.Read(buf)
			if err != nil {
				return
			}
			_, _ = c.Write([]byte(strings.Join(flags, " ") + "\n" + cwd + "\n" + strings.ToUpper(string(buf[:n]))))
		}()
	}
}

// harness is an editor service whose reports and broker connections the test holds.
type harness struct {
	s       *Service
	reports chan *pb.EditorReport
	far     chan net.Conn
	dialed  chan string
}

func newHarness(t *testing.T, cmd []string, wait time.Duration) *harness {
	t.Helper()
	h := &harness{reports: make(chan *pb.EditorReport, 8), far: make(chan net.Conn, 8), dialed: make(chan string, 8)}
	h.s = New(Config{
		Cmd: cmd, WorkDir: filepath.Join(t.TempDir(), "work"), StartWait: wait, Log: slog.New(slog.DiscardHandler),
		Report: func(_ context.Context, r *pb.EditorReport) { h.reports <- r },
		Dial: func(_ context.Context, conn string) (net.Conn, error) {
			h.dialed <- conn
			if conn == "refused" {
				return nil, io.ErrClosedPipe
			}
			near, far := net.Pipe()
			h.far <- far
			return near, nil
		},
	})
	t.Cleanup(h.s.StopAll)
	return h
}

func (h *harness) report(t *testing.T) *pb.EditorReport {
	t.Helper()
	select {
	case r := <-h.reports:
		return r
	case <-time.After(60 * time.Second):
		t.Fatal("the editor was never reported")
		return nil
	}
}

func fake(mode string) []string { return []string{os.Args[0], fakeArg, mode} }

func TestOfferedNeedsACommandThatIsInstalled(t *testing.T) {
	t.Parallel()
	if Offered(nil) || Offered([]string{}) {
		t.Error("no command counts as an editor")
	}
	if Offered([]string{filepath.Join(t.TempDir(), "code-server")}) {
		t.Error("a command that is not installed counts as an editor")
	}
	if !Offered(fake("ok")) || !New(Config{Cmd: fake("ok")}).Available() {
		t.Error("an installed command does not count as an editor")
	}
}

func TestFolderIsTheThreadsThenTheProjectsThenTheWorkFolder(t *testing.T) {
	t.Parallel()
	work := filepath.Join(t.TempDir(), "work")
	s := New(Config{WorkDir: work})
	if got := s.folder("prj_1", "th_1"); got != work {
		t.Fatalf("with nothing there yet the folder is %q", got)
	}
	if st, err := os.Stat(work); err != nil || !st.IsDir() {
		t.Fatal("the work folder was not made for an editor that comes before a run")
	}
	for _, d := range []string{"projects/prj_1", "th_1", "th_2/sub", "projects/prj_2"} {
		if err := os.MkdirAll(filepath.Join(work, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(work, "th_file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ project, thread, want string }{
		{"prj_1", "th_1", filepath.Join(work, "th_1")},
		{"prj_1", "th_unknown", filepath.Join(work, "projects", "prj_1")},
		{"prj_1", "", filepath.Join(work, "projects", "prj_1")},
		{"", "th_1", filepath.Join(work, "th_1")},
		{"prj_unknown", "th_unknown", work},
		{"prj_1", "th_file", filepath.Join(work, "projects", "prj_1")},
		{"..", "..", work},
		{"prj 2", "th.1", work},
		{strings.Repeat("p", 65), strings.Repeat("t", 65), work},
	}
	for _, c := range cases {
		if got := s.folder(c.project, c.thread); got != c.want {
			t.Errorf("folder(%q, %q) = %q, want %q", c.project, c.thread, got, c.want)
		}
	}
}

func TestArgsTellEachServerItsSocketInItsOwnWay(t *testing.T) {
	t.Parallel()
	vs := New(Config{Cmd: []string{"/usr/bin/code", "serve-web", "--accept-server-license-terms"}})
	args, strip := vs.args("/tmp/ed-1/s", "/e/abc")
	want := []string{"serve-web", "--accept-server-license-terms", "--socket-path", "/tmp/ed-1/s", "--without-connection-token", "--server-base-path", "/e/abc"}
	if strip || !slices.Equal(args, want) {
		t.Errorf("VS Code's server: %v, strip %v", args, strip)
	}
	for _, bin := range []string{"/opt/code-server", "code-server.exe"} {
		cs := New(Config{Cmd: []string{bin, "--disable-telemetry"}})
		args, strip = cs.args("/tmp/ed-1/s", "/e/abc")
		if !strip || !slices.Equal(args, []string{"--disable-telemetry", "--socket", "/tmp/ed-1/s", "--auth", "none"}) {
			t.Errorf("%s: %v, strip %v", bin, args, strip)
		}
	}
	if len(vs.cfg.Cmd) != 3 {
		t.Error("args changed the configured command")
	}
}

func TestStartRunsTheEditorInTheThreadsFolderAndJoinsConnectionsToIt(t *testing.T) {
	t.Parallel()
	h := newHarness(t, fake("ok"), time.Minute)
	thread := filepath.Join(h.s.cfg.WorkDir, "th_1")
	if err := os.MkdirAll(thread, 0o700); err != nil {
		t.Fatal(err)
	}
	h.s.Start(t.Context(), &pb.EditorStart{Session: "ses_1", Thread: "th_1", BasePath: "/e/ses_1"})
	rep := h.report(t)
	if rep.GetError() != "" || rep.GetSession() != "ses_1" || rep.GetFolder() != thread || rep.GetStripBase() {
		t.Fatalf("report = %v", rep)
	}
	h.s.Dial(t.Context(), &pb.EditorDial{Session: "ses_1", Conn: "conn_7"})
	if got := <-h.dialed; got != "conn_7" {
		t.Fatalf("the broker was dialed for %q", got)
	}
	far := <-h.far
	_ = far.SetDeadline(time.Now().Add(30 * time.Second))
	if _, err := far.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	n, err := far.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(buf[:n]), "\n")
	if len(lines) != 3 || lines[2] != "HELLO" {
		t.Fatalf("through the joined connection came %q", buf[:n])
	}
	if !strings.HasSuffix(lines[0], "--without-connection-token --server-base-path /e/ses_1") {
		t.Errorf("the editor ran with %q", lines[0])
	}
	if got, _ := filepath.EvalSymlinks(lines[1]); got != mustEval(t, thread) {
		t.Errorf("the editor ran in %q, want the thread's folder", lines[1])
	}
	sock := h.s.run["ses_1"].sock
	if st, err := os.Stat(filepath.Dir(sock)); err != nil || st.Mode().Perm() != 0o700 {
		t.Errorf("the socket's folder is open to others: %v", st.Mode())
	}
	h.s.Stop("ses_1")
	if _, err := os.Stat(filepath.Dir(sock)); err == nil {
		t.Error("the stopped editor's socket folder is still there")
	}
	if _, err := far.Read(buf); err == nil {
		t.Error("the connection outlived its editor")
	}
	h.s.Dial(t.Context(), &pb.EditorDial{Session: "ses_1", Conn: "conn_8"})
	h.s.Stop("ses_1")
	select {
	case c := <-h.dialed:
		t.Fatalf("a stopped editor dialed the broker for %q", c)
	case <-time.After(100 * time.Millisecond):
	}
}

func mustEval(t *testing.T, p string) string {
	t.Helper()
	out, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestACodeServerIsReachedUnderAnyPath(t *testing.T) {
	t.Parallel()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "code-server")
	if err := os.Symlink(self, bin); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, []string{bin, fakeArg, "ok"}, time.Minute)
	h.s.Start(t.Context(), &pb.EditorStart{Session: "ses_1", BasePath: "/e/ses_1"})
	if rep := h.report(t); rep.GetError() != "" || !rep.GetStripBase() || rep.GetFolder() != h.s.cfg.WorkDir {
		t.Fatalf("report = %v", rep)
	}
}

func TestStartRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		cmd     []string
		session string
		wait    time.Duration
		want    string
	}{
		{"no editor on this computer", nil, "ses_1", time.Minute, "this computer has no editor"},
		{"a session id that is a path", fake("ok"), "../ses_1", time.Minute, "bad session"},
		{"an empty session id", fake("ok"), "", time.Minute, "bad session"},
		{"an editor that exits", fake("exit"), "ses_1", time.Minute, "the license was not accepted"},
		{"an editor that never listens", fake("hang"), "ses_1", 300 * time.Millisecond, "the editor did not start in time"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t, c.cmd, c.wait)
			h.s.Start(t.Context(), &pb.EditorStart{Session: c.session})
			rep := h.report(t)
			if !strings.HasSuffix(rep.GetError(), c.want) || rep.GetSession() != c.session {
				t.Fatalf("report = %.200v, want the error %q", rep, c.want)
			}
			if len(rep.GetError()) > 2100 {
				t.Fatalf("the error carries %d bytes of the editor's output", len(rep.GetError()))
			}
			h.s.mu.Lock()
			n := len(h.s.run)
			h.s.mu.Unlock()
			if n != 0 {
				t.Fatal("an editor that did not start is still kept")
			}
		})
	}
}

func TestStartGivesUpWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	h := newHarness(t, fake("hang"), time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	h.s.Start(ctx, &pb.EditorStart{Session: "ses_1"})
	cancel()
	if rep := h.report(t); rep.GetError() != context.Canceled.Error() {
		t.Fatalf("report = %v", rep)
	}
}

func TestASecondStartOfASessionIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarness(t, fake("ok"), time.Minute)
	h.s.Start(t.Context(), &pb.EditorStart{Session: "ses_1"})
	if rep := h.report(t); rep.GetError() != "" {
		t.Fatalf("report = %v", rep)
	}
	h.s.Start(t.Context(), &pb.EditorStart{Session: "ses_1"})
	if rep := h.report(t); rep.GetError() != "that editor is already running" {
		t.Fatalf("the second start reported %v", rep)
	}
}

func TestAConnectionTheBrokerRefusesLeavesTheEditorRunning(t *testing.T) {
	t.Parallel()
	h := newHarness(t, fake("ok"), time.Minute)
	h.s.Start(t.Context(), &pb.EditorStart{Session: "ses_1"})
	if rep := h.report(t); rep.GetError() != "" {
		t.Fatalf("report = %v", rep)
	}
	h.s.Dial(t.Context(), &pb.EditorDial{Session: "ses_1", Conn: "refused"})
	<-h.dialed
	h.s.Dial(t.Context(), &pb.EditorDial{Session: "ses_1", Conn: "conn_2"})
	<-h.dialed
	far := <-h.far
	_ = far.SetDeadline(time.Now().Add(30 * time.Second))
	if _, err := far.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if n, err := far.Read(make([]byte, 4096)); err != nil || n == 0 {
		t.Fatalf("the editor no longer answers: %v", err)
	}
}

func TestStopAllEndsEveryEditor(t *testing.T) {
	t.Parallel()
	h := newHarness(t, fake("ok"), time.Minute)
	for _, id := range []string{"ses_1", "ses_2"} {
		h.s.Start(t.Context(), &pb.EditorStart{Session: id})
	}
	var done []chan struct{}
	for range 2 {
		if rep := h.report(t); rep.GetError() != "" {
			t.Fatalf("report = %v", rep)
		}
	}
	h.s.mu.Lock()
	for _, se := range h.s.run {
		done = append(done, se.done)
	}
	h.s.mu.Unlock()
	h.s.StopAll()
	for _, d := range done {
		select {
		case <-d:
		case <-time.After(30 * time.Second):
			t.Fatal("an editor's process is still running after StopAll")
		}
	}
	h.s.Stop("never-started")
}

func TestTailKeepsTheEndOfWhatTheServerPrinted(t *testing.T) {
	t.Parallel()
	var tl tail
	if tl.String() != "" {
		t.Fatal("an empty tail is not empty")
	}
	for range 100 {
		if n, err := tl.Write([]byte(strings.Repeat("a", 99) + "\n")); n != 100 || err != nil {
			t.Fatalf("Write = %d, %v", n, err)
		}
	}
	_, _ = tl.Write([]byte("  the last line \n"))
	got := tl.String()
	if len(got) > 2000 || !strings.HasSuffix(got, "the last line") {
		t.Fatalf("tail = %d bytes ending %q", len(got), got[max(0, len(got)-20):])
	}
	_, _ = tl.Write([]byte(strings.Repeat("z", 1<<20)))
	if got := tl.String(); len(got) != 2000 || strings.Trim(got, "z") != "" {
		t.Fatalf("after a megabyte the tail holds %d bytes", len(got))
	}
}
