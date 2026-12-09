package blob

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s, dir
}

func random(t *testing.T, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return b
}

func get(t *testing.T, s *Store, name string) []byte {
	t.Helper()
	const project = "p1"
	var out bytes.Buffer
	if err := s.Get(project, name, &out); err != nil {
		t.Fatalf("Get(%s, %s): %v", project, name, err)
	}
	return out.Bytes()
}

func TestPutThenGetReturnsTheSameBytes(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	for name, size := range map[string]int{"empty": 0, "small": 11, "one-chunk": chunk, "over-a-chunk": chunk + 1, "three-chunks": 2*chunk + 513} {
		plain := random(t, size)
		n, err := s.Put("p1", name, bytes.NewReader(plain), 0)
		if err != nil || n != int64(size) {
			t.Fatalf("Put(%s) = %d, %v; want %d", name, n, err, size)
		}
		if got := get(t, s, name); !bytes.Equal(got, plain) {
			t.Fatalf("Get(%s) returned %d bytes that differ from the %d put", name, len(got), size)
		}
		sealed, err := os.ReadFile(filepath.Join(dir, "objects", name))
		if err != nil {
			t.Fatal(err)
		}
		if size >= 11 && bytes.Contains(sealed, plain[:11]) {
			t.Errorf("%s is kept in the clear", name)
		}
	}
}

func TestPutOverwritesABlob(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	for _, body := range []string{"first", "second and longer"} {
		if _, err := s.Put("p1", "a", strings.NewReader(body), 0); err != nil {
			t.Fatal(err)
		}
	}
	if got := string(get(t, s, "a")); got != "second and longer" {
		t.Fatalf("Get = %q", got)
	}
}

