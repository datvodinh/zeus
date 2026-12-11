//go:build integration

package deletes

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

var ada = auth.Identity{UserID: "u1", Name: "Ada"}

// world is a broker's delete on a test database: the computers in fl, and what the hooks were asked.
type world struct {
	t  *testing.T
	fl *homestest.Fleet
	s  *Service

	mu      sync.Mutex
	local   []string
	backups []string
	audits  []string
	// localErr is what the broker's own project side answers a delete.
	localErr error
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, fl: homestest.New(dbtest.Pool(t))}
	w.s = New(w.fl.Pool, w.fl.Homes, w.fl.Online, Hooks{
		Local: func(ctx context.Context, _ auth.Identity, req *pb.Request) error {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.local = append(w.local, req.GetProjectDelete().GetId())
			if w.localErr != nil {
				return w.localErr
			}
			_, err := w.fl.Pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, req.GetProjectDelete().GetId())
			return err
		},
		Backup: func(_ context.Context, project string) error {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.backups = append(w.backups, project)
			return nil
		},
		Audit: func(_ context.Context, _, action string, _ any) {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.audits = append(w.audits, action)
		},
	}, slog.New(slog.DiscardHandler))
	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('linux', 'linux-01', 'code', 'k1', 'approved'),
		('mac', 'mac', 'code', 'k2', 'approved'), ('old', 'old', 'code', 'k3', 'approved'), ('new', 'new', 'code', 'k4', 'pending')`)
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.fl.Pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

func (w *world) count(sql string, args ...any) int {
	w.t.Helper()
	var n int
	if err := w.fl.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// written is everything a delete may write in the broker's records, as one line per row.
func (w *world) written() []string {
	w.t.Helper()
	var out []string
	rows, err := w.fl.Pool.Query(context.Background(), `SELECT 'tomb ' || id FROM deleted_projects
		UNION ALL SELECT 'drop ' || project_id || ' ' || machine_id || ' ' || what FROM project_drops
		UNION ALL SELECT 'home ' || project_id || ' ' || machine_id FROM project_homes
		UNION ALL SELECT 'project ' || id FROM projects`)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			w.t.Fatal(err)
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

func wantRefusal(t *testing.T, err error, code, reason string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code || we.Reason != reason {
		t.Fatalf("error = %v, want %s %q", err, code, reason)
	}
}

func TestEveryRefusalComesBeforeAnythingIsWritten(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`INSERT INTO projects (id, name, archived) VALUES ('here', 'Here', false)`)
	old := w.fl.Run(t, "old", nil)
	_ = old
	w.fl.Hold(t, "old", &pb.Project{Id: "on_old", Name: "On old", Archived: true})
	w.fl.Hold(t, "mac", &pb.Project{Id: "kept", Name: "Kept", Archived: true})
	w.fl.Homes.SetRestoring(ctx, "kept", "linux")
	before := w.written()
	for _, c := range []struct{ id, code, reason string }{
		{"nope", "not_found", ""},
		{"here", "conflict", "not_archived"},
		{"kept", "conflict", "restoring"},
		{"on_old", "conflict", "update_computer"},
	} {
		wantRefusal(t, w.s.Delete(ctx, ada, c.id), c.code, c.reason)
	}
	if after := w.written(); !slices.Equal(before, after) {
		t.Fatalf("a refused delete wrote:\nbefore %v\nafter  %v", before, after)
	}
	if len(w.local) != 0 || len(w.backups) != 0 || len(w.audits) != 0 || len(old.Frames(tunnel.KindProjectDelete)) != 0 {
		t.Fatalf("a refused delete asked: local %v, backups %v, audits %v", w.local, w.backups, w.audits)
	}
	var we *wire.Error
	if err := w.s.Delete(ctx, ada, "on_old"); !errors.As(err, &we) || we.Message != "Update old to delete this project" {
		t.Fatalf("the refusal for an old daemon says %v", err)
	}
}

func TestDeletingAProjectTheBrokerHoldsLeavesATombstoneAndTellsEveryComputer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`INSERT INTO projects (id, name, archived) VALUES ('p1', 'Test project', true)`)
	mac := w.fl.Connect(t, "mac", nil)
	var forgot []string
	var mu sync.Mutex
	mac.Events(func(ev *pb.Event) {
		mu.Lock()
		defer mu.Unlock()
		forgot = append(forgot, ev.GetProjectForget().GetProject())
	})
	if err := w.s.Delete(ctx, ada, "p1"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(w.local, []string{"p1"}) || !slices.Equal(w.backups, []string{"p1"}) || !slices.Contains(w.audits, "project.deleted") {
		t.Fatalf("local %v, backups %v, audits %v", w.local, w.backups, w.audits)
	}
	mu.Lock()
	if !slices.Equal(forgot, []string{"p1"}) {
		t.Fatalf("the connected computer was told to forget %v", forgot)
	}
	mu.Unlock()
	if want := []string{"drop p1 linux files", "drop p1 old files", "tomb p1"}; !slices.Equal(w.written(), want) {
		t.Fatalf("written %v, want %v: the away computers still to tell and the tombstone", w.written(), want)
	}
	wantRefusal(t, w.s.Delete(ctx, ada, "p1"), "not_found", "")
	linux := w.fl.Connect(t, "linux", nil)
	var told []string
	linux.Events(func(ev *pb.Event) { told = append(told, ev.GetProjectForget().GetProject()) })
	w.fl.Homes.TellForgets(ctx, w.fl.Online.Get("linux"))
	if !slices.Equal(told, []string{"p1"}) || w.count(`SELECT count(*) FROM project_drops WHERE machine_id = 'linux'`) != 0 {
		t.Fatalf("a computer that came back was told %v", told)
	}
}

func TestARefusalOfTheBrokersOwnRecordsTakesTheTombstoneBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.exec(`INSERT INTO projects (id, name, archived) VALUES ('p1', 'One', true)`)
	w.localErr = &wire.Error{Code: "conflict", Reason: "not_archived"}
	wantRefusal(t, w.s.Delete(context.Background(), ada, "p1"), "conflict", "not_archived")
	if got := w.written(); !slices.Equal(got, []string{"project p1"}) {
		t.Fatalf("written %v, want only the project", got)
	}
}

func TestAConnectedComputerDeletesItsProjectAtOnce(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := context.Background()
	linux := w.fl.Connect(t, "linux", nil)
	linux.Open(t, tunnel.DeleteSchema)
	w.fl.Hold(t, "linux", &pb.Project{Id: "p1", Name: "One", Archived: true})
	if err := w.s.Delete(ctx, ada, "p1"); err != nil {
		t.Fatal(err)
	}
	if fs := linux.Frames(tunnel.KindProjectDelete); len(fs) != 1 || string(fs[0].Body) != "p1" {
		t.Fatalf("the computer was asked %v", fs)
	}
	if got := w.written(); slices.Contains(got, "home p1 linux") || slices.Contains(got, "drop p1 linux records") || !slices.Contains(got, "tomb p1") {
		t.Fatalf("written %v: the home and the records to drop should be gone, the tombstone kept", got)
	}
	if len(w.local) != 0 {
		t.Fatalf("the broker's own records were asked %v", w.local)
	}
}

func TestDeleteWhileTheComputerIsAwayIsTakenAndItsRecordsGoWhenItIsBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := context.Background()
	w.fl.Hold(t, "linux", &pb.Project{Id: "p1", Name: "One", Archived: true})
	if err := w.s.Delete(ctx, ada, "p1"); err != nil {
		t.Fatal(err)
	}
	kept := w.fl.Homes.Kept("projects", 0, 1<<40)
	if len(kept) != 1 || kept[0].GetProjectRemoved().GetId() != "p1" {
		t.Fatalf("the projects stream holds %v, want only project.removed of p1", kept)
	}
	for _, p := range w.fl.Homes.AwayProjects(ctx) {
		t.Fatalf("the deleted project is still listed as away: %v", p)
	}
	w.fl.Homes.SaveProject(ctx, &pb.Project{Id: "p1", Name: "One", CoordinatorMachine: "linux"})
	if w.fl.Homes.Row(ctx, "p1") != nil {
		t.Fatal("a row of the deleted project was taken again")
	}
	linux := w.fl.Connect(t, "linux", nil)
	linux.Open(t, tunnel.DeleteSchema)
	fs := linux.Frames()
	first := slices.IndexFunc(fs, func(f *pb.HostFrame) bool { return f.Kind == tunnel.KindProjectDelete })
	mirror := slices.IndexFunc(fs, func(f *pb.HostFrame) bool { return f.Kind == tunnel.KindMirror })
	if first < 0 || mirror < 0 || first > mirror {
		t.Fatalf("frames %v: the delete must come before the first mirror", kinds(fs))
	}
	if w.count(`SELECT count(*) FROM project_drops WHERE what = 'records'`) != 0 {
		t.Fatal("the records to drop are still written down after the computer deleted them")
	}
}

func kinds(fs []*pb.HostFrame) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Kind)
	}
	return out
}
