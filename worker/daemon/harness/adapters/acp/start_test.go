package acp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartFailsWhenTheKeyIsRefused(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "authfail")
	s.Env["FAKE_API_KEY"] = "bad"
	_, err := a.Start(context.Background(), s)
	if err == nil || !strings.Contains(err.Error(), "the key was refused") {
		t.Fatalf("Start error = %v", err)
	}
	if n := len(r.sent(t, "session/new")); n != 0 {
		t.Errorf("a session was opened after the sign-in failed")
	}
}

func TestStartErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		opts string
		want string
	}{
		{"the agent dies before it answers", "initcrash", "fatal: config is broken"},
		{"the agent refuses the protocol", "initerror", "unsupported protocol version"},
		{"the agent cannot open a session", "newfail", "not signed in"},
	}
	for _, c := range cases {
		a, s, _ := newFake(t, c.opts)
		s.Prompt = "hi"
		p, err := a.Start(context.Background(), s)
		if err == nil {
			p.Kill()
			t.Errorf("%s: Start returned no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not say %q", c.name, err, c.want)
		}
	}
}

func TestStartFailsWhenTheBinaryIsMissing(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t)
	s.Binary = filepath.Join(t.TempDir(), "no-such-agent")
	_, err := a.Start(context.Background(), s)
	if err == nil || !strings.Contains(err.Error(), "start "+s.Binary) {
		t.Fatalf("Start error = %v", err)
	}
	if keyDir, _ := r.setup(); keyDir == "" {
		t.Error("Setup did not run")
	} else if _, err := os.Stat(keyDir); !os.IsNotExist(err) {
		t.Errorf("the key folder outlived the failed start: %v", err)
	}
}

func TestStartFailsWhenSetupFailsAndLeavesNoKeyFolder(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t)
	r.setupErr = errors.New("cannot write the settings")
	_, err := a.Start(context.Background(), s)
	if err == nil || err.Error() != "cannot write the settings" {
		t.Fatalf("Start error = %v", err)
	}
	if keyDir, _ := r.setup(); keyDir == "" {
		t.Error("Setup did not run")
	} else if _, err := os.Stat(keyDir); !os.IsNotExist(err) {
		t.Errorf("the key folder outlived the failed setup: %v", err)
	}
	if _, err := os.Stat(r.env); !os.IsNotExist(err) {
		t.Error("the agent was started all the same")
	}
}

func TestStartFailsWhenTheHomeCannotBeMade(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.HomeDir = filepath.Join(blocker, "home")
	if _, err := a.Start(context.Background(), s); err == nil {
		t.Fatal("Start made a home under a file")
	}
}

func TestStartFailsWhenTheAgentTakesNoModel(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "noconfig", "nosetmodel")
	s.Prompt, s.Model = "hi", "m1"
	_, err := a.Start(context.Background(), s)
	if err == nil || !strings.Contains(err.Error(), "set model m1") {
		t.Fatalf("Start error = %v", err)
	}
	if len(r.sent(t, "session/prompt")) != 0 {
		t.Error("a prompt went out on the wrong model")
	}
}
