package lease

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/broker/pkg/lease/baotest"
)

func keysFor(f *baotest.KV) Keys {
	return Keys{Addr: f.URL, TokenFile: f.TokenFile, Mount: "transit", KV: "secret"}
}

func TestOpenWithoutOpenBaoIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Open(t.Context(), "w1", Keys{}); err == nil || !strings.Contains(err.Error(), "OpenBao") {
		t.Fatalf("Open with no OpenBao = %v, want a refusal naming it", err)
	}
}

func TestOpenFailsWhenOpenBaoRefusesTheBroker(t *testing.T) {
	t.Parallel()
	f := baotest.New(t)
	f.SetDown(true)
	if _, err := Open(t.Context(), "acme", keysFor(f)); err == nil || !strings.Contains(err.Error(), "workspaces/acme") {
		t.Fatalf("Open = %v, want an error that names the workspace's folder", err)
	}
}

// Each workspace's values are a secret a connector in its own folder; the GitHub token is one too.
func TestValuesAreKeptPerWorkspaceInOpenBao(t *testing.T) {
	t.Parallel()
	f := baotest.New(t)
	a, err := Open(t.Context(), "w1", keysFor(f))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(t.Context(), "w2", keysFor(f))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SetValuesAt(t.Context(), "connection", "stripe", map[string]string{"STRIPE_KEY": "sk", "HOOK": "wh"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := a.PutNamed(t.Context(), "github_token", "github", "ghp_x"); err != nil {
		t.Fatal(err)
	}
	if got, err := a.Values(t.Context(), "connection", "stripe"); err != nil || got["STRIPE_KEY"] != "sk" || len(got) != 2 {
		t.Fatalf("Values = %v, %v", got, err)
	}
	if got, err := a.Named(t.Context(), "github_token", "github"); err != nil || got != "ghp_x" {
		t.Fatalf("Named = %q, %v", got, err)
	}
	if got, err := b.Values(t.Context(), "connection", "stripe"); err != nil || len(got) != 0 {
		t.Fatalf("another workspace read %v, %v", got, err)
	}
	if _, err := b.Named(t.Context(), "github_token", "github"); err == nil {
		t.Fatal("another workspace's token was read")
	}
	paths := f.Paths()
	slices.Sort(paths)
	if want := []string{"workspaces/w1/check", "workspaces/w1/connectors/stripe", "workspaces/w1/github-token", "workspaces/w2/check"}; !slices.Equal(paths, want) {
		t.Fatalf("the store holds %v, want %v", paths, want)
	}
	if err := a.Delete(t.Context(), "connection", "stripe"); err != nil || f.Secret("workspaces/w1/connectors/stripe") != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := a.SetValuesAt(t.Context(), "env_var", "x", map[string]string{"X": "y"}, 0); err == nil {
		t.Fatal("a value of an old kind was kept")
	}
}
