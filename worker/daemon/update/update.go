// Package update is the daemon updating itself from a signed release.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/shared/common"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/procgroup"
	"example.com/app/worker/daemon/link"
)

// Updater takes a signed release the broker offers, swaps it in, and rolls back if the new version does not connect.
type Updater struct {
	dir, self   string
	healthAfter time.Duration
	log         *slog.Logger
	link        *link.Link
	// UnderService: a service manager runs this daemon and starts the binary again when it exits.
	UnderService bool

	// mu guards updating; ready carries a checked release binary to the daemon's run loop.
	mu       sync.Mutex
	updating bool
	ready    chan Release
}

// New makes an updater for the daemon binary at self, with its state in dir.
func New(dir, self string, healthAfter time.Duration, log *slog.Logger, l *link.Link) *Updater {
	return &Updater{dir: dir, self: self, healthAfter: healthAfter, log: log, link: l, ready: make(chan Release, 1)}
}

// Ready delivers a downloaded, checked release to try.
func (d *Updater) Ready() <-chan Release { return d.ready }

// Reset lets the next offer through after a trial that did not take.
func (d *Updater) Reset() {
	d.mu.Lock()
	d.updating = false
	d.mu.Unlock()
}

// ErrUpdated ends Run after a new version took over this machine.
var ErrUpdated = errors.New("updated")

// ErrRestart ends Run under a service manager once the new version proved healthy: the trial is stopped, and the
// manager starts the binary at the same path, which is now the new one. The manager owns the only daemon process.
var ErrRestart = errors.New("updated: the service manager starts the new version")

const trialEnv = "DAEMON_UPDATE_TRIAL"

// OnTrial says that the last version waits for this one to connect, and takes over again when it does not.
func OnTrial() bool { return os.Getenv(trialEnv) != "" }

type release struct {
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
}

// PinReleaseKey keeps the release public key from install time. Later keys never replace it.
func PinReleaseKey(dir, key string) error {
	key = strings.TrimSpace(key)
	if key == "" || ReleaseKey(dir) != nil {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return errors.New("the release key is not an ed25519 public key")
	}
	return os.WriteFile(filepath.Join(dir, "release.pub"), []byte(key+"\n"), 0o600)
}

// ReleaseKey is the pinned release key, or nil when self-update is off.
func ReleaseKey(dir string) ed25519.PublicKey {
	b, err := os.ReadFile(filepath.Join(dir, "release.pub"))
	if err != nil {
		return nil
	}
	k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(k) != ed25519.PublicKeySize {
		return nil
	}
	return k
}

func binaryName() string {
	n := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return n
}

func refused(dir string) []string {
	b, _ := os.ReadFile(filepath.Join(dir, "update-refused"))
	return strings.Fields(string(b))
}

func refuse(dir, version string) {
	_ = os.WriteFile(filepath.Join(dir, "update-refused"), []byte(strings.Join(append(refused(dir), version), "\n")+"\n"), 0o600)
}

// Offer checks an offered release: signed by the pinned key, newer than this daemon, not one that failed here
// before, with a binary for this machine. It downloads and checks that binary, then hands it to Run.
func (d *Updater) Offer(ctx context.Context, u *pb.DaemonUpdate) {
	key := ReleaseKey(d.dir)
	if key == nil {
		d.log.Info("update offered, but self-update is off: no release key was pinned at install")
		return
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(u.Signature)))
	if err != nil || !ed25519.Verify(key, u.Manifest, sig) {
		d.log.Warn("update refused: not signed by the release key")
		return
	}
	var rel release
	if err := json.Unmarshal(u.Manifest, &rel); err != nil {
		d.log.Warn("update refused: unreadable release", "err", err)
		return
	}
	to, ok := common.ParseVersion(rel.Version)
	from, ok2 := common.ParseVersion(common.Version)
	switch {
	case !ok || !ok2:
		d.log.Warn("update refused: not a release version", "from", common.Version, "to", rel.Version)
		return
	case rel.Version == common.Version || to == from:
		return
	case !common.NewerVersion(rel.Version, common.Version):
		d.log.Warn("update refused: refusing to downgrade", "from", common.Version, "to", rel.Version)
		return
	case slices.Contains(refused(d.dir), rel.Version):
		d.log.Info("update skipped: this version failed here before", "version", rel.Version)
		return
	}
	sum := rel.Files[binaryName()]
	if sum == "" {
		d.log.Warn("update refused: no binary for this machine", "version", rel.Version, "want", binaryName())
		return
	}
	d.mu.Lock()
	if d.updating {
		d.mu.Unlock()
		return
	}
	d.updating = true
	d.mu.Unlock()
	path, err := d.fetchBinary(ctx, binaryName(), sum)
	if err != nil {
		d.log.Warn("update refused", "version", rel.Version, "err", err)
		d.mu.Lock()
		d.updating = false
		d.mu.Unlock()
		return
	}
	d.log.Info("update ready", "from", common.Version, "to", rel.Version)
	select {
	case d.ready <- Release{path: path, version: rel.Version}:
	default:
	}
}

func (d *Updater) fetchBinary(ctx context.Context, name, sum string) (string, error) {
	c, base, err := d.link.HTTPClient()
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/download/"+name, nil)
	if err != nil {
		return "", err
	}
	res, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %s", name, res.Status)
	}
	path := d.self + ".new"
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755) //nolint:gosec // G302: the new daemon binary must be executable
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, 512<<20))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(path)
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		_ = os.Remove(path)
		return "", fmt.Errorf("the download does not match the signed release (sha256 %s)", got)
	}
	return path, nil
}

type Release struct {
	path, version string
}

