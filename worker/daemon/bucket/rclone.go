// Package bucket mounts the workspace's assets from the broker's bucket with a pinned, checked rclone and this
// worker's own keys (D18, D19), so an agent writes a binary to a plain path. FUSE on Linux, NFS on macOS (no
// kernel extension), WinFsp on Windows.
package bucket

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"time"
)

// Version is the rclone this daemon runs.
const Version = "v1.76.1"

// sums are the SHA-256 of each release archive, from rclone's SHA256SUMS for Version.
var sums = map[string]string{
	"linux-amd64":   "76e009a1d5d9325eeec3f9e0f6140c48f7b06a8cc66cec4d8ce8f1024ffa6c31",
	"linux-arm64":   "3eef4b7ed3f71f9d8c37ab63939caafb35f61441819bb91c53b4ce5c1181c698",
	"osx-amd64":     "e87e6578a46f1f4fc6c47f06cc998b738c6ef4499ead8409f1a85fef63386213",
	"osx-arm64":     "f8a11796fca19cf93e8f2ea9975c63ce976b48975af3f3ccf734441479eac292",
	"windows-amd64": "dd427474e0cdb8bf1461c742340c893f153ec7bede92e5c1c80659248ec1dfa8",
	"windows-arm64": "66b5f01604aa913284689a6b0c1111523c4d8317d47650232cf995a9fe50f805",
}

// platform is rclone's name for an OS and architecture.
func platform(goos, goarch string) string {
	if goos == "darwin" {
		goos = "osx"
	}
	return goos + "-" + goarch
}

// Downloads is where release archives come from; tests point it elsewhere.
var Downloads = "https://downloads.rclone.org"

// Ensure is the path of the pinned rclone under dir, downloaded and checked first when it is not there.
func Ensure(ctx context.Context, dir string) (string, error) {
	plat := platform(runtime.GOOS, runtime.GOARCH)
	sum, ok := sums[plat]
	if !ok {
		return "", fmt.Errorf("no rclone for %s", plat)
	}
	exe := "rclone"
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	bin := filepath.Join(dir, "rclone-"+Version, exe)
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	name := "rclone-" + Version + "-" + plat
	archive, err := fetch(ctx, Downloads+"/"+Version+"/"+name+".zip")
	if err != nil {
		return "", err
	}
	if h := sha256.Sum256(archive); hex.EncodeToString(h[:]) != sum {
		return "", fmt.Errorf("rclone %s: the download's SHA-256 is not the pinned one", name)
	}
	body, err := unzip(archive, path.Join(name, exe))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
		return "", err
	}
	tmp := fmt.Sprintf("%s.%d.part", bin, os.Getpid())
	if err := os.WriteFile(tmp, body, 0o700); err != nil { //nolint:gosec // G306: an executable the daemon runs
		return "", err
	}
	return bin, os.Rename(tmp, bin)
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rclone download: %s", res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 200<<20))
}

func unzip(archive []byte, name string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 200<<20))
		_ = rc.Close()
		return b, err
	}
	return nil, errors.New("rclone is not in the archive")
}
