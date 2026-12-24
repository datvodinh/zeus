package bucket

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/app/project/assets"
	"example.com/app/project/blob/blobtest"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// broker writes the assets with keys of its own, as the broker does for the computer that holds the project.
type broker struct {
	st       *assets.Store
	promoted []string
	refuse   error
}

func (b *broker) PromoteAsset(ctx context.Context, project, key, p, sum string) (int64, error) {
	if b.refuse != nil {
		return 0, b.refuse
	}
	b.promoted = append(b.promoted, key)
	n, err := b.st.Promote(ctx, project, key, p, sum)
	if errors.Is(err, assets.ErrStale) {
		// What crosses the tunnel is the seam's error.
		return 0, seam.ErrStale
	}
	return n, err
}

func (b *broker) RemoveAsset(ctx context.Context, project, p string) error {
	return b.st.Delete(ctx, project, p)
}

func (b *broker) Unstage(ctx context.Context, key string) error { return b.st.Unstage(ctx, key) }

func open(t *testing.T) (*blobtest.S3, *Assets, *broker) {
	t.Helper()
	fake, url := blobtest.New(t)
	fake.Set("assets", "w1/assets/.keep", nil)
	own, err := assets.Open(assets.Config{Endpoint: url, Bucket: "assets", AccessKey: "admin", SecretKey: "admin", Prefix: "w1/assets/"})
	if err != nil {
		t.Fatal(err)
	}
	m := &Mount{Keys: filepath.Join(t.TempDir(), "bucket.json"), Ask: func(context.Context) (*pb.BucketAccess, error) {
		return &pb.BucketAccess{Endpoint: url, Bucket: "assets", Region: "us-east-1", Prefix: "w1/assets/", AccessKey: "AK", SecretKey: "SK"}, nil
	}}
	br := &broker{st: own}
	return fake, &Assets{Store: &Store{M: m, Machine: "m1"}, Broker: br}, br
}

func sumOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func staged(fake *blobtest.S3) []string {
	return slices.DeleteFunc(fake.Keys("assets"), func(k string) bool { return !strings.HasPrefix(k, "w1/staging/") })
}

// What the project side on this computer writes goes through its own staging folder and the broker: its keys put
// the bytes there, the broker copies them in, and nothing stays staged.
func TestThisComputerWritesAssetsThroughTheBroker(t *testing.T) {
	fake, a, br := open(t)
	ctx := context.Background()
	logo := []byte("\x89PNG logo")
	if err := a.Put(ctx, "p1", "brand/logo.png", bytes.NewReader(logo), int64(len(logo)), "image/png"); err != nil {
		t.Fatal(err)
	}
	if len(br.promoted) != 1 || !strings.HasPrefix(br.promoted[0], "w1/staging/m1/p1/") || !strings.HasSuffix(br.promoted[0], "/brand/logo.png") {
		t.Fatalf("the broker was asked to promote %v, want one file of this computer's staging folder", br.promoted)
	}
	if left := staged(fake); len(left) != 0 {
		t.Fatalf("staged files stayed: %v", left)
	}
	rc, _, err := a.Get(ctx, "p1", "brand/logo.png")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, logo) {
		t.Fatalf("read back %q", got)
	}
	if err := a.Delete(ctx, "p1", "brand/logo.png"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.Get(ctx, "p1", "brand/logo.png"); !errors.Is(err, assets.ErrNotFound) {
		t.Fatalf("after the broker removed it: %v", err)
	}
}

// A write the broker refuses leaves nothing in this computer's staging folder.
func TestARefusedWriteLeavesNothingStaged(t *testing.T) {
	fake, a, br := open(t)
	br.refuse = wire.Errf("forbidden", "only the computer that holds the project writes its assets")
	logo := []byte("logo")
	err := a.Put(context.Background(), "p1", "logo.png", bytes.NewReader(logo), int64(len(logo)), "image/png")
	if err == nil || !strings.Contains(err.Error(), "holds the project") {
		t.Fatalf("a refused write: %v", err)
	}
	if left := staged(fake); len(left) != 0 {
		t.Fatalf("staged files stayed: %v", left)
	}
}

// A run's file goes up whole to this computer's staging folder, named for its project, thread, hash and path, and
// only as the bytes it was hashed from; bytes written over it are the store's ErrStale, as on the broker.
func TestAStagedFileIsTheBytesItWasHashedFrom(t *testing.T) {
	fake, a, _ := open(t)
	ctx := context.Background()
	frame := bytes.Repeat([]byte("frame "), 1000)
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	if err := errors.Join(dir.Mkdir("renders", 0o700), dir.WriteFile("renders/frame.png", frame, 0o600)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.StageFile(ctx, "p1", "thr_1", dir, "renders/frame.png", sumOf([]byte("what it was"))); !errors.Is(err, ErrChanged) {
		t.Fatalf("a file that changed since it was hashed: %v", err)
	}
	if got := staged(fake); len(got) != 0 {
		t.Fatalf("a file that changed stayed staged: %v", got)
	}
	sum := sumOf(frame)
	key, size, err := a.StageFile(ctx, "p1", "thr_1", dir, "renders/frame.png", sum)
	if err != nil {
		t.Fatal(err)
	}
	if key != "w1/staging/m1/p1/thr_1/"+sum+"/renders/frame.png" || size != int64(len(frame)) {
		t.Fatalf("staged at %s, %d", key, size)
	}
	if got := staged(fake); !slices.Equal(got, []string{key}) {
		t.Fatalf("the staging folder holds %v", got)
	}
	fake.Set("assets", key, []byte("written over"))
	if _, err := a.Promote(ctx, "p1", key, "renders/frame.png", sum); !errors.Is(err, assets.ErrStale) {
		t.Fatalf("promoting bytes written over: %v", err)
	}
	fake.Set("assets", key, frame)
	if n, err := a.Promote(ctx, "p1", key, "renders/frame.png", sum); err != nil || n != size {
		t.Fatalf("promote: %d, %v", n, err)
	}
	if _, _, err := a.Get(ctx, "p1", "renders/frame.png"); err != nil {
		t.Fatal(err)
	}
}
