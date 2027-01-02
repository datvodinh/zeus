//go:build integration

package projects

import (
	"context"
	"errors"
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestAProjectIsGivenRepositoriesToReadAndLosesThem(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	w.h.repos, w.h.audits = nil, nil
	save := func(add, remove []string) *pb.Project {
		t.Helper()
		got, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Web", AddReadable: add, RemoveReadable: remove})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	got := save([]string{"Acme/Lib.git", "acme/lib", "acme/web", "acme/docs"}, nil)
	if want := []string{"acme/lib", "acme/docs"}; !slices.Equal(got.ReadableRepositories, want) {
		t.Errorf("readable = %v, want %v", got.ReadableRepositories, want)
	}
	if !slices.Equal(got.Repos, []string{"acme/web"}) || got.Repository != "acme/web" {
		t.Errorf("what the project pushes to changed: %q, %v", got.Repository, got.Repos)
	}
	if !slices.Equal(w.h.readable, got.ReadableRepositories) {
		t.Errorf("the asks heard of %v", w.h.readable)
	}
	if !slices.Equal(w.h.repos, []string{"acme/lib (read)", "acme/docs (read)"}) {
		t.Errorf("checked %v", w.h.repos)
	}

	// An older app's save knows nothing of them, and changes nothing.
	if got = save(nil, nil); len(got.ReadableRepositories) != 2 {
		t.Errorf("after a save without them: %v", got.ReadableRepositories)
	}
	save(nil, []string{"ACME/lib", "acme/never"})
	rows, err := w.s.List(ctx, false)
	if err != nil || len(rows.Projects) != 1 || !slices.Equal(rows.Projects[0].ReadableRepositories, []string{"acme/docs"}) {
		t.Errorf("listed after taking one back: %v, %v", rows, err)
	}
	if want := []string{"project.readable.add", "project.readable.add", "project.update", "project.update", "project.readable.remove", "project.update"}; !slices.Equal(w.h.audits, want) {
		t.Errorf("audits = %v, want %v", w.h.audits, want)
	}
}

func TestARepositoryTheAppCannotReadRefusesTheWholeSave(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p := w.create()
	_, err := w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Site", AddReadable: []string{"https://x@acme/lib"}})
	wantCode(t, err, "bad_request")
	w.h.repoErr = errors.New("not installed")
	if _, err = w.s.Update(ctx, you, &pb.ProjectUpdate{Id: p.Id, Name: "Site", AddReadable: []string{"acme/lib"}}); !errors.Is(err, w.h.repoErr) {
		t.Errorf("err = %v", err)
	}
	if row, _ := w.q.GetProject(ctx, p.Id); row.Name != "Web" || len(row.Readable) != 0 {
		t.Errorf("a refused save changed the project: %+v", row)
	}
}
