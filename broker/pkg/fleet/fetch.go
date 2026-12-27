package fleet

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"example.com/app/shared/common"
)

const (
	// fetchAgain is how soon a broker looks again for a release that is not there or not signed yet.
	fetchAgain = 5 * time.Minute
	// wrongAgain is how long a release whose daemons are not the signed ones is not downloaded once more, unless it is
	// signed again.
	wrongAgain = time.Hour
	// maxBinary is the most one daemon may weigh, and maxManifest the release that names them.
	maxBinary, maxManifest = 512 << 20, 1 << 20
	// fetchTakes is the most time all of a release may take.
	fetchTakes = 30 * time.Minute
)

// ReleaseURL is where a broker that checks releases with key fetches its own from: the address given, else the one built
// in. That one has releases signed with the key built in alone, so a broker with a key of its own has no use for it.
func ReleaseURL(given, key string) string {
	if given == "" && strings.TrimSpace(key) == common.ReleaseKey {
		return common.ReleaseURL
	}
	return given
}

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
	// wrong is a signed manifest whose binaries were not the ones there at wrongAt.
	wrong   string
	wrongAt time.Time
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

// once fetches the release into a folder beside its own, which it becomes only as a whole and checked. What it has of a
// release that broke off stays there for the next time.
func (f *Fetch) once(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, fetchTakes)
	defer cancel()
	manifest, err := f.read(ctx, "release.json")
	if err != nil {
		return err
	}
	sig, err := f.read(ctx, "release.json.sig")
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
	if string(manifest) == f.wrong && time.Since(f.wrongAt) < wrongAgain {
		return errors.New("the daemons there do not match the signed release: sign them again")
	}
	tmp := f.cfg.FetchedDir + ".part"
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(r.Files)) {
		if err := f.binary(ctx, filepath.Join(tmp, name), name, r.Files[name]); err != nil {
			if errors.Is(err, errOther) {
				f.wrong, f.wrongAt = string(manifest), time.Now()
				_ = os.RemoveAll(tmp)
			}
			return err
		}
	}
	for name, b := range map[string][]byte{"release.json": manifest, "release.json.sig": sig} {
		if err := os.WriteFile(filepath.Join(tmp, name), b, 0o600); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(f.cfg.FetchedDir); err != nil {
		return err
	}
	return os.Rename(tmp, f.cfg.FetchedDir)
}

var errOther = errors.New("does not match the signed release")

// binary puts one binary at path, unless it is there from before.
func (f *Fetch) binary(ctx context.Context, path, name, sum string) error {
	if got, err := fileSum(path); err == nil && strings.EqualFold(got, sum) {
		return nil
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	err = f.get(ctx, out, name, maxBinary)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if got, err := fileSum(path); err != nil {
		return err
	} else if !strings.EqualFold(got, sum) {
		return fmt.Errorf("%s %w", name, errOther)
	}
	return nil
}

func (f *Fetch) read(ctx context.Context, name string) ([]byte, error) {
	var b bytes.Buffer
	err := f.get(ctx, &b, name, maxManifest)
	return b.Bytes(), err
}

func (f *Fetch) get(ctx context.Context, out io.Writer, name string, most int64) error {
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
	n, err := io.Copy(out, io.LimitReader(res.Body, most+1))
	if err == nil && n > most {
		err = fmt.Errorf("%s is larger than %d bytes", from, most)
	}
	return err
}
