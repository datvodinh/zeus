//go:build integration

package homes

import (
	"encoding/json"
	"maps"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// greet is a computer whose project side says hello and waits until the broker routes to it.
func greet(t *testing.T, s *Service, id string, answer func(fr *pb.HostFrame) ([]byte, error)) *far {
	t.Helper()
	f := connect(t, s, id)
	f.answers(answer)
	if _, err := f.call(tunnel.KindHello, hello(t, 12)); err != nil {
		t.Fatalf("hello: %v", err)
	}
	eventually(t, id+" took its first mirror", func() bool { return s.Running(id) })
	return f
}

func mirrors(t *testing.T, f *far) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, fr := range f.frames(tunnel.KindMirror) {
		st := &structpb.Struct{}
		if err := proto.Unmarshal(fr.Body, st); err != nil {
			t.Fatalf("mirror does not parse: %v", err)
		}
		out = append(out, st.AsMap())
	}
	return out
}

func putSetting(t *testing.T, pool *pgxpool.Pool, key, value string) {
	t.Helper()
	if err := store.New(pool).PutSetting(t.Context(), store.PutSettingParams{Key: key, Value: []byte(value)}); err != nil {
		t.Fatalf("setting %s: %v", key, err)
	}
}

func addMachine(t *testing.T, pool *pgxpool.Pool, id string) {
	t.Helper()
	_, err := store.New(pool).CreateMachine(t.Context(), store.CreateMachineParams{ID: id, Name: "row of " + id, Role: "worker", Os: "linux", Arch: "arm64", Facts: []byte(`{}`), PublicKey: []byte("key of " + id)})
	if err != nil {
		t.Fatalf("machine %s: %v", id, err)
	}
}

func TestHelloIsAnsweredWithTheMirrorOfTheControlSide(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	s.Paces = Paces{
		PullPoll: 2 * time.Second, PullIdle: time.Minute, QuestionWait: 4 * time.Second, Retention: time.Hour,
		CheckpointMaxBytes: 65536, CheckpointKeep: 3 * time.Second, ApprovalTTL: 2 * time.Minute,
		ScheduleJitter: time.Second, ScheduleRetry: 5 * time.Second,
	}
	addMachine(t, pool, "m1")
	addMachine(t, pool, "m0")
	putSetting(t, pool, "workspace", `{"name":"Acme"}`)
	putSetting(t, pool, "models:claude", `["opus"]`)
	putSetting(t, pool, "policy.saved", `[]`)
	putSetting(t, pool, "not.mirrored", `"private"`)

	f := greet(t, s, "m1", nil)
	got := mirrors(t, f)
	if len(got) != 1 {
		t.Fatalf("%d mirrors sent for one hello", len(got))
	}
	m := got[0]
	rows := m["machines"].([]any)
	if len(rows) != 2 || rows[0].(map[string]any)["id"] != "m0" || rows[1].(map[string]any)["id"] != "m1" {
		t.Fatalf("machines = %v, want every row in id order", rows)
	}
	row := rows[1].(map[string]any)
	if row["name"] != "row of m1" || row["status"] != "pending" {
		t.Fatalf("machine row = %v", row)
	}
	if _, has := row["last_seen"]; has {
		t.Fatal("last_seen is in the mirror: it would be sent again every heartbeat")
	}
	settings := m["settings"].(map[string]any)
	keys := make([]string, 0, len(settings))
	for k := range settings {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"models:claude", "policy.saved", "workspace"}) {
		t.Fatalf("mirrored settings = %v", keys)
	}
	var ws map[string]string
	if err := json.Unmarshal([]byte(settings["workspace"].(string)), &ws); err != nil || ws["name"] != "Acme" {
		t.Fatalf("workspace setting = %v (%v), want its JSON text", settings["workspace"], err)
	}
	online := m["online"].([]any)
	if len(online) != 1 || online[0].(map[string]any)["id"] != "m1" || online[0].(map[string]any)["name"] != "name of m1" {
		t.Fatalf("online = %v", online)
	}
	// D7: what the broker was started with reaches the project side on each computer.
	paces := m["paces"].(map[string]any)
	want := map[string]any{
		"pull_poll_ms": float64(2000), "pull_idle_ms": float64(60000), "question_wait_ms": float64(4000), "retention_ms": float64(3600000),
		"checkpoint_max_bytes": float64(65536), "checkpoint_keep_ms": float64(3000), "approval_ttl_ms": float64(120000),
		"schedule_jitter_ms": float64(1000), "schedule_retry_ms": float64(5000),
	}
	if !maps.Equal(paces, want) {
		t.Fatalf("paces = %v, want %v", paces, want)
	}
	if got := s.Schemas(); got["m1"] != 12 {
		t.Fatalf("schemas = %v", got)
	}
}

func TestMirrorIsSentAgainOnlyWhenSomethingChanged(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	f := greet(t, s, "m1", nil)
	s.Sync(t.Context())
	s.Sync(t.Context())
	if n := len(f.frames(tunnel.KindMirror)); n != 1 {
		t.Fatalf("%d mirrors sent with nothing changed, want 1", n)
	}
	putSetting(t, pool, "agents", `[{"name":"dev"}]`)
	s.Sync(t.Context())
	if n := len(f.frames(tunnel.KindMirror)); n != 2 {
		t.Fatalf("%d mirrors after a setting changed, want 2", n)
	}
	putSetting(t, pool, "not.mirrored", `1`)
	s.Sync(t.Context())
	if n := len(f.frames(tunnel.KindMirror)); n != 2 {
		t.Fatalf("%d mirrors after a setting the project side does not read changed, want 2", n)
	}
	other := greet(t, s, "m2", nil)
	eventually(t, "m1 learns m2 is connected", func() bool {
		got := mirrors(t, f)
		return len(got[len(got)-1]["online"].([]any)) == 2
	})
	if got := mirrors(t, other); len(got) != 1 || len(got[0]["online"].([]any)) != 2 {
		t.Fatalf("m2's mirror = %v", got)
	}
}

