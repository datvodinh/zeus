package remote

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/seam"
)

// bucket notes what the broker was asked to write, as which computer, and refuses a promotion whose bytes moved.
type bucket struct{ asked []string }

func (b *bucket) Promote(_ context.Context, host, project, key, p, sum string) (int64, error) {
	b.asked = append(b.asked, strings.Join([]string{"promote", host, project, key, p, sum}, " "))
	if sum == "moved" {
		return 0, seam.ErrStale
	}
	return 7, nil
}

func (b *bucket) Remove(_ context.Context, host, project, p string) error {
	b.asked = append(b.asked, strings.Join([]string{"remove", host, project, p}, " "))
	return nil
}

func (b *bucket) Unstage(_ context.Context, host, key string) error {
	b.asked = append(b.asked, strings.Join([]string{"unstage", host, key}, " "))
	return nil
}

// A project's computer has the broker write its project's assets: each call names the computer that asked, a
// promotion whose bytes moved comes back stale, and with no computer behind the question nothing is written.
func TestTheBrokerWritesAssetsForTheComputerThatAsks(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	if _, err := s.client.PromoteAsset(ctx, "p1", "k", "a.png", "abc"); codeOf(err) != "unavailable" {
		t.Fatalf("with no bucket: %v", err)
	}
	b := &bucket{}
	s.server.Bucket = b
	if n, err := s.client.PromoteAsset(ctx, "p1", "w/staging/m/p1/t/a.png", "a.png", "abc"); err != nil || n != 7 {
		t.Fatalf("promote: %d, %v", n, err)
	}
	if _, err := s.client.PromoteAsset(ctx, "p1", "k", "a.png", "moved"); !errors.Is(err, seam.ErrStale) {
		t.Fatalf("a promotion whose bytes moved: %v", err)
	}
	if err := s.client.RemoveAsset(ctx, "p1", "a.png"); err != nil {
		t.Fatal(err)
	}
	if err := s.client.Unstage(ctx, "w/staging/m/p1/t/a.png"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"promote host1 p1 w/staging/m/p1/t/a.png a.png abc", "promote host1 p1 k a.png moved",
		"remove host1 p1 a.png", "unstage host1 w/staging/m/p1/t/a.png",
	}
	if strings.Join(b.asked, "\n") != strings.Join(want, "\n") {
		t.Fatalf("asked:\n%s", strings.Join(b.asked, "\n"))
	}
	s.from = ""
	if err := s.client.RemoveAsset(ctx, "p1", "a.png"); codeOf(err) != "forbidden" || len(b.asked) != len(want) {
		t.Fatalf("with no computer behind it: %v, %v", err, b.asked)
	}
}
