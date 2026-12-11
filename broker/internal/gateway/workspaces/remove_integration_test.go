//go:build integration

package workspaces

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A broker that does not let go of the workspace stops the removal after its people can no longer sign in; the
// removal says so, and the same command finishes it once the broker closed it. A broker that starts meanwhile
// does not open it again.
func TestARemovalThatStopsSaysWhatIsLeftAndFinishesWhenRunAgain(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.Workspaces = true
	h := started(t, cfg)
	id, schema, riley := claimedWorkspace(t, h, cfg, "riley")
	if _, err := h.server(t.Context(), id); err != nil {
		t.Fatalf("server: %v", err)
	}
	r, err := Remove(t.Context(), cfg, id, true, 300*time.Millisecond, slog.New(slog.DiscardHandler))
	if err == nil || !strings.Contains(err.Error(), "run the command again") || len(r.Done) != 1 {
		t.Fatalf("Remove while the broker serves it = %v, done %v; want it stopped after the sign-ins", err, r.Done)
	}
	if w := get(h.appMux(), http.MethodGet, "/v1/backups/p1", riley); w.Code != http.StatusUnauthorized {
		t.Fatalf("a sign-in after the first step: %d", w.Code)
	}
	var schemas int
	if err := h.pool.QueryRow(t.Context(), `SELECT count(*) FROM information_schema.schemata WHERE schema_name = $1`, schema).Scan(&schemas); err != nil || schemas != 1 {
		t.Fatalf("the schema of a workspace the broker still serves was dropped: %d %v", schemas, err)
	}
	list, err := List(t.Context(), cfg)
	if err != nil || !strings.Contains(list, id+"\t\"riley's\"\tremoval not finished") {
		t.Fatalf("List = %q, %v", list, err)
	}

	h.closeRemoved(t.Context())
	again := started(t, cfg)
	if _, open := again.servers[id]; open {
		t.Fatal("a broker started during the removal opened the workspace")
	}
	if _, err := again.server(t.Context(), id); err == nil {
		t.Fatal("the workspace being removed opened on request")
	}
	if r, err := Remove(t.Context(), cfg, id, true, time.Second, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("Remove again: %v (%v)", err, r)
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "workspaces", id)); !os.IsNotExist(err) {
		t.Fatalf("the folder after the second run: %v", err)
	}
	if _, err := Remove(t.Context(), cfg, id, true, time.Second, slog.New(slog.DiscardHandler)); err == nil || !strings.Contains(err.Error(), "no workspace") {
		t.Fatalf("Remove of a removed workspace = %v", err)
	}
}

func TestAWorkspaceNobodyClaimedIsRemovedAndItsLinkClaimsNothing(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.Workspaces = true
	h := started(t, cfg)
	link, err := Add(t.Context(), cfg, "Acme")
	if err != nil {
		t.Fatal(err)
	}
	var id string
	if err := h.pool.QueryRow(t.Context(), `SELECT id FROM workspaces WHERE id <> $1`, h.home).Scan(&id); err != nil {
		t.Fatal(err)
	}
	list, err := List(t.Context(), cfg)
	if err != nil || !strings.Contains(list, h.home+"\t\"\"\tthe first") || !strings.Contains(list, id+"\t\"Acme\"\tnot claimed yet") {
		t.Fatalf("List = %q, %v", list, err)
	}
	if _, err := Remove(t.Context(), cfg, id, true, time.Second, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	_, token, _ := strings.Cut(link, "#setup=")
	if _, ok := h.claim(t.Context(), token); ok {
		t.Fatal("the link of a removed workspace claims it")
	}
	if _, err := Remove(t.Context(), cfg, h.home, true, time.Second, slog.New(slog.DiscardHandler)); err == nil || !strings.Contains(err.Error(), "first") {
		t.Fatalf("Remove of the first workspace = %v", err)
	}
}
