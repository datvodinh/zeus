//go:build integration

package server

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
	"example.com/app/shared/seam/remote"
)

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
}

func audits(t *testing.T, pool *pgxpool.Pool, action string) []map[string]string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT actor, detail FROM audit WHERE action = $1 ORDER BY id`, action)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []map[string]string
	for rows.Next() {
		var actor string
		var raw []byte
		if err := rows.Scan(&actor, &raw); err != nil {
			t.Fatal(err)
		}
		d := map[string]string{}
		_ = json.Unmarshal(raw, &d)
		d["actor"] = actor
		out = append(out, d)
	}
	return out
}

func TestSaveRuleAddsToTheSavedRulesInOrder(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	h := controlHost{s}
	for _, rule := range []string{`{"action":"shell","allow":true}`, `{"action":"network","allow":false}`} {
		if err := h.SaveRule(t.Context(), []byte(rule)); err != nil {
			t.Fatalf("SaveRule: %v", err)
		}
	}
	raw, err := store.New(pool).GetSetting(t.Context(), "policy.saved")
	if err != nil {
		t.Fatal(err)
	}
	var saved []map[string]any
	if err := json.Unmarshal(raw, &saved); err != nil || len(saved) != 2 || saved[0]["action"] != "shell" || saved[1]["action"] != "network" {
		t.Fatalf("policy.saved = %s (%v), want both rules in the order they were saved", raw, err)
	}
}

func addProject(t *testing.T, pool *pgxpool.Pool, id, name string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `INSERT INTO projects (id, name) VALUES ($1, $2)`, id, name); err != nil {
		t.Fatal(err)
	}
}

func (s *Server) onComputer(t *testing.T, machine, id, name string) {
	t.Helper()
	if err := s.homes.SetProjectHome(t.Context(), id, machine); err != nil {
		t.Fatal(err)
	}
	s.homes.SaveProject(t.Context(), &pb.Project{Id: id, Name: name, CoordinatorMachine: machine})
}

func TestProjectsAreTheBrokersOwnAndTheOnesOnComputersByName(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	addProject(t, pool, "p-b", "Beta")
	addProject(t, pool, "p-a", "Alpha")
	addProject(t, pool, "p-moved", "Stale name")
	s.onComputer(t, "m1", "p-moved", "Gamma")
	s.onComputer(t, "m1", "p-far", "Aardvark")

	got, err := controlHost{s}.Projects(t.Context())
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	want := []seam.ProjectName{{ID: "p-far", Name: "Aardvark"}, {ID: "p-a", Name: "Alpha"}, {ID: "p-b", Name: "Beta"}, {ID: "p-moved", Name: "Gamma"}}
	if !slices.Equal(got, want) {
		t.Fatalf("Projects = %v, want %v", got, want)
	}
}

func TestMessageProjectRefusesAComputerThatDoesNotHoldTheSenderOrAnUnknownProject(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	addProject(t, pool, "p-here", "Here")
	s.onComputer(t, "m1", "p-far", "Far")
	h := controlHost{s}

	err := h.MessageProject(remote.From(t.Context(), "m2"), seam.ProjectMessage{From: "p-far", To: "p-here", Text: "hi"})
	wantCode(t, err, "forbidden")
	err = h.MessageProject(remote.From(t.Context(), "m1"), seam.ProjectMessage{From: "p-here", To: "p-far", Text: "hi"})
	wantCode(t, err, "forbidden")
	err = h.MessageProject(remote.From(t.Context(), "m1"), seam.ProjectMessage{From: "p-far", To: "p-nowhere", Text: "hi"})
	wantCode(t, err, "not_found")
	// The project's computer has no project side running: the message did not go, and the sender may keep it.
	err = h.MessageProject(remote.From(t.Context(), "m1"), seam.ProjectMessage{From: "p-far", To: "p-far", Text: "hi"})
	if !errors.Is(err, seam.ErrAway) {
		t.Fatalf("a message to a project whose computer is away: %v, want seam.ErrAway", err)
	}
}

func TestPairFactsKeepWhatTheDaemonSaidAndYourDescription(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	raw := pairHost{s}.Facts("worker", "The build box", &pb.Machine{
		Apps: []string{"xcode"}, Harnesses: []string{"codex"}, Repos: []string{"acme/app"}, Sandbox: true, Editor: true,
		Screen: &pb.MachineScreen{Sandbox: true, Host: true},
	})
	var f computers.Facts
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("facts do not parse: %v", err)
	}
	if !slices.Equal(f.Apps, []string{"xcode"}) || !slices.Equal(f.Harnesses, []string{"codex"}) || !slices.Equal(f.Repos, []string{"acme/app"}) {
		t.Fatalf("facts = %+v", f)
	}
	if !f.Sandbox || !f.Desktops || !f.HostScreen || !f.Editor || f.Description != "The build box" {
		t.Fatalf("facts = %+v", f)
	}
	if f.HostOn || f.AgentsOnHost || f.HostScripts {
		t.Fatalf("a newly paired computer has a switch on that only you turn: %+v", f)
	}
}

func TestHostedProjectsCountsProjectsOnComputersOnce(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	s.onComputer(t, "m1", "p1", "One")
	s.onComputer(t, "m2", "p2", "Two")
	s.homes.SaveProject(t.Context(), &pb.Project{Id: "p2", Name: "Two", CoordinatorMachine: "m1"})
	got := machinesHost{s}.HostedProjects(t.Context(), "m1")
	slices.Sort(got)
	if !slices.Equal(got, []string{"p1", "p2"}) {
		t.Fatalf("HostedProjects(m1) = %v, want the projects whose coordinator runs there", got)
	}
	if got := (machinesHost{s}).HostedProjects(t.Context(), "m3"); len(got) != 0 {
		t.Fatalf("HostedProjects(m3) = %v", got)
	}
}

func signIn(t *testing.T, pool *pgxpool.Pool, id, harness, state string) {
	t.Helper()
	facts, _ := json.Marshal(map[string]any{"harnesses": []string{harness}, "signIns": []map[string]string{{"harness": harness, "state": state}}})
	if _, err := pool.Exec(t.Context(), `UPDATE machines SET facts = $2 WHERE id = $1`, id, facts); err != nil {
		t.Fatal(err)
	}
}

func TestMachineWithPrefersAComputerSignedInToTheHarness(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	h := modelsHost{s}
	if got := h.MachineWith(t.Context(), "codex", ""); got != nil {
		t.Fatalf("MachineWith with no computer = %v", got.ID)
	}
	addMachine(t, pool, "m1-coordinator", computers.RoleCoordinator, "approved", "codex")
	addMachine(t, pool, "m2-pending", "worker", "pending", "codex")
	addMachine(t, pool, "m3-other", "worker", "approved", "claude-code")
	addMachine(t, pool, "m4-offline", "worker", "approved", "codex")
	addMachine(t, pool, "m5-plain", "worker", "approved", "codex")
	addMachine(t, pool, "m6-signed", "worker", "approved", "codex")
	signIn(t, pool, "m6-signed", "codex", "yes")
	for _, id := range []string{"m1-coordinator", "m2-pending", "m3-other", "m5-plain", "m6-signed"} {
		s.connect(id)
	}
	if got := h.MachineWith(t.Context(), "codex", ""); got == nil || got.ID != "m6-signed" {
		t.Fatalf("MachineWith = %v, want the computer whose own look says it is signed in", got)
	}
	if got := h.MachineWith(t.Context(), "codex", "m5-plain"); got == nil || got.ID != "m5-plain" {
		t.Fatalf("MachineWith(only m5) = %v", got)
	}
	for _, only := range []string{"m1-coordinator", "m2-pending", "m3-other", "m4-offline"} {
		if got := h.MachineWith(t.Context(), "codex", only); got != nil {
			t.Errorf("MachineWith(only %s) = %s, want none", only, got.ID)
		}
	}
	if h.ProviderOf("codex", "") != "openai" {
		t.Fatal("ProviderOf(codex) is not openai")
	}
}

type recording struct {
	mu  sync.Mutex
	got []*pb.Event
}

func (r *recording) Push(_ context.Context, ev *pb.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.got = append(r.got, ev)
	return nil
}

func (*recording) Close(string) {}

func TestCancelRevokedTellsTheRunsComputerToStopIt(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	link := &recording{}
	s.online.Add(computers.NewMachine("m1", "m1", link))
	h := credentialsHost{s}

	h.CancelRevoked(t.Context(), store.Run{ID: "r1", MachineID: pgtype.Text{String: "m1", Valid: true}})
	h.CancelRevoked(t.Context(), store.Run{ID: "r2", MachineID: pgtype.Text{String: "m-away", Valid: true}})

	link.mu.Lock()
	defer link.mu.Unlock()
	if len(link.got) != 1 {
		t.Fatalf("%d events pushed, want one for the run on the connected computer", len(link.got))
	}
	if c := link.got[0].GetRunCancel(); c.GetRun() != "r1" || c.GetReason() != "credential revoked" {
		t.Fatalf("pushed %v", link.got[0])
	}
}

func TestBoxKeyIsOnlyThatOfAConnectedComputer(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	h := gatewayHost{controlHost{s}}
	_, err := h.BoxKey("m1")
	wantCode(t, err, "failed_precondition")
	d := s.connect("m1")
	_, err = h.BoxKey("m1")
	wantCode(t, err, "failed_precondition")
	d.Box = &pb.BoxKey{}
	if got, err := h.BoxKey("m1"); err != nil || got != d.Box {
		t.Fatalf("BoxKey = %v, %v", got, err)
	}
}

func TestSetBackupKeyAuditsTheKeysIDAndNeverTheKey(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	h := gatewayHost{controlHost{s}}
	who := auth.Identity{UserID: "u1"}
	wantCode(t, h.SetBackupKey(t.Context(), who, "not a key"), "bad_request")
	if got := audits(t, pool, "backup.key"); len(got) != 0 {
		t.Fatalf("a refused key was audited: %v", got)
	}
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())
	if err := h.SetBackupKey(t.Context(), who, b64); err != nil {
		t.Fatalf("SetBackupKey: %v", err)
	}
	got := audits(t, pool, "backup.key")
	if len(got) != 1 || got[0]["actor"] != "u1" || len(got[0]["key_id"]) != 16 {
		t.Fatalf("audit = %v, want one row with the key's id", got)
	}
	list, err := h.Backups(t.Context())
	if err != nil || list.PublicKey != b64 {
		t.Fatalf("Backups = %v, %v", list, err)
	}
	wantCode(t, h.RestoreBackup(t.Context(), who, &pb.BackupRestore{Project: "p1", Machine: "m1", Key: []byte("k")}), "not_found")
	if got := audits(t, pool, "backup.restore"); len(got) != 0 {
		t.Fatalf("a refused restore was audited: %v", got)
	}
}

func TestEditorOpenRefusesAComputerThatIsNotApproved(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	h := gatewayHost{controlHost{s}}
	addMachine(t, pool, "m-pending", "worker", "pending", "codex")
	for _, id := range []string{"m-none", "m-pending"} {
		_, err := h.EditorOpen(t.Context(), auth.Identity{UserID: "u1"}, &pb.EditorOpen{Machine: id})
		wantCode(t, err, "not_found")
	}
	addMachine(t, pool, "m1", "worker", "approved", "codex")
	if _, err := h.EditorOpen(t.Context(), auth.Identity{UserID: "u1"}, &pb.EditorOpen{Machine: "m1", Project: "p1"}); err == nil {
		t.Fatal("an editor opened though this broker shows none")
	}
	got := audits(t, pool, "editor.refused")
	if len(got) != 1 || got[0]["machine"] != "m1" || got[0]["project"] != "p1" || got[0]["refused"] == "" {
		t.Fatalf("audit = %v, want the refusal written down", got)
	}
}

func TestBackOnPrimaryReturnsProjectsOnlyWhenTheFirstHostIsOpenCodeOnOpenAI(t *testing.T) {
	t.Parallel()
	s, pool := open(t, opts{})
	addProject(t, pool, "p1", "One")
	if _, err := pool.Exec(t.Context(), `INSERT INTO coordinator_state (project_id, host_index, host_session) VALUES ('p1', 1, 'sess')`); err != nil {
		t.Skipf("coordinator_state has another shape: %v", err)
	}
	index := func() int {
		var n int
		if err := pool.QueryRow(t.Context(), `SELECT host_index FROM coordinator_state WHERE project_id = 'p1'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	loginsHost{s}.BackOnPrimary(t.Context())
	if index() != 1 {
		t.Fatal("a project went back though the first host is not OpenCode on OpenAI")
	}
	if err := s.saveSettings(t.Context(), &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "opencode", Model: "openai/gpt-5"}, {Harness: "claude-code"}}}); err != nil {
		t.Fatal(err)
	}
	loginsHost{s}.BackOnPrimary(t.Context())
	if index() != 0 {
		t.Fatal("the project did not go back to the first host")
	}
}
