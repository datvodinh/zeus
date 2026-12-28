package fleet

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"example.com/app/shared/common"
)

// NoSignedRelease is what the pairing screen and both install scripts say when the downloads cannot be served.
const NoSignedRelease = "This server has no signed release for machines"

// checked is the daemon release in the downloads folder as this broker checked it.
type checked struct {
	// dir is the folder it is in.
	dir           string
	version       string
	manifest, sig []byte
	// files are the daemon binaries that may be served, with the sha256 the scripts compare against.
	files map[string]string
	// signed: the manifest is signed by the release key and every file it names matches it. Only a signed release is
	// offered to daemons; an unsigned one is served only when the operator allows it (-unsigned-downloads).
	signed bool
	// why says what is wrong when files is empty, for the broker's log.
	why string
}

func (c checked) usable() bool { return len(c.files) > 0 }

// releaseCache keeps the last check until a file in the downloads folder changes.
type releaseCache struct {
	mu    sync.Mutex
	stamp string
	last  checked
}

// release is the checked release, checked again only when a file of it changed.
func (s *Installs) release() checked {
	stamp := folderStamp(s.cfg.DownloadDir) + folderStamp(s.cfg.FetchedDir)
	s.cache.mu.Lock()
	defer s.cache.mu.Unlock()
	if stamp == s.cache.stamp && s.cache.stamp != "" {
		return s.cache.last
	}
	c := pick(&s.cfg)
	switch {
	case s.cfg.DownloadDir == "" && c.why != "": // it was started without one
	case !c.usable():
		s.logger.Warn("daemon downloads not served, so pairing refuses: sign them, or allow unsigned ones with -unsigned-downloads", "why", c.why)
	case !c.signed:
		s.logger.Warn("daemon downloads are not signed: served because of -unsigned-downloads, checked against this broker only")
	}
	s.cache.stamp, s.cache.last = stamp, c
	return c
}

// pick is the newest signed release of the downloads folder and the one the broker fetched, or else what the downloads
// folder has.
func pick(cfg *InstallConfig) checked {
	own := checked{why: "no downloads folder (-downloads)"}
	if cfg.DownloadDir != "" {
		own = checkRelease(cfg.DownloadDir, cfg.ReleaseKey, cfg.Unsigned)
	}
	if cfg.FetchedDir == "" {
		return own
	}
	got := checkRelease(cfg.FetchedDir, cfg.ReleaseKey, false)
	if got.signed && (!own.signed || common.NewerVersion(got.version, own.version)) {
		return got
	}
	return own
}

// folderStamp names every file the check reads by size and time, so a change to any of them is seen.
func folderStamp(dir string) string {
	if dir == "" {
		return ""
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("dir;")
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || (n != "release.json" && n != "release.json.sig" && !downloadName.MatchString(n)) {
			continue
		}
		if fi, err := e.Info(); err == nil {
			fmt.Fprintf(&b, "%s:%d:%d;", n, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return b.String()
}

// checkRelease reads the downloads folder. A release.json signed by key is checked file by file, and any mismatch
// serves nothing. Without a signed release (or without a key to check it with), the binaries are served only when
// unsigned is set, with the sha256 this broker computed.
func checkRelease(dir string, key ed25519.PublicKey, unsigned bool) checked {
	manifest, errM := os.ReadFile(filepath.Join(dir, "release.json"))
	sig, errS := os.ReadFile(filepath.Join(dir, "release.json.sig"))
	if errM == nil && errS == nil && len(key) == ed25519.PublicKeySize {
		return checkSigned(dir, key, manifest, sig)
	}
	why := "no signed release in the downloads folder (release.json and release.json.sig)"
	if errM == nil && errS == nil {
		why = "the broker has no release key (-release-key) to check release.json with"
	}
	if !unsigned {
		return checked{why: why}
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return checked{why: err.Error()}
	}
	files := map[string]string{}
	for _, e := range ents {
		if e.IsDir() || !downloadName.MatchString(e.Name()) {
			continue
		}
		if sum, err := fileSum(filepath.Join(dir, e.Name())); err == nil {
			files[e.Name()] = sum
		}
	}
	if len(files) == 0 {
		return checked{why: "no daemon-<os>-<arch> binaries in the downloads folder"}
	}
	return checked{dir: dir, files: files}
}

// release is what release.json says: its version and the sha256 of each binary.
type release struct {
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
}

// readManifest reads a release.json that is signed by key and names only daemon binaries.
func readManifest(key ed25519.PublicKey, manifest, sig []byte) (release, error) {
	var r release
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || !ed25519.Verify(key, manifest, raw) {
		return r, errors.New("release.json is not signed by the release key")
	}
	if err := json.Unmarshal(manifest, &r); err != nil || r.Version == "" || len(r.Files) == 0 {
		return r, errors.New("release.json names no version or no files")
	}
	for _, n := range slices.Sorted(maps.Keys(r.Files)) {
		if !downloadName.MatchString(n) {
			return r, fmt.Errorf("release.json names %q, which is not a daemon binary", n)
		}
	}
	return r, nil
}

func checkSigned(dir string, key ed25519.PublicKey, manifest, sig []byte) checked {
	r, err := readManifest(key, manifest, sig)
	if err != nil {
		return checked{why: err.Error()}
	}
	for _, n := range slices.Sorted(maps.Keys(r.Files)) {
		got, err := fileSum(filepath.Join(dir, n))
		if err != nil || !strings.EqualFold(got, r.Files[n]) {
			return checked{why: n + " does not match the signed release"}
		}
	}
	files := make(map[string]string, len(r.Files))
	for n, sum := range r.Files {
		files[n] = strings.ToLower(sum)
	}
	return checked{dir: dir, version: r.Version, manifest: manifest, sig: sig, files: files, signed: true}
}

func fileSum(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// DownloadsCheck is what a broker has for its computers, as it checks it (the operator's first-run list).
type DownloadsCheck struct {
	Signed, Served bool
	// Version is the signed release's, and Names its builds, as os-arch.
	Version string
	Names   []string
	Why     string
}

// CheckDownloads checks what a broker with these settings would serve.
func CheckDownloads(cfg *InstallConfig) DownloadsCheck {
	c := pick(cfg)
	out := DownloadsCheck{Signed: c.signed, Served: c.usable(), Version: c.version, Why: c.why}
	for n := range c.files {
		out.Names = append(out.Names, strings.TrimSuffix(strings.TrimPrefix(n, "daemon-"), ".exe"))
	}
	sort.Strings(out.Names)
	return out
}
