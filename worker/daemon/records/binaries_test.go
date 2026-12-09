package records

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ulikunitz/xz"
)

type entry struct {
	name, body, link string
	kind             byte
	mode             int64
}

// build is a download as the pinned source ships it: a zip holding one .txz of the entries.
func build(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var tarball bytes.Buffer
	tw := tar.NewWriter(&tarball)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Typeflag: e.kind, Mode: e.mode, Linkname: e.link, Size: int64(len(e.body))}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	var packed bytes.Buffer
	xw, err := xz.NewWriter(&packed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := xw.Write(tarball.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := xw.Close(); err != nil {
		t.Fatal(err)
	}
	return jar(t, map[string][]byte{"META-INF/MANIFEST.MF": []byte("x"), "postgres-test.txz": packed.Bytes()})
}

func jar(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestUnpackWritesTheBuildsFilesWithOwnerOnlyModes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	err := unpack(build(t,
		entry{name: "bin/", kind: tar.TypeDir, mode: 0o755},
		entry{name: "bin/postgres", kind: tar.TypeReg, mode: 0o755, body: "#!binary"},
		entry{name: "share/postgresql/README", kind: tar.TypeReg, mode: 0o644, body: "read me"},
		entry{name: "./lib/libpq.so.5", kind: tar.TypeReg, mode: 0o644, body: "lib"},
	), dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"bin/postgres": "#!binary", "share/postgresql/README": "read me", "lib/libpq.so.5": "lib"} {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil || string(b) != want {
			t.Fatalf("%s: %q, %v", name, b, err)
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	for name, want := range map[string]os.FileMode{"bin/postgres": 0o700, "share/postgresql/README": 0o600} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || st.Mode().Perm() != want {
			t.Fatalf("%s: mode %v, want %v (%v)", name, st.Mode().Perm(), want, err)
		}
	}
}

func TestUnpackKeepsALinkBesideItsTarget(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("making a symlink needs a privilege on Windows")
	}
	dir := t.TempDir()
	err := unpack(build(t,
		entry{name: "lib/libpq.so.5.17", kind: tar.TypeReg, mode: 0o644, body: "lib"},
		entry{name: "lib/libpq.so", kind: tar.TypeSymlink, link: "libpq.so.5.17"},
	), dir)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "lib", "libpq.so")); err != nil || string(b) != "lib" {
		t.Fatalf("through the link: %q, %v", b, err)
	}
}

func TestUnpackRefusesWhatLeavesTheFolder(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		entries []entry
		want    string
		unix    bool
	}{
		{name: "a file above the folder", entries: []entry{{name: "../evil", kind: tar.TypeReg, body: "x"}}, want: "outside its folder"},
		{name: "a nested path that climbs out", entries: []entry{{name: "bin/../../evil", kind: tar.TypeReg, body: "x"}}, want: "outside its folder"},
		{name: "an absolute path", entries: []entry{{name: "/evil", kind: tar.TypeReg, body: "x"}}, want: "outside its folder"},
		{name: "a folder above", entries: []entry{{name: "../up/", kind: tar.TypeDir}}, want: "outside its folder"},
		{name: "a link that climbs out", entries: []entry{{name: "lib/out", kind: tar.TypeSymlink, link: "../../outside"}}, want: "link outside its folder"},
		{
			name: "the same file twice", want: "exist",
			entries: []entry{{name: "bin/postgres", kind: tar.TypeReg, body: "a"}, {name: "bin/postgres", kind: tar.TypeReg, body: "b"}},
		},
		{
			name: "a file written through a link", unix: true, want: "",
			entries: []entry{{name: "ln", kind: tar.TypeSymlink, link: "."}, {name: "ln", kind: tar.TypeReg, body: "b"}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.unix && runtime.GOOS == "windows" {
				t.Skip("making a symlink needs a privilege on Windows")
			}
			parent := t.TempDir()
			dir := filepath.Join(parent, "build")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			err := unpack(build(t, c.entries...), dir)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err %v, want one saying %q", err, c.want)
			}
			es, _ := os.ReadDir(parent)
			if len(es) != 1 {
				t.Fatalf("something was written beside the folder: %v", es)
			}
		})
	}
}

