package githubapp

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLinkKeepsOnlyTheHash(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, "acme", "app", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, linkFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), state) || !strings.Contains(string(b), hashOf(state)) {
		t.Fatalf("link file %s", b)
	}
	if fi, _ := os.Stat(filepath.Join(dir, linkFile)); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
}

func TestClaimIsOneUse(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	state, _, err := begin(dir, "", "app", now)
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

func TestLinkExpires(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	state, _, err := begin(dir, "", "app", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := check(dir, state, now.Add(TTL)); !errors.Is(err, errExpired) {
		t.Fatalf("after %v: %v", TTL, err)
	}
	if err := claim(dir, state, "c", now.Add(TTL+time.Second)); !errors.Is(err, errExpired) || take(dir) != "" {
		t.Fatalf("claim after expiry: %v", err)
	}
}

func TestOneLinkWaitsAtATime(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	if _, _, err := begin(dir, "", "app", now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := begin(dir, "", "app", now); !errors.Is(err, errWaiting) {
		t.Fatalf("second link: %v", err)
	}
	if _, _, err := begin(dir, "", "app", now.Add(TTL)); err != nil {
		t.Fatalf("after the first expired: %v", err)
	}
}

func TestBeginRefusesALeftoverKey(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, KeyFile), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := begin(dir, "", "app", time.Now()); err == nil {
		t.Fatal("began with a key from an earlier run")
	}
}

func TestForgetLeavesAnotherLink(t *testing.T) {
	dir := t.TempDir()
	state, _, err := begin(dir, "", "app", time.Now())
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
