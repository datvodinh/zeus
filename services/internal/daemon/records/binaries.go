package records

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/ulikunitz/xz"
)

// pgVersion is the Postgres the daemon runs. Changing the major version needs a move of the data folder first.
const pgVersion = "17.12.0"

// source is where the builds come from: the embedded-postgres-binaries project's releases on Maven Central.
const source = "https://repo1.maven.org/maven2/io/zonky/test/postgres"

// pins are the SHA-256 of each build's archive. Nothing that does not match is unpacked.
var pins = map[string]struct{ name, sum string }{
	"linux/amd64":   {"linux-amd64", "7a8951dc117490f2d4161600836c8b1055306aff86e0a472aad55457651e5cbd"},
	"linux/arm64":   {"linux-arm64v8", "b1b880df7027b711852b6fb64d8ceb4d149e1d02bc5fc7665b6af881c64d0fdc"},
	"darwin/amd64":  {"darwin-amd64", "aa639f96ffc1358a6191364835d93a8739289cee01d95ff1eab54ffe365625a8"},
	"darwin/arm64":  {"darwin-arm64v8", "31fcf0b329fa909e050c1bc615bdb0fd6180add1043c2612f5acd5a086449c0b"},
	"windows/amd64": {"windows-amd64", "bebadbe868ed53adb1c12033a381e41005915205ea9fedaa2349f5467fa7016b"},
}

// The archive is about 15 to 60 MB and unpacks to under 300 MB; anything far past that is not what was pinned.
const (
	maxArchive  = 200 << 20
	maxUnpacked = 1 << 30
)

// binaries is the folder with initdb, pg_ctl and postgres, downloading and unpacking the pinned build on first use.
func binaries(ctx context.Context, cache string, log *slog.Logger) (string, error) {
	pin, ok := pins[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return "", fmt.Errorf("no Postgres build for %s on %s: give the daemon one with -records-bin", runtime.GOOS, runtime.GOARCH)
	}
	if cache == "" {
		c, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		cache = filepath.Join(c, "app-daemon")
	}
	root := filepath.Join(cache, "postgres-"+pgVersion+"-"+pin.name)
	if _, err := os.Stat(filepath.Join(root, "bin")); err == nil {
		return filepath.Join(root, "bin"), nil
	}
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return "", err
	}
	log.Info("downloading Postgres", "version", pgVersion)
	name := "embedded-postgres-binaries-" + pin.name
	jar, err := fetch(ctx, source+"/"+name+"/"+pgVersion+"/"+name+"-"+pgVersion+".jar")
	if err != nil {
		return "", err
	}
	if sum := sha256.Sum256(jar); hex.EncodeToString(sum[:]) != pin.sum {
		return "", errors.New("the Postgres download is not the pinned build")
	}
	tmp, err := os.MkdirTemp(cache, "postgres-*.tmp")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := unpack(jar, tmp); err != nil {
		return "", err
	}
	// Another daemon may have unpacked it meanwhile: either copy will do.
	if err := os.Rename(tmp, root); err != nil {
		if _, serr := os.Stat(filepath.Join(root, "bin")); serr != nil {
			return "", err
		}
	}
	return filepath.Join(root, "bin"), nil
}

// fetch downloads the archive, trying again when the host asks to slow down.
func fetch(ctx context.Context, url string) ([]byte, error) {
	var last error
	for try := range 4 {
		if try > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(try) * 15 * time.Second):
			}
		}
		b, retry, err := fetchOnce(ctx, url)
		if err == nil {
			return b, nil
		}
		if last = err; !retry {
			break
		}
	}
	return nil, last
}

func fetchOnce(ctx context.Context, url string) (body []byte, retry bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, false, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500, fmt.Errorf("download Postgres: %s", res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxArchive+1))
	if err != nil {
		return nil, true, err
	}
	if len(b) > maxArchive {
		return nil, false, errors.New("the Postgres download is too large")
	}
	return b, false, nil
}

// unpack writes the build's files under dir. The archive is a zip that holds one .txz.
func unpack(jar []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, ".txz") {
			return unpackBuild(f, dir)
		}
	}
	return errors.New("the Postgres download holds no build")
}

func unpackBuild(f *zip.File, dir string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()
	xr, err := xz.NewReader(rc)
	if err != nil {
		return err
	}
	return untar(tar.NewReader(io.LimitReader(xr, maxUnpacked)), dir)
}

func untar(tr *tar.Reader, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(filepath.FromSlash(h.Name))
		if !filepath.IsLocal(name) {
			return fmt.Errorf("the Postgres build has a file outside its folder: %s", h.Name)
		}
		if d := filepath.Dir(name); d != "." {
			if err := root.MkdirAll(d, 0o700); err != nil {
				return err
			}
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0o700); err != nil {
				return err
			}
		case tar.TypeSymlink:
			// Libraries link to their versioned names beside them; a link that leaves the folder is refused.
			if !filepath.IsLocal(filepath.Join(filepath.Dir(name), filepath.FromSlash(h.Linkname))) {
				return fmt.Errorf("the Postgres build has a link outside its folder: %s", h.Name)
			}
			if err := root.Symlink(h.Linkname, name); err != nil {
				return err
			}
		case tar.TypeReg:
			mode := os.FileMode(0o600)
			if h.FileInfo().Mode()&0o100 != 0 {
				mode = 0o700
			}
			f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
			if err != nil {
				return err
			}
			_, cerr := io.Copy(f, tr)
			if err := errors.Join(cerr, f.Close()); err != nil {
				return err
			}
		}
	}
}
