package workspaces

import (
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func TestRemoveRefuses(t *testing.T) {
	t.Parallel()
	// Without -yes nothing is asked of the database: this one does not exist.
	cfg := server.Config{DataDir: t.TempDir(), DatabaseURL: "postgres://nobody@127.0.0.1:1/none?connect_timeout=1"}
	if _, err := Remove(t.Context(), cfg, "w_b", false, time.Second, slog.New(slog.DiscardHandler)); !errors.Is(err, errNeedYes) {
		t.Fatalf("Remove without -yes = %v, want the -yes refusal", err)
	}

	first := store.Workspace{ID: "w_a", SchemaName: homeSchema, Dir: ""}
	ok := store.Workspace{ID: "w_b", SchemaName: "ws_b", Dir: filepath.Join("workspaces", "w_b")}
	all := []store.Workspace{
		first, ok,
		{ID: "w_c", SchemaName: "ws_b", Dir: filepath.Join("workspaces", "w_c")},
		{ID: "w_d", SchemaName: "ws_d", Dir: filepath.Join("workspaces", "w_b")},
		{ID: "w_e", SchemaName: "ws_e", Dir: ""},
		{ID: "w_f", SchemaName: homeSchema, Dir: filepath.Join("workspaces", "w_f")},
		{ID: "w_g", SchemaName: "ws_g", Dir: filepath.Join("workspaces", "..", "w_g")},
		{ID: "W_H", SchemaName: "ws_H", Dir: filepath.Join("workspaces", "W_H")},
	}
	for id, want := range map[string]string{
		"":     "name the workspace",
		"w_zz": "no workspace",
		"w_a":  "first",
		"w_c":  "not its own",
		"w_d":  "not its own",
		"w_e":  "not its own",
		"w_f":  "first",
		"w_g":  "not its own",
		"W_H":  "not its own",
	} {
		if _, err := removable(id, all, first.ID); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("removable(%q) = %v, want a refusal that says %q", id, err, want)
		}
	}
	if ws, err := removable("w_b", all, first.ID); err != nil || ws.ID != "w_b" {
		t.Fatalf("removable(w_b) = %v, %v; want the workspace", ws.ID, err)
	}
}
