package acp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

func TestGrokSignedInNeedsAKeyAndARefreshToken(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		file string
		want bool
	}{
		"a sign-in":             {`{"default":{"key":"k","refresh_token":"r"}}`, true},
		"one of two profiles":   {`{"a":{"key":"k"},"b":{"key":"k","refresh_token":"r"}}`, true},
		"a key with no refresh": {`{"default":{"key":"k"}}`, false},
		"a refresh with no key": {`{"default":{"refresh_token":"r"}}`, false},
		"an empty object":       {`{}`, false},
		"an empty file":         {``, false},
		"a truncated file":      {`{"default":{"key":"k","refresh_tok`, false},
		"the wrong shape":       {`{"default":["k","r"]}`, false},
		"a megabyte of noise":   {strings.Repeat("{", 1<<20), false},
	}
	for name, c := range cases {
		home := t.TempDir()
		if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(c.file), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := GrokSignedIn(home); got != c.want {
			t.Errorf("%s: signed in = %v, want %v", name, got, c.want)
		}
	}
	if GrokSignedIn(t.TempDir()) {
		t.Error("a home with no auth file counts as signed in")
	}
}

// asLogin makes this test's CLIs the fake device sign-in behaving as mode; it returns where the CLI leaves its
// arguments and environment.
func asLogin(t *testing.T, mode string) {
	t.Helper()
	t.Setenv(fakeVar, "login")
	t.Setenv(loginVar, mode)
	t.Setenv(envVar, filepath.Join(t.TempDir(), "env.txt"))
}

func TestADeviceLoginThatFailsSaysHow(t *testing.T) {
	cases := []struct {
		name, mode string
		noDevice   bool
		code       bool
		want       string
	}{
		{"no code comes", "nocode", true, false, "checking\nnetwork is unreachable"},
		{"the CLI ends without a sign-in", "notsigned", false, true, "the sign-in did not finish: "},
		{"the CLI fails after the code", "failafter", false, true, "the code was denied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			asLogin(t, c.mode)
			gotCode := false
			err := OpenCodeLogin(t.Context(), os.Args[0], t.TempDir(), func(harness.Device) { gotCode = true })
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("OpenCodeLogin = %v, want it to say %q", err, c.want)
			}
			if errors.Is(err, harness.ErrNoDevice) != c.noDevice || gotCode != c.code {
				t.Fatalf("no device = %v, code handed over = %v: %v", errors.Is(err, harness.ErrNoDevice), gotCode, err)
			}
			if strings.Contains(err.Error(), "\x1b[") {
				t.Fatalf("the error carries the CLI's colours: %q", err)
			}
		})
	}
}

func TestADeviceLoginWhoseBinaryIsMissingCannotStart(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "no-such-cli")
	for name, login := range map[string]func(context.Context, string, string, func(harness.Device)) error{"opencode": OpenCodeLogin, "grok": GrokLogin} {
		err := login(t.Context(), missing, t.TempDir(), func(harness.Device) { t.Errorf("%s handed over a code", name) })
		if !errors.Is(err, harness.ErrNoDevice) {
			t.Errorf("%s: %v, want ErrNoDevice", name, err)
		}
	}
}

func TestStoppingADeviceLoginEndsItBeforeAndAfterTheCode(t *testing.T) {
	for _, mode := range []string{"silent", "wait"} {
		t.Run(mode, func(t *testing.T) {
			asLogin(t, mode)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "silent" {
				time.AfterFunc(200*time.Millisecond, cancel)
			}
			done := make(chan error, 1)
			go func() { done <- GrokLogin(ctx, os.Args[0], t.TempDir(), func(harness.Device) { cancel() }) }()
			select {
			case err := <-done:
				if err == nil || err.Error() != "the sign-in was stopped" {
					t.Fatalf("GrokLogin = %v", err)
				}
			case <-time.After(30 * time.Second):
				t.Fatal("a stopped sign-in kept waiting")
			}
		})
	}
}
