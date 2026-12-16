package assets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"

	"example.com/app/project/blob/blobtest"
)

func openFake(t *testing.T) (*blobtest.S3, *Store) {
	t.Helper()
	fake, url := blobtest.New(t)
	fake.Set("assets", "w1/assets/.keep", nil)
	st, err := Open(Config{Endpoint: url, Bucket: "assets", AccessKey: "k", SecretKey: "s", Prefix: "w1/assets/"})
	if err != nil {
		t.Fatal(err)
	}
	return fake, st
}

func sumOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// A staged file lands in the project's folder only with the bytes it was proposed with, and leaves staging.
func TestAStagedFileIsPromotedOnlyWithTheBytesProposed(t *testing.T) {
	fake, st := openFake(t)
	ctx := context.Background()
	frame := []byte("frame one")
	key := st.Staged("m1", "p1", "thr_1", sumOf(frame), "renders/frame.png")
	if key != "w1/staging/m1/p1/thr_1/"+sumOf(frame)+"/renders/frame.png" {
		t.Fatalf("staged at %q", key)
	}
	if err := st.Stage(ctx, key, bytes.NewReader([]byte("other bytes")), 11, "image/png"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Promote(ctx, "p1", key, "renders/frame.png", sumOf(frame)); !errors.Is(err, ErrStale) {
		t.Fatalf("promoting bytes that are not the ones named: %v", err)
	}
	if keys := fake.Keys("assets"); slices.Contains(keys, "w1/assets/p1/renders/frame.png") || !slices.Contains(keys, key) {
		t.Fatalf("after a stale promotion the bucket has %v", keys)
	}
	if err := st.Stage(ctx, key, bytes.NewReader(frame), int64(len(frame)), "image/png"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Promote(ctx, "p1", key, "renders/frame.png", sumOf([]byte("other bytes"))); !errors.Is(err, ErrNotStaged) {
		t.Fatalf("promoting with a sum the name does not carry: %v", err)
	}
	n, err := st.Promote(ctx, "p1", key, "renders/frame.png", sumOf(frame))
	if err != nil || n != int64(len(frame)) {
		t.Fatalf("promote: %d, %v", n, err)
	}
	keys := fake.Keys("assets")
	if !slices.Contains(keys, "w1/assets/p1/renders/frame.png") || slices.Contains(keys, key) {
		t.Fatalf("after the promotion the bucket has %v", keys)
	}
	for _, k := range keys {
		if strings.HasPrefix(k, "w1/promoting/") {
			t.Fatalf("the broker's copy stayed: %v", keys)
		}
	}
	if _, err := st.Promote(ctx, "p1", key, "renders/frame.png", sumOf(frame)); !errors.Is(err, ErrStale) {
		t.Fatalf("promoting a file no longer staged: %v", err)
	}
}

// Only a file under a computer's staging folder of the store's workspace stages, promotes or leaves staging.
func TestOnlyStagingFilesAreStagedPromotedOrRemoved(t *testing.T) {
	_, st := openFake(t)
	ctx := context.Background()
	for _, key := range []string{
		"w1/assets/p1/x.png", "w2/staging/m1/p1/t/" + sumOf(nil) + "/x.png", "w1/staging/m1/p1/t/x.png", "w1/staging/",
		"w1/staging/m1", "w1/staging/m1/p1/t/" + sumOf(nil) + "/../../assets/p1/x", "w1/promoting/abc",
	} {
		if err := st.Stage(ctx, key, bytes.NewReader(nil), 0, ""); err == nil {
			t.Errorf("staged %q", key)
		}
		if _, err := st.Promote(ctx, "p1", key, "x.png", sumOf(nil)); err == nil || errors.Is(err, ErrStale) {
			t.Errorf("promoted %q: %v", key, err)
		}
		if err := st.Unstage(ctx, key); err == nil {
			t.Errorf("unstaged %q", key)
		}
	}
	key := st.Staged("m1", "p1", "thr_1", sumOf(nil), "x.png")
	for _, to := range []string{"", "../x.png", "a/../../x.png"} {
		if _, err := st.Promote(ctx, "p1", key, to, sumOf(nil)); err == nil || errors.Is(err, ErrStale) {
			t.Errorf("promoted to %q: %v", to, err)
		}
	}
	if _, err := st.Promote(ctx, "p1/../p2", key, "x.png", sumOf(nil)); err == nil || errors.Is(err, ErrStale) {
		t.Errorf("promoted into another project: %v", err)
	}
}
