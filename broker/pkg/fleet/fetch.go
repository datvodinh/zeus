package fleet

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/app/shared/common"
)

const (
	// fetchAgain is how soon a broker looks again for a release that is not there or not signed yet.
	fetchAgain = 5 * time.Minute
	// maxBinary is the most one daemon may weigh, and maxManifest the release that names them.
	maxBinary, maxManifest = 512 << 20, 1 << 20
	// fetchTakes is the most time all of a release may take.
	fetchTakes = 30 * time.Minute
)

// FetchedDir is where in the broker's data folder the daemons of its own version go, or "" for a broker that fetches
// none: one that is no release, or has no address to fetch from or no key to check with.
func FetchedDir(data, url, version string, key ed25519.PublicKey) string {
	if _, ok := common.ParseVersion(version); !ok || url == "" || url == "off" || len(key) != ed25519.PublicKeySize {
		return ""
	}
	return filepath.Join(data, "daemon-release", strings.TrimPrefix(version, "v"))
}

// Fetch gets the signed daemons of a broker's own version, so that an upgraded broker has them for its computers.
type Fetch struct {
	cfg     InstallConfig
	url     string
	version string
	again   time.Duration
	client  *http.Client
	logger  *slog.Logger
}

// NewFetch takes the release from url, with {version} in it, into cfg.FetchedDir.
func NewFetch(cfg InstallConfig, url string, logger *slog.Logger) *Fetch {
	return &Fetch{
		cfg: cfg, url: url, version: filepath.Base(cfg.FetchedDir), again: fetchAgain, logger: logger,
		client: &http.Client{Timeout: fetchTakes},
	}
}

// Run fetches the release once it is there, and ends.
func (f *Fetch) Run(ctx context.Context) {
	if f.cfg.FetchedDir == "" {
		return
	}
	f.prune()
	said := ""
	for {
		if f.has() {
			return
		}
		err := f.once(ctx)
		if err == nil {
			f.logger.Info("fetched the signed daemons of this version", "version", f.version)
			return
		}
		if ctx.Err() != nil {
			return
		}
		if err.Error() != said {
			said = err.Error()
			f.logger.Warn("no signed daemons of this version yet, so workers are not updated to it", "version", f.version, "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(f.again):
		}
	}
}

// has says that the broker has a signed release that is at least its own version.
func (f *Fetch) has() bool {
	c := pick(&f.cfg)
	return c.signed && !common.NewerVersion(f.version, c.version)
}

// prune drops what another version of the broker fetched, and what one that was stopped had only begun.
func (f *Fetch) prune() {
	all := filepath.Dir(f.cfg.FetchedDir)
	old, _ := os.ReadDir(all)
	for _, e := range old {
		if e.Name() != f.version {
			_ = os.RemoveAll(filepath.Join(all, e.Name()))
		}
	}
}

// once fetches the release into a folder beside its own, which it becomes only as a whole and checked.
func (f *Fetch) once(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, fetchTakes)
	defer cancel()
	tmp := f.cfg.FetchedDir + ".part"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	for _, name := range []string{"release.json", "release.json.sig"} {
		if err := f.get(ctx, tmp, name, maxManifest); err != nil {
			return err
		}
	}
	manifest, err := os.ReadFile(filepath.Join(tmp, "release.json"))
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(filepath.Join(tmp, "release.json.sig"))
	if err != nil {
		return err
	}
	r, err := readManifest(f.cfg.ReleaseKey, manifest, sig)
	if err != nil {
		return err
	}
	if strings.TrimPrefix(r.Version, "v") != f.version {
		return fmt.Errorf("the release there is %s", r.Version)
	}
	for name := range r.Files {
		if err := f.get(ctx, tmp, name, maxBinary); err != nil {
			return err
		}
	}
	if c := checkSigned(tmp, f.cfg.ReleaseKey, manifest, sig); !c.signed {
		return errors.New(c.why)
	}
	if err := os.RemoveAll(f.cfg.FetchedDir); err != nil {
		return err
	}
	return os.Rename(tmp, f.cfg.FetchedDir)
}

func (f *Fetch) get(ctx context.Context, dir, name string, most int64) error {
	from := strings.TrimRight(strings.ReplaceAll(f.url, "{version}", f.version), "/") + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return err
	}
	res, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", from, res.Status)
	}
	out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(res.Body, most+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > most {
		err = fmt.Errorf("%s is larger than %d bytes", from, most)
	}
	return err
}
