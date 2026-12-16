package bucket

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"testing"

	"example.com/app/project/assets"
	"example.com/app/project/blob/blobtest"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/seam"
)

func codeOf(err error) string {
	if we, ok := errors.AsType[*wire.Error](err); ok {
		return we.Code
	}
	return ""
}

// The broker writes a project's assets only for the computer that holds it: it promotes a staged file checked
// against its sum, removes a file and unstages one, and refuses every one of them to another computer, noting it.
func TestTheBrokerWritesAssetsOnlyForTheProjectsComputer(t *testing.T) {
	fake, url := blobtest.New(t)
	fake.Set("assets", "w1/assets/.keep", nil)
	st, err := assets.Open(assets.Config{Endpoint: url, Bucket: "assets", AccessKey: "k", SecretKey: "s", Prefix: "w1/assets/"})
	if err != nil {
		t.Fatal(err)
	}
	var noted []string
	s := New(Config{}, "w1", slog.Default())
	s.Writer(st, func(_ context.Context, host, project string) bool { return host == "home" && project == "p1" },
		func(_ context.Context, actor, action string, detail any) {
			noted = append(noted, actor+" "+action+fmt.Sprint(detail))
		})
	ctx := context.Background()
	frame := []byte("frame")
	sum := sha256.Sum256(frame)
	key := st.Staged("worker", "p1", "thr_1", hex.EncodeToString(sum[:]), "renders/frame.png")
	if err := st.Stage(ctx, key, bytes.NewReader(frame), int64(len(frame)), "image/png"); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Promote(ctx, "worker", "p1", key, "renders/frame.png", hex.EncodeToString(sum[:])); codeOf(err) != "forbidden" {
		t.Fatalf("promoted for a computer that does not hold the project: %v", err)
	}
	if _, err := s.Promote(ctx, "home", "p2", key, "renders/frame.png", hex.EncodeToString(sum[:])); codeOf(err) != "forbidden" {
		t.Fatalf("promoted into another project: %v", err)
	}
	if err := s.Remove(ctx, "worker", "p1", "renders/frame.png"); codeOf(err) != "forbidden" {
		t.Fatalf("removed for another computer: %v", err)
	}
	if err := s.Unstage(ctx, "worker", key); codeOf(err) != "forbidden" {
		t.Fatalf("unstaged for another computer: %v", err)
	}
	if _, err := s.Promote(ctx, "home", "p1", key, "renders/frame.png", "0000"); codeOf(err) != "bad_request" {
		t.Fatalf("a promotion with a sum its name does not carry: %v", err)
	}
	fake.Set("assets", key, []byte("written over"))
	if _, err := s.Promote(ctx, "home", "p1", key, "renders/frame.png", hex.EncodeToString(sum[:])); !errors.Is(err, seam.ErrStale) {
		t.Fatalf("a promotion of bytes written over: %v", err)
	}
	fake.Set("assets", key, frame)
	if _, err := s.Promote(ctx, "home", "p1", key, "renders/other.png", hex.EncodeToString(sum[:])); codeOf(err) != "bad_request" {
		t.Fatalf("a promotion to a path it was not staged for: %v", err)
	}
	if n, err := s.Promote(ctx, "home", "p1", key, "renders/frame.png", hex.EncodeToString(sum[:])); err != nil || n != int64(len(frame)) {
		t.Fatalf("promote: %d, %v", n, err)
	}
	if keys := fake.Keys("assets"); !slices.Contains(keys, "w1/assets/p1/renders/frame.png") || slices.Contains(keys, key) {
		t.Fatalf("after the promotion: %v", keys)
	}
	if err := s.Remove(ctx, "home", "p1", "renders/frame.png"); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(fake.Keys("assets"), "w1/assets/p1/renders/frame.png") {
		t.Fatal("the removed file is still there")
	}
	if err := s.Unstage(ctx, "home", "w1/assets/p1/x.png"); codeOf(err) != "bad_request" {
		t.Fatalf("unstaging an asset: %v", err)
	}
	if len(noted) != 6 || !slices.ContainsFunc(noted, func(n string) bool {
		return n == "machine:worker asset.refused"+fmt.Sprint(map[string]any{"project": "p1", "path": "renders/frame.png", "what": "promote"})
	}) {
		t.Fatalf("noted %q", noted)
	}
	if _, err := New(Config{}, "w1", slog.Default()).Promote(ctx, "home", "p1", key, "x", "y"); codeOf(err) != "unavailable" {
		t.Fatalf("with no bucket: %v", err)
	}
}
