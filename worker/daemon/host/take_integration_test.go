//go:build integration

package host

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// records is a project side open on a database of its own, as a computer that holds records runs it, with its
// background passes stopped: only the frames a test sends change the records. The housekeeping pass would move a
// project's memory and files into git a second after Open, between two reads of a test.
func records(t *testing.T) *Service {
	t.Helper()
	dsn := dbtest.New(t)
	s, _ := newService(t)
	if _, err := s.Open(context.Background(), dsn); err != nil {
		t.Fatal(err)
	}
	s.stop()
	t.Cleanup(s.Close)
	for _, m := range []string{"mac_a", "mac_b"} {
		if _, err := s.pool.Exec(t.Context(), `INSERT INTO machines (id, name, role, public_key) VALUES ($1, $1, 'worker', $2)`, m, []byte(m)); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// keepAt has s keep records as the copy of project made on schema.
func keepAt(t *testing.T, s *Service, project string, schema int64, records []*pb.HostFrame) {
	t.Helper()
	begin, _ := json.Marshal(tunnel.CopyBegin{Project: project, Schema: schema, Mark: "mark", From: "mac_a"})
	if _, err := s.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindCopyBegin, Body: begin}); err != nil {
		t.Fatal(err)
	}
	for _, f := range records {
		if f.Kind == tunnel.KindCopyHead {
			continue
		}
		body, err := proto.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindCopyPiece, Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.serve(t.Context(), frame(tunnel.KindCopyCommit, project)); err != nil {
		t.Fatal(err)
	}
}

func takeCopy(t *testing.T, s *Service, project string) error {
	t.Helper()
	_, err := s.serve(t.Context(), frame(tunnel.KindCopyTake, `{"project":"`+project+`","machine":"mac_b","for":"mac_a"}`))
	return err
}

func rowsHere(t *testing.T, s *Service, project string) map[string][]string {
	t.Helper()
	var out map[string][]string
	err := pgx.BeginFunc(t.Context(), s.pool, func(tx pgx.Tx) (err error) {
		out, err = rowsIn(t.Context(), tx, project)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAnOlderCopyIsOpenedForward(t *testing.T) {
	t.Parallel()
	src := dbtest.New(t)
	p := project{
		id: "p1", repos: "acme/one", visibility: "team", env: "prod", threads: []string{"Fix the build"}, runsDone: 1,
		chat: []string{"hello", "again"}, memory: []string{"the deploy key is in the vault"}, approvals: []string{"dev|bash|git push"},
		files: map[string][]byte{"notes.md": []byte("late notes"), "empty": nil},
	}
	old, now := records(t), records(t)
	if _, err := old.pool.Exec(t.Context(), `CREATE SCHEMA `+scratchesOf("public")+`left_by_a_crash`); err != nil {
		t.Fatal(err)
	}
	keepAt(t, old, p.id, firstCopySchema, copyOf(t, src, p, firstCopySchema, false))
	keepAt(t, now, p.id, now.schema, copyOf(t, src, p, firstCopySchema, true))

	if err := takeCopy(t, old, p.id); err != nil {
		t.Fatalf("the copy on schema %d was not taken on %d: %v", firstCopySchema, old.schema, err)
	}
	if err := takeCopy(t, now, p.id); err != nil {
		t.Fatal(err)
	}

	var repo, visibility, machine, standbyFor, pattern string
	var head int64
	if err := old.pool.QueryRow(t.Context(), `SELECT p.repository, p.session_visibility, p.coordinator_machine, p.standby_for, a.pattern, h.seq
		FROM projects p, approvals a, stream_heads h WHERE p.id = 'p1' AND a.project_id = 'p1' AND h.stream = 'chat:p1'`).
		Scan(&repo, &visibility, &machine, &standbyFor, &pattern, &head); err != nil {
		t.Fatal(err)
	}
	if repo != "acme/one" || visibility != "project" || pattern != "bash|git push" {
		t.Fatalf("the rows were not brought forward: repository %q, visibility %q, approval %q", repo, visibility, pattern)
	}
	if machine != "mac_b" || standbyFor != "mac_a" || head != 2+seqGap {
		t.Fatalf("not taken as in one schema: coordinator %q, for %q, chat head %d", machine, standbyFor, head)
	}
	got, want := rowsHere(t, old, p.id), rowsHere(t, now, p.id)
	for _, table := range []string{"projects", "threads", "runs", "events", "stream_heads", "memory_entries", "approvals", "project_files"} {
		if len(want[table]) == 0 || !slices.Equal(got[table], want[table]) {
			t.Errorf("%s opened forward:\n%v\nwant, as taken in one schema:\n%v", table, got[table], want[table])
		}
	}
	var notes bytes.Buffer
	if err := old.blobs.Get(p.id, "p1-notes.md", &notes); err != nil || notes.String() != "late notes" || !old.blobs.Has("p1-empty") {
		t.Fatalf("the blobs: %q, %v", notes.String(), err)
	}
	if left := scratches(t, old.pool); len(left) != 0 {
		t.Fatalf("scratch schemas left: %v", left)
	}
	if _, has := old.marks()[p.id]; has {
		t.Fatal("the taken copy is still listed")
	}

	// Housekeeping then moves the memory and the text files into git, the same on both.
	old.side.Tick(t.Context())
	now.side.Tick(t.Context())
	got, want = rowsHere(t, old, p.id), rowsHere(t, now, p.id)
	for table, moved := range map[string]string{"memory_entries": `"path":".zeus/memory/fact/`, "project_files": `"blob":"git:`} {
		if !slices.Equal(got[table], want[table]) {
			t.Errorf("%s after housekeeping:\n%v\nwant, as taken in one schema:\n%v", table, got[table], want[table])
		}
		if slices.ContainsFunc(got[table], func(row string) bool { return !strings.Contains(row, moved) }) {
			t.Errorf("%s after housekeeping are not all in git: %v", table, got[table])
		}
	}
}

func TestANewerCopyIsRefusedAndLeavesNothing(t *testing.T) {
	t.Parallel()
	src := dbtest.New(t)
	s := records(t)
	p := project{id: "p1", threads: []string{"one"}, chat: []string{"hi"}, files: map[string][]byte{"f": []byte("bytes")}}
	keepAt(t, s, p.id, s.schema+1, copyOf(t, src, p, s.schema, false))

	err := takeCopy(t, s, p.id)

	wantCode(t, err, "failed_precondition")
	if rows := rowsHere(t, s, p.id); len(rows) != 0 {
		t.Fatalf("the records hold rows of the refused copy: %v", rows)
	}
	if s.blobs.Has("p1-f") {
		t.Fatal("a blob of the refused copy is in the records' store")
	}
	if left := scratches(t, s.pool); len(left) != 0 {
		t.Fatalf("scratch schemas left: %v", left)
	}
	if c, has := s.marks()[p.id]; !has || c.Schema != s.schema+1 {
		t.Fatal("the copy is not kept for when this computer has updated")
	}
	if _, err := keptCopy(t, s, p.id); err != nil {
		t.Fatalf("the copy is gone: %v", err)
	}
}