func TestPutRefusesABadName(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	for _, name := range []string{"", "a/b", "../x", "a b", "a\x00", "ü", strings.Repeat("a", 129)} {
		if _, err := s.Put("p1", name, strings.NewReader("x"), 0); err == nil || !strings.Contains(err.Error(), "bad blob name") {
			t.Errorf("Put(%q) error = %v, want a bad-name refusal", name, err)
		}
		if err := s.Get("p1", name, io.Discard); err == nil {
			t.Errorf("Get(%q) succeeded", name)
		}
		if err := s.Delete(name); err == nil {
			t.Errorf("Delete(%q) succeeded", name)
		}
		if s.Has(name) {
			t.Errorf("Has(%q) = true", name)
		}
	}
	if _, err := s.Put("p1", strings.Repeat("a", 128), strings.NewReader("x"), 0); err != nil {
		t.Errorf("a 128-character name was refused: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Dir(dir))
	for _, e := range entries {
		if e.Name() == "x" {
			t.Error("a name with .. wrote outside the store")
		}
	}
}

func TestPutOverTheLimitKeepsNothing(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	if _, err := s.Put("p1", "kept", strings.NewReader("old"), 0); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{11, chunk + 5} {
		_, err := s.Put("p1", "big", bytes.NewReader(random(t, size)), 10)
		if !errors.Is(err, ErrTooBig) {
			t.Fatalf("Put of %d bytes with limit 10: %v, want ErrTooBig", size, err)
		}
	}
	if _, err := s.Put("p1", "kept", bytes.NewReader(random(t, 11)), 10); !errors.Is(err, ErrTooBig) {
		t.Fatalf("Put over an existing blob: %v, want ErrTooBig", err)
	}
	if s.Has("big") {
		t.Error("the oversized blob was kept")
	}
	if got := string(get(t, s, "kept")); got != "old" {
		t.Errorf("the blob that was there is now %q", got)
	}
	if n, err := s.Put("p1", "exact", bytes.NewReader(random(t, 10)), 10); err != nil || n != 10 {
		t.Errorf("Put of exactly the limit = %d, %v", n, err)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".put-") {
			t.Errorf("a temporary file was left behind: %s", e.Name())
		}
	}
}

type failing struct{ after int }

var errRead = errors.New("the reader broke")

func (f *failing) Read(p []byte) (int, error) {
	if f.after <= 0 {
		return 0, errRead
	}
	n := min(len(p), f.after)
	f.after -= n
	return n, nil
}

func TestPutThatFailsToReadKeepsNothing(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	if _, err := s.Put("p1", "a", &failing{after: 100}, 0); !errors.Is(err, errRead) {
		t.Fatalf("Put error = %v, want the reader's", err)
	}
	if s.Has("a") {
		t.Error("half a blob was kept")
	}
}

func TestGetRefusesAnotherProjectOrName(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	if _, err := s.Put("p1", "a", strings.NewReader("secret"), 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Get("p2", "a", io.Discard); err == nil || !strings.Contains(err.Error(), "does not open") {
		t.Errorf("another project's read: %v, want it not to open", err)
	}
	objects := filepath.Join(dir, "objects")
	sealed, err := os.ReadFile(filepath.Join(objects, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(objects, "b"), sealed, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Get("p1", "b", io.Discard); err == nil || !strings.Contains(err.Error(), "does not open") {
		t.Errorf("a blob copied to another name: %v, want it not to open", err)
	}
}

func TestGetOfAMissingBlobIsNotExist(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	if err := s.Get("p1", "nope", io.Discard); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Get error = %v, want os.ErrNotExist", err)
	}
}

func TestGetRefusesDamagedBlobs(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	plain := random(t, chunk+100)
	if _, err := s.Put("p1", "a", bytes.NewReader(plain), 0); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "objects", "a")
	sealed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	head := len(magic) + 8
	firstChunk := head + 4 + chunk + 16
	flipped := slices.Clone(sealed)
	flipped[head+4+50] ^= 1
	huge := slices.Clone(sealed)
	copy(huge[head:], []byte{0xff, 0xff, 0xff, 0xff})
	cases := []struct {
		name string
		body []byte
		want string
	}{
		{"empty file", nil, "not a sealed blob"},
		{"shorter than the header", sealed[:5], "not a sealed blob"},
		{"wrong magic", append([]byte("NOPE"), sealed[4:]...), "not a sealed blob"},
		{"header only", sealed[:head], "cut short"},
		{"cut inside a chunk", sealed[:head+4+100], "cut short"},
		{"cut after the first chunk", sealed[:firstChunk], "cut short"},
		{"cut inside the last chunk's length", sealed[:firstChunk+2], "cut short"},
		{"a flipped bit", flipped, "does not open"},
		{"a chunk length past the limit", huge, "damaged"},
		{"chunks swapped away: only the last", append(slices.Clone(sealed[:head]), sealed[firstChunk:]...), "does not open"},
	}
	for _, c := range cases {
		if err := os.WriteFile(path, c.body, 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := s.Get("p1", "a", &out)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Get error = %v, want one containing %q", c.name, err, c.want)
		}
	}
}

type refusing struct{}

var errWrite = errors.New("the writer is full")

func (refusing) Write([]byte) (int, error) { return 0, errWrite }

func TestGetReturnsTheWritersError(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	if _, err := s.Put("p1", "a", strings.NewReader("x"), 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Get("p1", "a", refusing{}); !errors.Is(err, errWrite) {
		t.Fatalf("Get error = %v, want the writer's", err)
	}
}

func TestDeleteRemovesABlobAndAMissingOneIsFine(t *testing.T) {
	t.Parallel()
	s, _ := open(t)
	if _, err := s.Put("p1", "a", strings.NewReader("x"), 0); err != nil {
		t.Fatal(err)
	}
	if !s.Has("a") {
		t.Fatal("Has = false after Put")
	}
	for range 2 {
		if err := s.Delete("a"); err != nil {
			t.Fatalf("Delete: %v", err)
		}
	}
	if s.Has("a") {
		t.Fatal("Has = true after Delete")
	}
}

func TestNamesListsByPrefixWithoutStrays(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	for _, n := range []string{"step-t1-1", "step-t1-2", "step-t2-1", "cover-t1"} {
		if _, err := s.Put("p1", n, strings.NewReader("x"), 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, stray := range []string{".put-123", "step-t1-bad name"} {
		if err := os.WriteFile(filepath.Join(dir, "objects", stray), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Names("step-t1-")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"step-t1-1", "step-t1-2"}) {
		t.Fatalf("Names = %v", got)
	}
	all, err := s.Names("")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 {
		t.Fatalf("Names(\"\") = %v, want the four blobs only", all)
	}
	none, err := s.Names("zzz")
	if err != nil || len(none) != 0 {
		t.Fatalf("Names(zzz) = %v, %v", none, err)
	}
}

func TestOpenKeepsItsKeyAcrossStarts(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	if _, err := s.Put("p1", "a", strings.NewReader("kept"), 0); err != nil {
		t.Fatal(err)
	}
	again, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(get(t, again, "a")); got != "kept" {
		t.Fatalf("after reopening, Get = %q", got)
	}
	info, err := os.Stat(filepath.Join(dir, "blob.key"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 || info.Size() != 32 {
		t.Errorf("blob.key is %d bytes with mode %v, want 32 and 0600", info.Size(), info.Mode().Perm())
	}
}

func TestAnotherStoresKeyOpensNothing(t *testing.T) {
	t.Parallel()
	s, dir := open(t)
	if _, err := s.Put("p1", "a", strings.NewReader("x"), 0); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blob.key"), random(t, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	other, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Get("p1", "a", io.Discard); err == nil {
		t.Fatal("a blob opened with another key")
	}
}

func TestOpenRefusesABadKeyOrFolder(t *testing.T) {
	t.Parallel()
	for _, size := range []int{0, 31, 33} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "blob.key"), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(dir); err == nil || !strings.Contains(err.Error(), "32 bytes") {
			t.Errorf("Open with a %d-byte key: %v, want the 32-bytes refusal", size, err)
		}
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(file); err == nil {
		t.Error("Open on a file succeeded")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "blob.key"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err == nil {
		t.Error("Open with a folder for a key succeeded")
	}
}
