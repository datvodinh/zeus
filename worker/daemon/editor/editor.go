// Package editor runs an editor (VS Code's own server) for the person who owns this computer, once they turned one on,
// and joins the connections the broker asks for to it. An editor is a terminal here, so it listens on a unix socket
// or a Windows named pipe that only the daemon's user can open, never on a port.
package editor

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/procgroup"
	"example.com/app/worker/daemon/pushgate"
)

type Config struct {
	// Cmd is the editor server's command, e.g. "code serve-web --accept-server-license-terms", "openvscode-server"
	// or "code-server", as it is now. Empty: this computer offers no editor.
	Cmd func() []string
	// WorkDir is the daemon's work folder: one folder per thread, and projects/<id> for a project's files.
	WorkDir string
	// StartWait is how long a server may take to listen; 0 is two minutes (a first start may fetch the server).
	StartWait time.Duration
	// Dial opens one connection to the broker for the named conn.
	Dial func(ctx context.Context, conn string) (net.Conn, error)
	// Report tells the broker an editor is up, or why it is not.
	Report func(ctx context.Context, r *pb.EditorReport)
	Log    *slog.Logger
	// DataDir is the servers' own settings and extensions folder, the daemon's: never the person's VS Code. Empty
	// leaves the server's default and writes no settings.
	DataDir string
	// Self is the daemon's executable, which git runs for a credential and for the session's hooks.
	Self string
	// Call asks the broker (a credential for a session's tree).
	Call func(ctx context.Context, req *pb.Request) (*pb.Response, error)
	// Broker reaches the broker's daemon port with this computer's certificate: a session's pushes go to its gate.
	Broker func() (*http.Client, string, error)
	// Busy says a thread's agent is running a turn here: its tree is read-only and takes no commit.
	Busy func(thread string) bool
}

// Service is the editors running on this computer, by session.
type Service struct {
	cfg Config
	mu  sync.Mutex
	run map[string]*session
}

type session struct {
	id   string
	dir  string
	sock string
	cmd  *exec.Cmd
	done chan struct{}
	// trees are the threads it opened as a workspace, dirs their folders here; ws is the workspace file.
	trees []*pb.EditorTree
	dirs  map[string]string
	ws    string
	git   *toolsock.Server
	// gate is the proxy git takes a push through to the broker's gate.
	gate     string
	stopGate func()
}

func New(cfg Config) *Service {
	if cfg.StartWait == 0 {
		cfg.StartWait = 2 * time.Minute
	}
	return &Service{cfg: cfg, run: map[string]*session{}}
}

// Available: this computer has an editor turned on and it is there.
func (s *Service) Available() bool { return Offered(s.cfg.Cmd()) }

// Offered is Available for a command, before there is a Service (what the computer says of itself at pairing).
func Offered(cmd []string) bool {
	if len(cmd) == 0 || !Runs(cmd) {
		return false
	}
	_, err := exec.LookPath(cmd[0])
	return err == nil
}

var safeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// folder is what an editor opens: the thread's folder, else the project's files, else the whole work folder. An id
// that is not one names nothing.
func (s *Service) folder(project, thread string) string {
	for _, dir := range []string{thread, filepath.Join("projects", project)} {
		if !safeID.MatchString(filepath.Base(dir)) {
			continue
		}
		p := filepath.Join(s.cfg.WorkDir, dir)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	// The work folder is made with the first run; an editor may come before one.
	_ = os.MkdirAll(s.cfg.WorkDir, 0o700)
	return s.cfg.WorkDir
}

// urlPath is a folder as the editor's page names it in its address: /C:/work on Windows.
func urlPath(p string) string {
	p = filepath.ToSlash(p)
	if filepath.VolumeName(p) != "" {
		return "/" + p
	}
	return p
}

// args are the server's own flags for the socket and the path it is reached under. code-server serves any path as
// it is; VS Code's server and openvscode-server must be told theirs.
func (s *Service) args(cmd []string, sock, base string) (args []string, strip bool) {
	args = append([]string{}, cmd[1:]...)
	if codeServer(cmd) {
		if s.cfg.DataDir != "" {
			args = append(args, "--user-data-dir", s.cfg.DataDir)
		}
		return append(args, "--socket", sock, "--auth", "none"), true
	}
	if s.cfg.DataDir != "" {
		args = append(args, "--server-data-dir", s.cfg.DataDir)
	}
	return append(args, "--socket-path", sock, "--without-connection-token", "--server-base-path", base), false
}

// Start starts an editor for a session and reports it. It returns at once.
func (s *Service) Start(ctx context.Context, st *pb.EditorStart) {
	go func() {
		rep := &pb.EditorReport{Session: st.Session}
		if err := s.start(ctx, st, rep); err != nil {
			rep.Error = err.Error()
			s.Stop(st.Session)
		}
		s.cfg.Report(ctx, rep)
	}()
}

func (s *Service) start(ctx context.Context, st *pb.EditorStart, rep *pb.EditorReport) error {
	cmd := s.cfg.Cmd()
	if !Offered(cmd) {
		return errors.New("this computer has no editor")
	}
	if !safeID.MatchString(st.Session) {
		return errors.New("bad session")
	}
	dir, err := os.MkdirTemp("", "ed-")
	if err != nil {
		return err
	}
	se := &session{id: st.Session, dir: dir, sock: address(dir), done: make(chan struct{})}
	args, strip := s.args(cmd, se.sock, st.BasePath)
	folder := s.folder(st.Project, st.Thread)
	rep.StripBase, rep.Folder = strip, urlPath(folder)
	if err := s.prepare(ctx, cmd, se, st, rep); err != nil {
		se.release()
		return err
	}
	se.cmd = exec.Command(cmd[0], args...) // the computer's own flag, or a command written in settings
	se.cmd.Dir = folder
	if rep.Workspace {
		se.cmd.Dir = s.cfg.WorkDir
		se.cmd.Env = gitEnv(s.cfg.Self, se.git.Path(), filepath.Join(dir, "hooks"), se.gate)
	}
	var out tail
	se.cmd.Stdout, se.cmd.Stderr = &out, &out
	procgroup.Own(se.cmd)
	s.mu.Lock()
	if s.run[st.Session] != nil {
		s.mu.Unlock()
		se.release()
		return errors.New("that editor is already running")
	}
	s.run[st.Session] = se
	s.mu.Unlock()
	// Turned off since it was asked for: whoever turned it off stopped the ones it knew.
	if !s.Available() {
		close(se.done)
		return errors.New("this computer has no editor")
	}
	if err := se.cmd.Start(); err != nil {
		close(se.done)
		return err
	}
	go func() {
		_ = se.cmd.Wait()
		close(se.done)
	}()
	deadline := time.After(s.cfg.StartWait)
	for {
		if c, err := dial(se.sock); err == nil {
			_ = c.Close()
			s.cfg.Log.Info("editor started", "session", st.Session, "folder", rep.Folder)
			return nil
		}
		select {
		case <-se.done:
			return errors.New("the editor stopped: " + out.String())
		case <-deadline:
			return errors.New("the editor did not start in time")
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// Dial joins one connection from the broker to a running editor, until either end closes.
func (s *Service) Dial(ctx context.Context, d *pb.EditorDial) {
	s.mu.Lock()
	se := s.run[d.Session]
	s.mu.Unlock()
	if se == nil {
		return
	}
	go func() {
		local, err := dial(se.sock)
		if err != nil {
			return
		}
		defer func() { _ = local.Close() }()
		dctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		far, err := s.cfg.Dial(dctx, d.Conn)
		cancel()
		if err != nil {
			s.cfg.Log.Warn("editor connection", "err", err)
			return
		}
		defer func() { _ = far.Close() }()
		go func() {
			_, _ = io.Copy(local, far)
			_ = local.Close()
		}()
		_, _ = io.Copy(far, local)
	}()
}

// Stop ends a session's editor and everything it started.
func (s *Service) Stop(id string) {
	s.mu.Lock()
	se := s.run[id]
	delete(s.run, id)
	s.mu.Unlock()
	if se == nil {
		return
	}
	if se.cmd != nil {
		_ = procgroup.Kill(se.cmd)
	}
	se.release()
}

// release closes what a session opened for git and removes its folder.
func (se *session) release() {
	if se.git != nil {
		se.git.Close()
	}
	if se.stopGate != nil {
		se.stopGate()
	}
	_ = os.RemoveAll(se.dir)
}

// prepare writes what a session's editor reads before it starts: the servers' settings, and for trees their
// workspace, the hooks and the socket git asks.
func (s *Service) prepare(ctx context.Context, cmd []string, se *session, st *pb.EditorStart, rep *pb.EditorReport) error {
	if s.cfg.DataDir != "" {
		if err := writeMachineSettings(cmd, s.cfg.DataDir); err != nil {
			return err
		}
	}
	if len(st.Trees) == 0 {
		return nil
	}
	se.trees, se.dirs, se.ws = st.Trees, s.treeDirs(st.Trees), filepath.Join(se.dir, workspaceName)
	if err := writeWorkspace(se.ws, se.trees, se.dirs, s.cfg.Busy); err != nil {
		return err
	}
	git, err := toolsock.Listen(context.WithoutCancel(ctx), filepath.Join(se.dir, "g"), s.handle(se))
	if err != nil {
		return err
	}
	se.git = git
	if err := writeHooks(filepath.Join(se.dir, "hooks"), s.cfg.Self, git.Path()); err != nil {
		return err
	}
	if s.cfg.Broker != nil {
		if se.gate, se.stopGate, err = pushgate.Serve(&pushgate.Forwarder{Broker: s.cfg.Broker}); err != nil {
			return err
		}
	}
	rep.Folder, rep.Workspace = urlPath(se.ws), true
	return nil
}

// TurnChanged is a thread's agent starting or ending a turn: each editor showing its tree rewrites its workspace,
// so the tree is read-only while the agent works and editable again after.
func (s *Service) TurnChanged(thread string) {
	s.mu.Lock()
	var mine []*session
	for _, se := range s.run {
		if _, ok := se.dirs[thread]; ok && se.ws != "" {
			mine = append(mine, se)
		}
	}
	s.mu.Unlock()
	for _, se := range mine {
		if err := writeWorkspace(se.ws, se.trees, se.dirs, s.cfg.Busy); err != nil {
			s.cfg.Log.Warn("editor workspace", "session", se.id, "err", err)
		}
	}
}

// StopAll ends every editor: the daemon stops, or it connects anew and the broker knows none of them any more.
func (s *Service) StopAll() {
	s.mu.Lock()
	ids := make([]string, 0, len(s.run))
	for id := range s.run {
		ids = append(ids, id)
	}
	s.mu.Unlock()
	for _, id := range ids {
		s.Stop(id)
	}
}

// tail keeps the end of what the server printed, to say why it stopped.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > 2000 {
		t.b = t.b[len(t.b)-2000:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.b))
}