// Trial swaps in the new binary (keeping this one as .old), starts it and waits for its first good hello. If none
// comes within HealthAfter, it stops the new one, puts this binary back and keeps running. That version is never tried
// again here, unless this daemon was stopped or the broker was away meanwhile, which says nothing of the new one.
func (d *Updater) Trial(ctx context.Context, u Release) error {
	self, old := d.self, d.self+".old"
	healthy := filepath.Join(d.dir, "update-healthy")
	_ = os.Remove(healthy)
	d.clear(old)
	if err := os.Rename(self, old); err != nil {
		return fmt.Errorf("keep the current binary: %w", err)
	}
	if err := os.Rename(u.path, self); err != nil {
		_ = os.Rename(old, self)
		return fmt.Errorf("swap in the new binary: %w", err)
	}
	cmd := exec.Command(self, os.Args[1:]...)
	cmd.Env = append(os.Environ(), trialEnv+"="+u.version)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	procgroup.Own(cmd)
	rollback := func(why string, failed bool) error {
		_ = procgroup.Kill(cmd)
		d.clear(self)
		if err := os.Rename(old, self); err != nil {
			return fmt.Errorf("roll back: %w", err)
		}
		if failed {
			refuse(d.dir, u.version)
		}
		d.log.Warn("update rolled back", "version", u.version, "why", why)
		return nil
	}
	if err := cmd.Start(); err != nil {
		return rollback(err.Error(), true)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	var away brokerWatch
	watch, stop := context.WithCancel(ctx)
	defer stop()
	go away.run(watch, d.brokerAnswers)
	deadline := time.After(d.healthAfter)
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if b, err := os.ReadFile(healthy); err == nil && strings.TrimSpace(string(b)) == u.version {
				d.log.Info("updated", "from", common.Version, "to", u.version, "previous", old)
				if !d.UnderService {
					return ErrUpdated
				}
				_ = stopTrial(cmd, exited) // stopped as asked: how it exited says nothing more
				return ErrRestart
			}
		case err := <-exited:
			// A service manager and a shutdown stop both at once, and the trial may be the first to go.
			select {
			case <-ctx.Done():
				return rollback("stopped", false)
			case <-time.After(stopGrace):
			}
			return rollback(fmt.Sprintf("the new version exited: %v", err), true)
		case <-deadline:
			why := "no healthy connection within " + d.healthAfter.String()
			if away.was() {
				return rollback(why+", and the broker was away", false)
			}
			return rollback(why, true)
		case <-ctx.Done():
			return rollback("stopped", false)
		}
	}
}

// stopGrace is how long after the trial's end this daemon may still hear that it is stopped too.
const stopGrace = time.Second

// lostInARow is how many requests in a row without an answer make a broker that is away.
const lostInARow = 3

// probeEvery is the pause between two requests.
var probeEvery = time.Second

// brokerWatch tells a broker that was away during a trial from a line that lost a request.
type brokerWatch struct {
	lost atomic.Int32 // requests in a row without an answer
	long atomic.Bool
}

// was says that the broker was away for a while, or is now that the trial ends.
func (b *brokerWatch) was() bool { return b.long.Load() || b.lost.Load() > 0 }

func (b *brokerWatch) run(ctx context.Context, answers func(context.Context) bool) {
	for ctx.Err() == nil {
		if answers(ctx) {
			b.lost.Store(0)
		} else if ctx.Err() == nil && b.lost.Add(1) >= lostInARow {
			b.long.Store(true)
			return
		}
		select {
		case <-ctx.Done():
		case <-time.After(probeEvery):
		}
	}
}

// brokerAnswers asks for the small file of a download. Any answer will do but one of a proxy that has no broker behind it.
func (d *Updater) brokerAnswers(ctx context.Context) bool {
	c, base, err := d.link.HTTPClient()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/download/release.json", nil)
	if err != nil {
		return false
	}
	res, err := c.Do(req)
	if err != nil {
		return false
	}
	_ = res.Body.Close()
	return res.StatusCode < http.StatusInternalServerError
}

// clear leaves nothing at path. Windows does not let go of the file of a program that runs, and an agent's keeper runs on
// from the version that it was started with: such a file gets a name of its own, and a later update removes it.
func (d *Updater) clear(path string) {
	dir, aside := filepath.Dir(d.self), filepath.Base(d.self)+".old."
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if strings.HasPrefix(f.Name(), aside) {
			_ = os.Remove(filepath.Join(dir, f.Name()))
		}
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		_ = os.Rename(path, filepath.Join(dir, aside+strconv.FormatInt(time.Now().UnixNano(), 36)))
	}
}

// stopTrial asks the trial to stop as a service manager would, then ends what is left of its group: what it started
// and did not stop, or the whole group when it has not stopped within 10 s (Windows has no interrupt to send).
func stopTrial(cmd *exec.Cmd, exited <-chan error) error {
	if cmd.Process.Signal(os.Interrupt) == nil {
		select {
		case err := <-exited:
			_ = procgroup.Kill(cmd)
			return err
		case <-time.After(10 * time.Second):
		}
	}
	_ = procgroup.Kill(cmd)
	return <-exited
}

// MarkHealthy tells the daemon that started this one as a trial that it connected, and reports whether this
// version has taken: what it moved at start (the key files) may go only then, since a rollback runs the old binary.
func (d *Updater) MarkHealthy() bool {
	v := os.Getenv(trialEnv)
	if v == "" {
		return true
	}
	if v != common.Version {
		return false
	}
	return os.WriteFile(filepath.Join(d.dir, "update-healthy"), []byte(v+"\n"), 0o600) == nil
}
