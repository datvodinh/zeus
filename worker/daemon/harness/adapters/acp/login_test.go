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
	"example.com/app/worker/daemon/harness/adapters/acp/quirks"
)

func TestOpenCodeSignedInReadsItsAuthFile(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		file string
		want bool
	}{
		"a ChatGPT sign-in":          {`{"openai":{"type":"oauth","refresh":"r"}}`, true},
		"beside another provider":    {`{"anthropic":{"type":"api"},"openai":{"type":"oauth"}}`, true},
		"an OpenAI key, not ChatGPT": {`{"openai":{"type":"api","key":"sk"}}`, false},
		"another provider only":      {`{"anthropic":{"type":"oauth"}}`, false},
		"an empty object":            {`{}`, false},
		"an empty file":              {``, false},
		"a truncated file":           {`{"openai":{"type":"oau`, false},
		"the wrong shape":            {`{"openai":"oauth"}`, false},
		"an array":                   {`[{"type":"oauth"}]`, false},
		"a megabyte of noise":        {strings.Repeat("x", 1<<20), false},
	}
	for name, c := range cases {
		home := t.TempDir()
		dir := filepath.Join(quirks.DataDirs(home)["XDG_DATA_HOME"], "opencode")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(c.file), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := OpenCodeSignedIn(home); got != c.want {
			t.Errorf("%s: signed in = %v, want %v", name, got, c.want)
		}
	}
	if OpenCodeSignedIn(t.TempDir()) {
		t.Error("a home with no auth file counts as signed in")
	}
}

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
func asLogin(t *testing.T, mode string) *rec {
	t.Helper()
	r := &rec{env: filepath.Join(t.TempDir(), "env.txt")}
	t.Setenv(fakeVar, "login")
	t.Setenv(loginVar, mode)
	t.Setenv(envVar, r.env)
	return r
}

func TestOpenCodeLoginHandsOverTheCodeAndEndsSignedIn(t *testing.T) {
	r := asLogin(t, "ok")
	t.Setenv("OPENAI_API_KEY", "sk-must-not-leak")
	home := t.TempDir()
	var got harness.Device
	before := time.Now()
	err := OpenCodeLogin(t.Context(), os.Args[0], home, func(d harness.Device) { got = d })
	if err != nil {
		t.Fatalf("OpenCodeLogin: %v", err)
	}
	if got.URL != "https://auth.example/device" || got.Code != "ABCD-1234" {
		t.Fatalf("device = %+v: the colours the CLI prints must not be part of it", got)
	}
	if got.Expires.Before(before.Add(DeviceTTL)) || got.Expires.After(time.Now().Add(DeviceTTL)) {
		t.Errorf("the code expires %v, want %v from now", got.Expires, DeviceTTL)
	}
	if !OpenCodeSignedIn(home) {
		t.Fatal("the sign-in is not under the home that was given")
	}
	args, env := r.agentEnv(t)
	if args != "auth login -p openai -m ChatGPT Pro/Plus (headless)" {
		t.Errorf("the CLI ran with %q", args)
	}
	if _, has := env["OPENAI_API_KEY"]; has {
		t.Error("the sign-in ran with a provider key from the daemon's environment")
	}
	if env["XDG_DATA_HOME"] != quirks.DataDirs(home)["XDG_DATA_HOME"] || !strings.Contains(env["OPENCODE_CONFIG_CONTENT"], `"autoupdate":false`) {
		t.Errorf("the CLI's environment: data %q, config %q", env["XDG_DATA_HOME"], env["OPENCODE_CONFIG_CONTENT"])
	}
}

func TestGrokLoginReadsGroksOwnWordingAndEndsSignedIn(t *testing.T) {
	r := asLogin(t, "ok")
	t.Setenv("XAI_API_KEY", "xai-must-not-leak")
	home := t.TempDir()
	var got harness.Device
	if err := GrokLogin(t.Context(), os.Args[0], home, func(d harness.Device) { got = d }); err != nil {
		t.Fatalf("GrokLogin: %v", err)
	}
	if got.URL != "https://x.example/device" || got.Code != "WXYZ-9876" {
		t.Fatalf("device = %+v", got)
	}
	if !GrokSignedIn(home) {
		t.Fatal("the sign-in is not under the home that was given")
	}
	args, env := r.agentEnv(t)
	if args != "login --device-auth" || env["GROK_HOME"] != home {
		t.Errorf("the CLI ran with %q and GROK_HOME=%q", args, env["GROK_HOME"])
	}
	if _, has := env["XAI_API_KEY"]; has {
		t.Error("the sign-in ran with a provider key from the daemon's environment")
	}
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