func TestAComputerThatRefusesTheMirrorIsNotRoutedToUntilItTakesOne(t *testing.T) {
	t.Parallel()
	s := newService(t, dbtest.Pool(t))
	f := connect(t, s, "m1")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if fr.Kind == tunnel.KindMirror {
			return nil, wire.Errf("internal", "cannot store it")
		}
		return nil, nil
	})
	if _, err := f.call(tunnel.KindHello, hello(t, 1)); err != nil {
		t.Fatalf("hello: %v", err)
	}
	eventually(t, "the mirror was offered", func() bool { return len(f.frames(tunnel.KindMirror)) >= 1 })
	s.Sync(t.Context())
	if s.Running("m1") {
		t.Fatal("a computer that took no mirror is routed to")
	}
	f.answers(nil)
	s.Sync(t.Context())
	if !s.Running("m1") {
		t.Fatal("the computer took the mirror and is still not routed to")
	}
}

func asides(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT project_id || '@' || machine_id FROM project_asides ORDER BY 1`)
	if err != nil {
		t.Fatalf("asides: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("scan: %v", err)
		}
		out = append(out, s)
	}
	return out
}

func TestAComputerSetsAsideWhatItsStandbyTookBeforeItTakesTheMirror(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	for _, a := range [][2]string{{"p1", "m1"}, {"p1", "m1"}, {"p2", "m1"}, {"p3", "m2"}, {"p4", "m1"}} {
		if err := s.SetAside(t.Context(), a[0], a[1]); err != nil {
			t.Fatalf("SetAside: %v", err)
		}
	}
	s.ClearAside(t.Context(), "p4", "m1")
	s.ClearAside(t.Context(), "p3", "m1")
	if got := asides(t, pool); !slices.Equal(got, []string{"p1@m1", "p2@m1", "p3@m2"}) {
		t.Fatalf("written down = %v", got)
	}
	if err := s.Asides(t.Context(), "m1"); err != nil || len(asides(t, pool)) != 3 {
		t.Fatalf("a computer that is not here: err %v, rows %v; want them kept", err, asides(t, pool))
	}

	var refuse atomic.Bool
	refuse.Store(true)
	f := connect(t, s, "m1")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if fr.Kind == tunnel.KindCopyAside && string(fr.Body) == "p2" && refuse.Load() {
			return nil, wire.Errf("internal", "busy")
		}
		return nil, nil
	})
	if _, err := f.call(tunnel.KindHello, hello(t, 1)); err != nil {
		t.Fatalf("hello: %v", err)
	}
	eventually(t, "the computer was asked to set p2 aside", func() bool {
		return slices.ContainsFunc(f.frames(tunnel.KindCopyAside), func(fr *pb.HostFrame) bool { return string(fr.Body) == "p2" })
	})
	s.Sync(t.Context())
	if s.Running("m1") || len(f.frames(tunnel.KindMirror)) != 0 {
		t.Fatal("the computer took the mirror with a project still to set aside")
	}
	if got := asides(t, pool); !slices.Contains(got, "p2@m1") {
		t.Fatalf("the refused aside was forgotten: %v", got)
	}

	refuse.Store(false)
	s.Sync(t.Context())
	if !s.Running("m1") {
		t.Fatal("the computer set everything aside and is still not routed to")
	}
	if got := asides(t, pool); !slices.Equal(got, []string{"p3@m2"}) {
		t.Fatalf("left written down = %v, want only the other computer's", got)
	}
	f.mu.Lock()
	var order []string
	for _, fr := range f.got {
		if fr.Kind == tunnel.KindCopyAside || fr.Kind == tunnel.KindMirror {
			order = append(order, fr.Kind)
		}
	}
	f.mu.Unlock()
	if len(order) < 3 || order[len(order)-1] != tunnel.KindMirror || slices.Index(order, tunnel.KindMirror) != len(order)-1 {
		t.Fatalf("order = %v, want every aside before the one mirror", order)
	}
}

func TestARemovedComputerReachesTheMirrorBeforeItsRunsMoveOff(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	addMachine(t, pool, "m2")
	f := greet(t, s, "m1", nil)
	if _, err := store.New(pool).SetMachineStatus(t.Context(), store.SetMachineStatusParams{ID: "m2", Status: "revoked"}); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	s.ComputerRemoved(t.Context(), "m2", "the computer was removed")
	eventually(t, "the computer was told m2 is lost", func() bool { return len(f.frames(tunnel.KindMachineLost)) == 1 })
	f.mu.Lock()
	var order []string
	for _, fr := range f.got {
		if fr.Kind == tunnel.KindMirror || fr.Kind == tunnel.KindMachineLost {
			order = append(order, fr.Kind)
		}
	}
	f.mu.Unlock()
	if !slices.Equal(order, []string{tunnel.KindMirror, tunnel.KindMirror, tunnel.KindMachineLost}) {
		t.Fatalf("order = %v, want the mirror that says m2 is removed before the runs move off it", order)
	}
	got := mirrors(t, f)
	for _, r := range got[len(got)-1]["machines"].([]any) {
		if row := r.(map[string]any); row["id"] == "m2" && row["status"] != "revoked" {
			t.Fatalf("m2 in the mirror = %v", row)
		}
	}
}