func TestUnpackRefusesADownloadThatIsNotABuild(t *testing.T) {
	t.Parallel()
	whole := build(t, entry{name: "bin/postgres", kind: tar.TypeReg, body: strings.Repeat("postgres", 4096)})
	cases := map[string][]byte{
		"empty":                   nil,
		"not a zip":               []byte("<html>rate limited</html>"),
		"a truncated zip":         whole[:len(whole)/2],
		"a zip with no build":     jar(t, map[string][]byte{"README": []byte("x")}),
		"a build that is not xz":  jar(t, map[string][]byte{"postgres.txz": []byte("plain text, not xz at all")}),
		"an empty build":          jar(t, map[string][]byte{"postgres.txz": nil}),
		"a corrupted zip payload": append(append([]byte{}, whole[:len(whole)/3]...), bytes.Repeat([]byte{0xff}, len(whole)-len(whole)/3)...),
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := unpack(b, t.TempDir()); err == nil {
				t.Fatal("unpacked without an error")
			}
		})
	}
}

func TestUnpackRefusesATarCutShort(t *testing.T) {
	t.Parallel()
	var tarball bytes.Buffer
	tw := tar.NewWriter(&tarball)
	if err := tw.WriteHeader(&tar.Header{Name: "bin/postgres", Typeflag: tar.TypeReg, Mode: 0o755, Size: 1 << 16}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(bytes.Repeat([]byte("p"), 1<<16)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := untar(tar.NewReader(io.LimitReader(&tarball, 1<<12)), t.TempDir()); err == nil {
		t.Fatal("a tar that ends inside a file unpacked without an error")
	}
}

func TestFetchOnceSaysWhichFailuresAreWorthAnotherTry(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status    int
		wantRetry bool
		wantErr   bool
	}{
		{http.StatusOK, false, false},
		{http.StatusNotFound, false, true},
		{http.StatusForbidden, false, true},
		{http.StatusTooManyRequests, true, true},
		{http.StatusInternalServerError, true, true},
		{http.StatusServiceUnavailable, true, true},
	}
	for _, c := range cases {
		t.Run(http.StatusText(c.status), func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte("the archive"))
			}))
			defer srv.Close()
			body, retry, err := fetchOnce(context.Background(), srv.URL)
			if (err != nil) != c.wantErr || retry != c.wantRetry {
				t.Fatalf("retry %v err %v", retry, err)
			}
			if !c.wantErr && string(body) != "the archive" {
				t.Fatalf("body %q", body)
			}
			if c.wantErr && body != nil {
				t.Fatalf("a body with an error: %q", body)
			}
		})
	}
}

func TestFetchOnceRetriesAHostThatDoesNotAnswer(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	if _, retry, err := fetchOnce(context.Background(), url); err == nil || !retry {
		t.Fatalf("retry %v err %v", retry, err)
	}
	if _, _, err := fetchOnce(context.Background(), "http://bad host/"); err == nil {
		t.Fatal("a URL that does not parse was fetched")
	}
}

func TestFetchGivesUpAtOnceOnARefusalAndReturnsWhatTheHostSaid(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		http.NotFound(w, nil)
	}))
	defer srv.Close()
	_, err := fetch(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("asked %d times", hits.Load())
	}
}

func TestFetchStopsWaitingToRetryWhenItsContextEnds(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fetch(ctx, srv.URL); err == nil {
		t.Fatal("fetched with a context that ended")
	}
}

func TestBinariesUsesTheUnpackedBuildItAlreadyHas(t *testing.T) {
	t.Parallel()
	pin, ok := pins[runtime.GOOS+"/"+runtime.GOARCH]
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	// A context that already ended: a download would fail, so a path back means none was tried.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cache := t.TempDir()
	if !ok {
		if _, err := binaries(ctx, cache, log); err == nil || !strings.Contains(err.Error(), "-records-bin") {
			t.Fatalf("no build for this system: %v", err)
		}
		return
	}
	want := filepath.Join(cache, "postgres-"+pgVersion+"-"+pin.name, "bin")
	if err := os.MkdirAll(want, 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := binaries(ctx, cache, log)
	if err != nil || got != want {
		t.Fatalf("binaries = %q, %v; want %q", got, err, want)
	}
}

func TestEveryPinIsASHA256(t *testing.T) {
	t.Parallel()
	for sys, p := range pins {
		if len(p.sum) != 64 || strings.Trim(p.sum, "0123456789abcdef") != "" || p.name == "" {
			t.Errorf("%s: pin %q for %q is not a SHA-256 in lower-case hex", sys, p.sum, p.name)
		}
	}
}
