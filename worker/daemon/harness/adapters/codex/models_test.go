package codex

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.com/app/worker/daemon/harness"
)

func TestModelsReadsEveryPageOfTheServersList(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "signed-out")
	models, version, err := Adapter{}.Models(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if version != "0.99.1" {
		t.Errorf("version = %q", version)
	}
	if len(models) != 2 {
		t.Fatalf("want two models (the one without an id left out), got %v", models)
	}
	a, b := models[0], models[1]
	if a.GetId() != "gpt-main" || a.GetName() != "GPT Main" || a.GetDescription() != "The usual one" || !a.GetIsDefault() || a.GetHidden() ||
		a.GetProvider() != "OpenAI" || a.GetDefaultEffort() != "medium" || !slices.Equal(a.GetEfforts(), []string{"low", "high"}) {
		t.Errorf("first = %v", a)
	}
	if b.GetId() != "gpt-hidden" || b.GetName() != "gpt-hidden" || !b.GetHidden() || b.GetIsDefault() {
		t.Errorf("second = %v", b)
	}
	var cursors []string
	for _, m := range calls(t, dir) {
		if m.Method == "model/list" {
			cursors = append(cursors, string(m.Params))
		}
		if m.Method == "account/login/start" {
			t.Error("a sign-in was sent without a key")
		}
	}
	if !slices.Equal(cursors, []string{`{}`, `{"cursor":"p2"}`}) {
		t.Errorf("pages asked for: %q", cursors)
	}
}

func TestModelsSignsInWithTheKeyFirst(t *testing.T) {
	t.Parallel()
	spec, dir := fakeSpec(t, "signed-out")
	spec.HomeDir = t.TempDir()
	spec.Env[KeyEnv] = "sk-leased"
	if _, _, err := (Adapter{}).Models(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, m := range calls(t, dir) {
		if m.Method == "account/login/start" || m.Method == "model/list" {
			order = append(order, m.Method)
		}
	}
	if len(order) != 3 || order[0] != "account/login/start" {
		t.Fatalf("calls = %q", order)
	}
}

func TestModelsStopsAfterTwentyPagesOfAListThatNeverEnds(t *testing.T) {
	t.Parallel()
	spec, _ := fakeSpec(t, "models-endless")
	models, _, err := Adapter{}.Models(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 20 {
		t.Fatalf("got %d models", len(models))
	}
}

func TestModelsReportsEachFailure(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, mode, key, want string
	}{
		{"the list is refused", "models-error", "", "model/list: the list is not available"},
		{"the key is rejected", "bad-key", "sk-wrong", "account/login/start: that key is not valid"},
		{"the server exits", "no-init", "", "codex: the config is broken"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			spec, _ := fakeSpec(t, c.mode)
			if c.key != "" {
				spec.Env[KeyEnv] = c.key
			}
			models, _, err := Adapter{}.Models(context.Background(), spec)
			if err == nil || err.Error() != c.want || models != nil {
				t.Fatalf("got %v, %v; want %q", models, err, c.want)
			}
		})
	}
	_, _, err := Adapter{}.Models(context.Background(), harness.Spec{Binary: filepath.Join(t.TempDir(), "no-such-codex")})
	if err == nil || !strings.Contains(err.Error(), "start ") {
		t.Fatalf("missing binary: err = %v", err)
	}
}

func TestVersionOfReadsTheUserAgent(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"daemon/0.166.0 (Ubuntu 24.04; x86_64) xterm": "0.166.0",
		"codex_cli_rs/1.2.3":                          "1.2.3",
		"daemon":                                      "",
		"":                                            "",
		"no slash here/later":                         "",
		"a/b/c rest":                                  "b/c",
	}
	for ua, want := range cases {
		if got := versionOf(ua); got != want {
			t.Errorf("versionOf(%q) = %q, want %q", ua, got, want)
		}
	}
}
