package codex

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

// These tests are not parallel: SignedIn and DeviceLogin take no environment, so the fake's mode is set on this process.

func TestSignedInSaysWhetherTheHomeHasASignIn(t *testing.T) {
	cases := []struct {
		mode string
		want bool
	}{
		{"signed-in", true},
		{"signed-out", false},
		{"no-auth-needed", true},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			exe, _ := fakeEnv(t, c.mode)
			got, err := SignedIn(context.Background(), exe, t.TempDir())
			if err != nil || got != c.want {
				t.Fatalf("SignedIn = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}

func TestSignedInReportsWhyItCouldNotTell(t *testing.T) {
	t.Run("the account read fails", func(t *testing.T) {
		exe, _ := fakeEnv(t, "account-error")
		if _, err := SignedIn(context.Background(), exe, t.TempDir()); err == nil || err.Error() != "account/read: the account could not be read" {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("the server exits", func(t *testing.T) {
		exe, _ := fakeEnv(t, "no-init")
		if _, err := SignedIn(context.Background(), exe, t.TempDir()); err == nil || err.Error() != "codex: the config is broken" {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("the binary is missing", func(t *testing.T) {
		if _, err := SignedIn(context.Background(), filepath.Join(t.TempDir(), "no-such-codex"), t.TempDir()); err == nil || !strings.Contains(err.Error(), "start ") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestDeviceLoginShowsTheCodeAndReturnsWhenThePersonFinishes(t *testing.T) {
	exe, dir := fakeEnv(t, "login-ok")
	var shown []Device
	before := time.Now()
	if err := DeviceLogin(context.Background(), exe, t.TempDir(), func(d Device) { shown = append(shown, d) }); err != nil {
		t.Fatal(err)
	}
	if len(shown) != 1 {
		t.Fatalf("the code was shown %d times", len(shown))
	}
	d := shown[0]
	if d.Code != "ABCD-1234" || d.URL != "https://auth.example/device" {
		t.Errorf("device = %+v", d)
	}
	if d.Expires.Before(before.Add(DeviceTTL)) || d.Expires.After(time.Now().Add(DeviceTTL)) {
		t.Errorf("expires %v, want %v from now", d.Expires, DeviceTTL)
	}
	if login, ok := call(t, dir, "account/login/start"); !ok || string(login.Params) != `{"type":"chatgptDeviceCode"}` {
		t.Errorf("login params = %s", login.Params)
	}
}

func TestDeviceLoginReportsASignInThatDidNotFinish(t *testing.T) {
	cases := []struct{ mode, want string }{
		{"login-denied", "the person said no"},
		{"login-failed-quietly", "the sign-in did not finish"},
		{"login-exit", "codex: lost the network"},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			exe, _ := fakeEnv(t, c.mode)
			shown := 0
			err := DeviceLogin(context.Background(), exe, t.TempDir(), func(Device) { shown++ })
			if err == nil || err.Error() != c.want {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
			if errors.Is(err, harness.ErrNoDevice) {
				t.Error("a sign-in that showed its code was reported as one that could not start")
			}
			if shown != 1 {
				t.Errorf("the code was shown %d times", shown)
			}
		})
	}
}

func TestDeviceLoginThatCannotStartIsErrNoDevice(t *testing.T) {
	cases := []struct{ mode, bin, why string }{
		{"login-refused", "", "device sign-in is off"},
		{"no-init", "", "codex: the config is broken"},
		{"signed-in", "no-such-codex", "start "},
	}
	for _, c := range cases {
		t.Run(c.mode+c.bin, func(t *testing.T) {
			exe, _ := fakeEnv(t, c.mode)
			if c.bin != "" {
				exe = filepath.Join(t.TempDir(), c.bin)
			}
			err := DeviceLogin(context.Background(), exe, t.TempDir(), func(Device) { t.Error("a code was shown") })
			if !errors.Is(err, harness.ErrNoDevice) || !strings.Contains(err.Error(), c.why) {
				t.Fatalf("err = %v, want ErrNoDevice with %q", err, c.why)
			}
		})
	}
}

func TestDeviceLoginStopsWhenTheCallerGivesUp(t *testing.T) {
	exe, _ := fakeEnv(t, "login-never-finishes")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- DeviceLogin(ctx, exe, t.TempDir(), func(Device) { cancel() }) }()
	select {
	case err := <-done:
		if err == nil || err.Error() != "the sign-in was stopped" {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("DeviceLogin kept waiting after its context ended")
	}
}
