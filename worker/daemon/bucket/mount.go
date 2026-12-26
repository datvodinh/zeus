package bucket

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// remote is the rclone remote the mount reads its settings from, in rclone's environment, never in its arguments.
const remote = "zassets"

// Env is rclone's settings for the bucket: the worker's keys stay out of its command line.
func Env(a *pb.BucketAccess) []string {
	k := "RCLONE_CONFIG_" + strings.ToUpper(remote) + "_"
	return []string{
		k + "TYPE=s3", k + "PROVIDER=Other", k + "ENDPOINT=" + a.GetEndpoint(), k + "REGION=" + a.GetRegion(),
		k + "ACCESS_KEY_ID=" + a.GetAccessKey(), k + "SECRET_ACCESS_KEY=" + a.GetSecretKey(), k + "FORCE_PATH_STYLE=true",
		// The keys open the workspace's folder only: rclone must not try to make the bucket.
		k + "NO_CHECK_BUCKET=true",
	}
}

// Args mounts the workspace's assets at dir, read only: nfsmount on macOS, mount (FUSE, WinFsp) elsewhere. Only the
// broker writes the assets; a run's new file goes through its staging folder. The source ends in a slash: a
// worker's key cannot read the folder's own name, and rclone takes an empty folder for a file unless told.
func Args(goos, dir string, a *pb.BucketAccess) []string {
	verb := "mount"
	if goos == "darwin" {
		verb = "nfsmount"
	}
	src := remote + ":" + a.GetBucket() + "/" + strings.TrimSuffix(a.GetPrefix(), "/") + "/"
	return []string{verb, src, dir, "--read-only", "--dir-cache-time", "15s", "--log-level", "NOTICE"}
}

// Mount keeps the bucket mounted at Dir while the daemon runs.
type Mount struct {
	// Dir is the mount point, Bin where rclone is kept, Keys the file that holds this worker's keys.
	Dir, Bin, Keys string
	// Rclone, when set, is the rclone to run in place of the pinned download (tests, and a person's own).
	Rclone string
	// Ask gets this worker's keys from the broker.
	Ask func(ctx context.Context) (*pb.BucketAccess, error)
	Log *slog.Logger

	up atomic.Bool
	// keys takes one ask at a time: each ask ends the keys before it.
	keys sync.Mutex
}

// Up says the mount is running.
func (m *Mount) Up() bool { return m.up.Load() }

// Project is a project's folder in the mount.
func (m *Mount) Project(project string) string { return filepath.Join(m.Dir, project) }

// Run mounts and keeps the mount up until ctx ends. A mount that ends soon after it started three times in a row
// asks for new keys: the ones kept may have been revoked.
func (m *Mount) Run(ctx context.Context) {
	fails := 0
	for ctx.Err() == nil {
		started := time.Now()
		err := m.once(ctx, fails >= 3 && m.keysOlder(2*time.Minute))
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) < 30*time.Second {
			fails++
		} else {
			fails = 0
		}
		wait := min(time.Duration(fails+1)*5*time.Second, 2*time.Minute)
		var we *wire.Error
		if errors.As(err, &we) && we.Code == "unavailable" {
			// A broker with no bucket: ask again now and then, in case it gets one.
			wait = 10 * time.Minute
		} else {
			m.Log.Warn("the bucket mount ended; mounting again", "err", err, "dir", m.Dir)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (m *Mount) once(ctx context.Context, fresh bool) error {
	a, err := m.access(ctx, fresh)
	if err != nil {
		return err
	}
	bin := m.Rclone
	if bin == "" {
		if bin, err = Ensure(ctx, m.Bin); err != nil {
			return err
		}
	}
	drop(ctx, goos(), m.Dir)
	if err := os.MkdirAll(m.Dir, 0o700); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, Args(goos(), m.Dir, a)...)
	cmd.Env = append(os.Environ(), Env(a)...)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 10 * time.Second
	out := &tail{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		return err
	}
	m.up.Store(true)
	defer m.up.Store(false)
	err = cmd.Wait()
	if err != nil && out.String() != "" {
		return errors.New(strings.TrimSpace(out.String()))
	}
	return err
}

// drop takes away what an rclone that was killed left mounted at dir: nobody answers there any more, so the folder can
// neither be read nor mounted over. It comes before any look at the folder, which can hang, and on Windows a mount ends
// with its rclone. Mostly nothing is mounted, and then it fails, which is as good.
func drop(ctx context.Context, goos, dir string) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	switch goos {
	case "windows":
	case "darwin":
		_ = exec.CommandContext(ctx, "umount", "-f", dir).Run()
	default:
		if exec.CommandContext(ctx, "fusermount3", "-uz", dir).Run() != nil {
			_ = exec.CommandContext(ctx, "fusermount", "-uz", dir).Run()
		}
	}
}

// access is the keys kept in Keys, or new ones from the broker when there are none or fresh asks for them.
func (m *Mount) access(ctx context.Context, fresh bool) (*pb.BucketAccess, error) {
	m.keys.Lock()
	defer m.keys.Unlock()
	if !fresh {
		if b, err := os.ReadFile(m.Keys); err == nil {
			var a pb.BucketAccess
			if json.Unmarshal(b, &a) == nil && a.GetAccessKey() != "" {
				return &a, nil
			}
		}
	}
	a, err := m.Ask(ctx)
	if err != nil {
		return nil, err
	}
	b, _ := json.Marshal(a) //nolint:gosec // G117: this worker's own keys, kept 0600 in its state folder
	if err := os.WriteFile(m.Keys, b, 0o600); err != nil {
		return nil, err
	}
	return a, nil
}

// keysOlder says the kept keys were made more than d ago: new keys take a while to work on some S3 servers, and
// asking again ends the ones that were about to.
func (m *Mount) keysOlder(d time.Duration) bool {
	st, err := os.Stat(m.Keys)
	return err != nil || time.Since(st.ModTime()) > d
}

// keysNewer says the kept keys were made less than d ago.
func (m *Mount) keysNewer(d time.Duration) bool { return !m.keysOlder(d) }

// tail keeps the last few KiB rclone printed, for the log line when it ends.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 4096 {
		t.b = t.b[len(t.b)-4096:]
	}
	return len(p), nil
}

func (t *tail) String() string { return string(t.b) }
