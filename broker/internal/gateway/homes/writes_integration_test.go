//go:build integration

package homes

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// single-writer 2.3: a write to a project's repository passes only from the computer that holds the project, in
// any spelling of its name, and follows the project when it moves. A repository no project names is anyone's.
func TestOnlyTheComputerThatHoldsAProjectWritesToItsRepository(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t, dbtest.Pool(t))
	for _, p := range []struct{ id, machine string }{{"p1", "linux"}, {"p2", "mac"}} {
		if err := s.SetProjectHome(ctx, p.id, p.machine); err != nil {
			t.Fatal(err)
		}
	}
	s.SaveProject(ctx, &pb.Project{Id: "p1", Name: "One", Repository: "Acme/App"})
	s.SaveProject(ctx, &pb.Project{Id: "p2", Name: "Two", Repos: []string{"acme/lib"}})

	for _, c := range []struct {
		host, repo string
		ok         bool
	}{
		{"linux", "acme/app", true},
		{"mac", "acme/app", false},
		{"mac", "ACME/App.git", false},
		{"linux", "acme/lib", false},
		{"mac", "acme/lib", true},
		{"mac", "acme/free", true},
		{"phone", "acme/free", true},
	} {
		err := s.Writes(ctx, c.host, c.repo)
		if c.ok != (err == nil) {
			t.Errorf("%s writing to %s: %v", c.host, c.repo, err)
		}
		if we, isWire := errors.AsType[*wire.Error](err); err != nil && (!isWire || we.Code != "forbidden") {
			t.Errorf("%s writing to %s is refused with %v, want forbidden", c.host, c.repo, err)
		}
	}

	if err := s.SetProjectHome(ctx, "p1", "mac"); err != nil {
		t.Fatal(err)
	}
	if s.Writes(ctx, "linux", "acme/app") == nil || s.Writes(ctx, "mac", "acme/app") != nil {
		t.Fatal("the write check did not follow the project to its new computer")
	}
}

// single-writer 2.4: a repository a project in another workspace has is written by none of this workspace's
// computers, while one a project here has is still its own computer's; Naming reads another schema's homes.
func TestARepositoryOfAnotherWorkspacesProjectIsNotWrittenHere(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	if err := s.SetProjectHome(ctx, "p1", "linux"); err != nil {
		t.Fatal(err)
	}
	s.SaveProject(ctx, &pb.Project{Id: "p1", Name: "One", Repository: "acme/app"})
	other, _ := proto.Marshal(&pb.Project{Id: "q1", Name: "Theirs", Repository: "Acme/Theirs"})
	for _, q := range []string{
		`CREATE SCHEMA ws_other`, `CREATE TABLE ws_other.project_homes (LIKE project_homes INCLUDING ALL)`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DROP SCHEMA ws_other CASCADE`) })
	if _, err := pool.Exec(ctx, `INSERT INTO ws_other.project_homes (project_id, machine_id, project) VALUES ('q1', 'theirs', $1)`, other); err != nil {
		t.Fatal(err)
	}
	if got, err := Naming(ctx, pool, "ws_other", "acme/theirs.git"); err != nil || len(got) != 1 || got["q1"] != "theirs" {
		t.Fatalf("Naming = %v, %v", got, err)
	}
	s.OtherWorkspaces = func(ctx context.Context, repo string) (string, error) {
		named, err := Naming(ctx, pool, "ws_other", repo)
		for id := range named {
			return id, err
		}
		return "", err
	}
	if err := s.Writes(ctx, "linux", "acme/theirs"); err == nil {
		t.Fatal("a computer here wrote to another workspace's repository")
	}
	if s.Writes(ctx, "linux", "acme/app") != nil || s.Writes(ctx, "linux", "acme/free") != nil {
		t.Fatal("the other workspace's project refused a repository that is not its own")
	}
}
