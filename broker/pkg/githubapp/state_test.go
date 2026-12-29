package githubapp

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestClaimIsOneUse(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	state, _, err := begin(dir, link{Name: "app"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := claim(dir, "wrong", "c1", now); !errors.Is(err, errRefused) {
		t.Fatalf("wrong state: %v", err)
	}
	if err := claim(dir, state, "c1", now); err != nil {
		t.Fatal(err)
	}
	if err := claim(dir, state, "c2", now); !errors.Is(err, errRefused) {
		t.Fatalf("used state: %v", err)
	}
	if got := take(dir); got != "c1" {
		t.Fatalf("code %q", got)
	}
	if got := take(dir); got != "" {
		t.Fatalf("code read twice: %q", got)
	}
}

func TestOneLinkWaitsAtATime(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if _, _, err := begin(dir, link{Name: "app"}, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := begin(dir, link{Name: "app"}, now); !errors.Is(err, errWaiting) {
		t.Fatalf("second link: %v", err)
	}
	if _, _, err := begin(dir, link{Name: "app"}, now.Add(TTL)); err != nil {
		t.Fatalf("after the first expired: %v", err)
	}
}

func TestBeginRefusesALeftoverKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, KeyFile), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := begin(dir, link{Name: "app"}, time.Now()); err == nil {
		t.Fatal("began with a key from an earlier run")
	}
}

func TestForgetLeavesAnotherLink(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, link{Name: "app"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	forget(dir, "other")
	if _, err := readLink(dir); err != nil {
		t.Fatal("forgot a link that was not its own")
	}
	forget(dir, state)
	if _, err := readLink(dir); err == nil {
		t.Fatal("link still there")
	}
}
