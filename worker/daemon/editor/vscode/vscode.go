// Package vscode installs VS Code's own command for the daemon: one program from Microsoft that serves the editor. It
// goes in the daemon's folder and needs no administrator and no PATH. Only a person's choice installs it.
package vscode

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Downloads is Microsoft's own update service.
const Downloads = "https://update.code.visualstudio.com"

// The archive is about 5 MB and holds one program of about 10 MB.
const (
	maxArchive = 100 << 20
	maxProgram = 300 << 20
)

// CLI is VS Code's command as the daemon installs it.
type CLI struct {
	// Dir is the folder it goes in, From the update service it comes from.
	Dir, From string
}

// builds are Microsoft's names for the systems it builds the command for. The Alpine one is linked statically, so it
// runs on every Linux.
var builds = map[string]string{
	"windows/amd64": "cli-win32-x64", "windows/arm64": "cli-win32-arm64",
	"darwin/amd64": "cli-darwin-x64", "darwin/arm64": "cli-darwin-arm64",
	"linux/amd64": "cli-alpine-x64", "linux/arm64": "cli-alpine-arm64",
}

// Runs says whether Microsoft builds the command for this system.
func (c *CLI) Runs() bool { return builds[runtime.GOOS+"/"+runtime.GOARCH] != "" }

// Path is where the command is once installed.
func (c *CLI) Path() string { return filepath.Join(c.Dir, program()) }

// Installed says whether the command is there.
func (c *CLI) Installed() bool {
	st, err := os.Stat(c.Path())
	return err == nil && st.Mode().IsRegular()
}

func program() string {
	if runtime.GOOS == "windows" {
		return "code.exe"
	}
	return "code"
}

// Install downloads the newest command, checks it against the SHA-256 the update service gives, and puts it at Path.
func (c *CLI) Install(ctx context.Context) error {
	build := builds[runtime.GOOS+"/"+runtime.GOARCH]
	if build == "" {
		return fmt.Errorf("there is no VS Code for %s on %s", runtime.GOOS, runtime.GOARCH)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	about, err := fetch(ctx, c.From+"/api/update/"+build+"/stable/latest", 1<<20)
	if err != nil {
		return err
	}
	var newest struct {
		URL string `json:"url"`
		Sum string `json:"sha256hash"`
	}
	if err := json.Unmarshal(about, &newest); err != nil || newest.Sum == "" {
		return errors.New("the update service named no download")
	}
	if u, err := url.Parse(newest.URL); err != nil || (u.Scheme != "https" && !strings.HasPrefix(c.From, "http://")) {
		return errors.New("the update service named a download that is not over https")
	}
	archive, err := fetch(ctx, newest.URL, maxArchive)
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(archive); !strings.EqualFold(hex.EncodeToString(sum[:]), newest.Sum) {
		return errors.New("the download's SHA-256 is not the one the update service gave")
	}
	body, err := unpack(archive, program())
	if err != nil {
		return err
	}
	return c.put(body)
}

// put writes the program beside its place first, so a stop in the middle leaves none that is half there.
func (c *CLI) put(body []byte) error {
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.%d.part", c.Path(), os.Getpid())
	defer func() { _ = os.Remove(tmp) }()
	if err := os.WriteFile(tmp, body, 0o700); err != nil { //nolint:gosec // G306: an executable the daemon runs
		return err
	}
	return os.Rename(tmp, c.Path())
}

func fetch(ctx context.Context, from string, most int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, http.NoBody)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the download answered %s", res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, most+1))
	if err == nil && int64(len(b)) > most {
		err = errors.New("the download is too large")
	}
	return b, err
}

// unpack is the one program an archive holds: a zip for Windows and macOS, a .tar.gz for Linux.
func unpack(archive []byte, name string) ([]byte, error) {
	missing := errors.New("the download holds no " + name)
	if bytes.HasPrefix(archive, []byte("PK")) {
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(zr.File, func(f *zip.File) bool { return f.Name == name && f.Mode().IsRegular() })
		if i < 0 {
			return nil, missing
		}
		rc, err := zr.File[i].Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		return whole(rc)
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(io.LimitReader(gz, maxProgram+1<<20))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if strings.TrimPrefix(h.Name, "./") == name && h.Typeflag == tar.TypeReg {
			return whole(tr)
		}
	}
}

func whole(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxProgram+1))
	if err == nil && len(b) > maxProgram {
		err = errors.New("the program is too large")
	}
	return b, err
}
