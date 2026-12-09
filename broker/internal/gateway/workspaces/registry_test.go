package workspaces

import (
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/broker/internal/server"
	"example.com/app/shared/db/gen/store"
)

func TestSchemaNameAllowsOnlyWhatIsSafeInAStatement(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"ws_a":                           true,
		"ws_0123456789abcdefghijklmnopq": true,
		"ws_" + strings.Repeat("a", 40):  true,
		"ws_" + strings.Repeat("a", 41):  false,
		"ws_":                            false,
		"":                               false,
		"public":                         false,
		"ws_A":                           false,
		"ws_a-b":                         false,
		"ws_a_b":                         false,
		"ws_a; DROP SCHEMA public":       false,
		"ws_a\n":                         false,
		" ws_a":                          false,
		"xws_a":                          false,
		`ws_a"`:                          false,
		"ws_é":                           false,
	}
	for name, want := range cases {
		if got := schemaName.MatchString(name); got != want {
			t.Errorf("schema name %q allowed = %v, want %v", name, got, want)
		}
	}
}

func TestWorkspaceConfigOfTheFirstWorkspaceIsTheBrokersOwn(t *testing.T) {
	t.Parallel()
	h := &Host{cfg: server.Config{DataDir: "/data", DatabaseURL: "postgres://db/app?sslmode=disable", PublicURL: "https://app.example"}}
	cfg, err := workspaceConfig(t.Context(), h, store.Workspace{ID: "w_1", SchemaName: homeSchema, Dir: ""})
	if err != nil {
		t.Fatalf("workspaceConfig: %v", err)
	}
	if cfg.DataDir != "/data" || cfg.DatabaseURL != h.cfg.DatabaseURL || cfg.PublicURL != h.cfg.PublicURL {
		t.Fatalf("config = %q %q, want the broker's folder and database as they are", cfg.DataDir, cfg.DatabaseURL)
	}
}

func TestWorkspaceConfigRefusesASchemaNameItCannotPutInAStatement(t *testing.T) {
	t.Parallel()
	h := &Host{cfg: server.Config{DataDir: "/data", DatabaseURL: "postgres://db/app"}}
	for _, name := range []string{"", "ws_", "ws_a; DROP SCHEMA public", "Public", "ws_A"} {
		cfg, err := workspaceConfig(t.Context(), h, store.Workspace{ID: "w_2", SchemaName: name, Dir: filepath.Join("workspaces", "w_2")})
		if err == nil || !strings.Contains(err.Error(), "w_2") {
			t.Errorf("schema %q: err = %v, want a refusal that names the workspace", name, err)
		}
		if cfg.DatabaseURL != h.cfg.DatabaseURL {
			t.Errorf("schema %q changed the database URL to %q", name, cfg.DatabaseURL)
		}
	}
}
