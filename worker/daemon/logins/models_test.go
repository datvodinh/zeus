package logins

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListModelsRefusals(t *testing.T) {
	bare(t)
	d, _ := service(t, nil)
	ctx := context.Background()
	if _, _, _, err := d.listModels(ctx, "no-such-harness"); err == nil || !strings.Contains(err.Error(), "no-such-harness") {
		t.Fatalf("unknown harness: %v", err)
	}
	if _, _, _, err := d.listModels(ctx, "script"); !errors.Is(err, errNoList) {
		t.Fatalf("a harness with no list: %v", err)
	}
	if _, _, login, err := d.listModels(ctx, "codex"); !errors.Is(err, errNoCLI) || login != "subscription" {
		t.Fatalf("a CLI that is not installed: %v (login %q)", err, login)
	}
}

func TestListModelsAsksCodexWithTheSignInARunWouldUse(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		key       string
		signedIn  bool
		wantLogin string
		wantHome  string
	}{
		{name: "the sign-in", signedIn: true, wantLogin: "subscription", wantHome: "codex"},
		{name: "a key when not signed in", key: "sk-test", wantLogin: "api_key", wantHome: "codex-key"},
		{name: "the sign-in wins over a key", key: "sk-test", signedIn: true, wantLogin: "subscription", wantHome: "codex"},
		{name: "neither: the CLI's own list", wantLogin: "subscription", wantHome: "codex"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bare(t)
			t.Setenv(fakeCodexEnv, "out")
			t.Setenv("OPENAI_API_KEY", c.key)
			d, dir := service(t, map[string]string{"codex": self})
			if c.signedIn {
				write(t, filepath.Join(dir, "homes", "codex", "auth.json"), "{}")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			models, version, login, err := d.listModels(ctx, "codex")
			if err != nil {
				t.Fatal(err)
			}
			if login != c.wantLogin || version != "0.9.1" {
				t.Fatalf("login %q version %q", login, version)
			}
			if len(models) != 1 || models[0].Id != "gpt-test" || models[0].Name != "GPT Test" || !models[0].IsDefault {
				t.Fatalf("models %v", models)
			}
			if _, err := os.Stat(filepath.Join(dir, "homes", c.wantHome)); err != nil {
				t.Fatalf("the list was not read in homes/%s: %v", c.wantHome, err)
			}
			if c.wantHome == "codex" {
				if _, err := os.Stat(filepath.Join(dir, "homes", "codex-key")); err == nil {
					t.Fatal("the key's home was made for a list read on the sign-in")
				}
			}
		})
	}
}
