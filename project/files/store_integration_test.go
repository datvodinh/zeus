//go:build integration

package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestPutFileStoresANewFileSealed(t *testing.T) {
	w := newWorld(t)
	f, conflict, err := w.s.putFile(context.Background(), "p1", "./notes/plan.md", 0, strings.NewReader("the plan"), "coordinator", "", "coordinator")
	if err != nil || conflict {
		t.Fatalf("putFile: conflict %v, err %v", conflict, err)
	}
	row := w.row("notes/plan.md")
	if row.Version != 1 || row.Size != 8 || row.Sha256 != shaHex([]byte("the plan")) || row.Actor != "coordinator" || row.Blob != f.Blob {
		t.Errorf("row = %+v", row)
	}
	if got := w.content("notes/plan.md"); got != "the plan" {
		t.Errorf("content = %q", got)
	}
	var raw bytes.Buffer
	if err := w.blobs.Get("another-project", row.Blob, &raw); err == nil {
		t.Error("the blob opens under another project's key")
	}
	if got := w.h.changes(); !reflect.DeepEqual(got, []string{"created notes/plan.md"}) {
		t.Errorf("events = %v", got)
	}
	if w.h.streams[0] != "files:p1" {
		t.Errorf("stream = %q", w.h.streams[0])
	}
}

func TestPutFileOfTheSameBytesChangesNothing(t *testing.T) {
	w := newWorld(t)
	first := w.put("a.txt", "same")
	again, conflict, err := w.s.putFile(context.Background(), "p1", "a.txt", 0, strings.NewReader("same"), "thread", "t1", "T")
	if err != nil || conflict {
		t.Fatalf("putFile: conflict %v, err %v", conflict, err)
	}
	if again.Version != 1 || again.Blob != first.Blob || again.Actor != "human" {
		t.Errorf("row = %+v, want the first write untouched", again)
	}
	if n := w.blobCount(); n != 1 {
		t.Errorf("%d blobs kept, want 1", n)
	}
	if got := w.h.changes(); len(got) != 1 {
		t.Errorf("events = %v, want only the first write", got)
	}
}

func TestPutFileOverTheVersionSeenKeepsTheOldVersion(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	first := w.put("a.txt", "one")
	for _, base := range []int32{1, -1} {
		body := map[int32]string{1: "two", -1: "three"}[base]
		f, conflict, err := w.s.putFile(ctx, "p1", "a.txt", base, strings.NewReader(body), "thread", "t1", "T")
		if err != nil || conflict {
			t.Fatalf("base %d: conflict %v, err %v", base, conflict, err)
		}
		if f.Path != "a.txt" {
			t.Fatalf("base %d landed at %s", base, f.Path)
		}
	}
	if row := w.row("a.txt"); row.Version != 3 || row.Actor != "thread" || row.ThreadID != "t1" {
		t.Errorf("row = %+v", row)
	}
	if got := w.content("a.txt"); got != "three" {
		t.Errorf("content = %q", got)
	}
	vs, err := w.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: "p1", Path: "a.txt"})
	if err != nil || len(vs) != 2 || vs[0].Version != 2 || vs[1].Version != 1 || vs[1].Blob != first.Blob || vs[1].Actor != "human" {
		t.Errorf("kept versions = %+v, %v", vs, err)
	}
	if got := w.h.changes(); !reflect.DeepEqual(got, []string{"created a.txt", "updated a.txt", "updated a.txt"}) {
		t.Errorf("events = %v", got)
	}
}

func TestPutFileOverAVersionNotSeenLandsAsAConflictCopy(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put("notes/a.md", "one")
	w.put("notes/a.md", "two")
	cases := []struct {
		base int32
		body string
		want string
	}{
		{1, "mine", "notes/a (conflict from Fix login).md"},
		{0, "new here", "notes/a (conflict from Fix login 2).md"},
		{7, "from later", "notes/a (conflict from Fix login 3).md"},
	}
	for _, c := range cases {
		f, conflict, err := w.s.putFile(ctx, "p1", "notes/a.md", c.base, strings.NewReader(c.body), "thread", "t1", "Fix login")
		if err != nil || !conflict {
			t.Fatalf("base %d: conflict %v, err %v", c.base, conflict, err)
		}
		if f.Path != c.want || f.ConflictOf != "notes/a.md" {
			t.Errorf("base %d landed at %q (conflict of %q), want %q", c.base, f.Path, f.ConflictOf, c.want)
		}
		if row := w.row(c.want); row.ConflictOf != "notes/a.md" || row.Version != 1 {
			t.Errorf("row = %+v", row)
		}
		if got := w.content(c.want); got != c.body {
			t.Errorf("copy holds %q", got)
		}
	}
	if got := w.content("notes/a.md"); got != "two" {
		t.Errorf("the file itself now holds %q", got)
	}
}

func TestPutFileConflictCopyOfAFileWithoutExtension(t *testing.T) {
	w := newWorld(t)
	w.put("Makefile", "one")
	f, conflict, err := w.s.putFile(context.Background(), "p1", "Makefile", 0, strings.NewReader("two"), "coordinator", "", "coordinator")
	if err != nil || !conflict || f.Path != "Makefile (conflict from coordinator)" {
		t.Errorf("putFile = %q, %v, %v", f.Path, conflict, err)
	}
}

func TestPutFileRefusesAFileOverTheLimitAndKeepsNothing(t *testing.T) {
	w := newWorld(t)
	_, _, err := w.s.putFile(context.Background(), "p1", "big.bin", 0, io.LimitReader(zeros{}, fileMax+1), "human", "", "you")
	wantCode(t, err, "too_big")
	if w.has("big.bin") {
		t.Error("a row was written for a refused file")
	}
	if got := w.h.changes(); len(got) != 0 {
		t.Errorf("events = %v", got)
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestPutFileRefusesOnceTheProjectIsFull(t *testing.T) {
	w := newWorld(t)
	w.exec(`INSERT INTO project_files (project_id, path, blob, sha256, size, actor) VALUES ('p1', 'huge.bin', 'pf_x', 'x', $1, 'human')`, int64(projectFileMax))
	_, _, err := w.s.putFile(context.Background(), "p1", "small.txt", 0, strings.NewReader("x"), "human", "", "you")
	wantCode(t, err, "too_big")
	if w.has("small.txt") || w.blobCount() != 0 {
		t.Error("something was stored in a full project")
	}
}

func TestReadFileOfAMissingFileIsNotFound(t *testing.T) {
	w := newWorld(t)
	var buf bytes.Buffer
	wantCode(t, w.s.readFile(context.Background(), "p1", nil, "nope.txt", &buf), "not_found")
	wantCode(t, w.s.readFile(context.Background(), "p1", nil, "memory/nope.md", &buf), "not_found")
	w.put("a.txt", "x")
	wantCode(t, w.s.readFile(context.Background(), "p2", nil, "a.txt", &buf), "not_found")
}

func TestReadmeIsRenderedFromTheFileList(t *testing.T) {
	w := newWorld(t)
	w.put("top.txt", "x")
	w.put("notes/a.md", "x")
	w.put("notes/b.md", "x")
	w.put("gone.txt", "x")
	if err := w.s.trashFile(context.Background(), "p1", "gone.txt", -1); err != nil {
		t.Fatal(err)
	}
	readme := w.content("README.md")
	for _, want := range []string{"# Project files", "- `top.txt` 1 bytes, ", "- `notes/` 2 files\n"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md lacks %q:\n%s", want, readme)
		}
	}
	if strings.Contains(readme, "gone.txt") || strings.Contains(readme, "`.trash/` 1 files") {
		t.Errorf("README.md lists a deleted file:\n%s", readme)
	}
}

func TestMemoryFilesHoldOnlyActiveEntriesTheReaderMaySee(t *testing.T) {
	w := newWorld(t)
	add := func(id, project any, kind, subject, body, status string) {
		w.exec(`INSERT INTO memory_entries (id, project_id, kind, subject, body, actor, trust, status) VALUES ($1, $2, $3, $4, $5, 'human', 'principal', $6)`,
			id, project, kind, subject, body, status)
	}
	add("mem_rule", "p1", "rule", "style", "Use tabs", "active")
	add("mem_commit", "p1", "commitment", "ship", "Ship on Friday", "active")
	add("mem_fact", "p1", "fact", "db", "Postgres 18", "active")
	add("mem_ws", nil, "fact", "team", "Four people", "active")
	add("mem_proposed", "p1", "fact", "maybe", "Not yet agreed", "proposed")
	add("mem_hidden", "p1", "fact", "private", "Only for prod", "active")
	w.exec(`INSERT INTO projects (id, name) VALUES ('p2', 'Two')`)
	add("mem_other", "p2", "rule", "other", "Another project's rule", "active")
	w.h.hidden["mem_hidden"] = true

	rules, commitments, knowledge := w.content("memory/rules.md"), w.content("memory/commitments.md"), w.content("memory/knowledge.md")
	if !strings.Contains(rules, "- [rule · style] Use tabs (human, ") || !strings.Contains(rules, "mem_rule") {
		t.Errorf("rules.md:\n%s", rules)
	}
	if strings.Contains(rules, "Another project") {
		t.Errorf("rules.md holds another project's rule:\n%s", rules)
	}
	if !strings.Contains(commitments, "Ship on Friday") {
		t.Errorf("commitments.md:\n%s", commitments)
	}
	if !strings.Contains(knowledge, "Postgres 18") || !strings.Contains(knowledge, "Four people (human, workspace, ") {
		t.Errorf("knowledge.md:\n%s", knowledge)
	}
	if strings.Contains(knowledge, "Not yet agreed") || strings.Contains(knowledge, "Only for prod") {
		t.Errorf("knowledge.md holds a proposed or hidden entry:\n%s", knowledge)
	}
}

func TestMemoryFilesSayNoneYetWhenEmpty(t *testing.T) {
	w := newWorld(t)
	for _, p := range []string{"memory/rules.md", "memory/commitments.md", "memory/knowledge.md"} {
		if got := w.content(p); !strings.HasSuffix(got, "None yet.\n") {
			t.Errorf("%s:\n%s", p, got)
		}
	}
}

func TestListFilesIsStoredAndRenderedFilesInPathOrder(t *testing.T) {
	w := newWorld(t)
	w.put("z.txt", "zed")
	w.put("a/b.txt", "bee")
	refs, gen, err := w.s.listFiles(context.Background(), "p1", nil)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, r := range refs {
		paths = append(paths, r.Path)
		if generatedPath(r.Path) != r.ReadOnly {
			t.Errorf("%s: readonly = %v", r.Path, r.ReadOnly)
		}
		if b, ok := gen[r.Path]; ok && (r.Sha256 != shaHex(b) || r.Size != int64(len(b))) {
			t.Errorf("%s: listed sha or size is not its content's", r.Path)
		}
	}
	want := []string{"README.md", "a/b.txt", "memory/commitments.md", "memory/knowledge.md", "memory/rules.md", "z.txt"}
	if !reflect.DeepEqual(paths, want) {
		t.Errorf("paths = %v, want %v", paths, want)
	}
	if r := refs[5]; r.Sha256 != shaHex([]byte("zed")) || r.Size != 3 || r.Version != 1 || r.By != "human" || r.Updated == "" {
		t.Errorf("z.txt = %+v", r)
	}
}

func TestTrashFileMovesItWithItsVersions(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put("notes/a.md", "one")
	w.put("notes/a.md", "two")
	if err := w.s.trashFile(ctx, "p1", "notes/a.md", 2); err != nil {
		t.Fatal(err)
	}
	if got := w.paths(); !reflect.DeepEqual(got, []string{".trash/notes/a.md"}) {
		t.Fatalf("paths = %v", got)
	}
	if got := w.content(".trash/notes/a.md"); got != "two" {
		t.Errorf("content = %q", got)
	}
	vs, _ := w.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: "p1", Path: ".trash/notes/a.md"})
	if len(vs) != 1 {
		t.Errorf("versions that moved along = %d, want 1", len(vs))
	}
	ev := w.h.events[len(w.h.events)-1].GetFileChanged()
	if ev.Change != "deleted" || ev.OldPath != "notes/a.md" || ev.File.Path != ".trash/notes/a.md" || ev.File.DeletedMs == 0 {
		t.Errorf("event = %v", ev)
	}
}

func TestTrashFileRefusals(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put("a.txt", "one")
	w.put("a.txt", "two")
	wantCode(t, w.s.trashFile(ctx, "p1", "nope.txt", -1), "not_found")
	if err := w.s.trashFile(ctx, "p1", "a.txt", 1); !errors.Is(err, errFileConflict) {
		t.Errorf("a stale base: %v, want errFileConflict", err)
	}
	if !w.has("a.txt") {
		t.Error("a refused delete removed the file")
	}
}

func TestTrashFileReplacesAnOlderDeletedCopyAndDropsFromTrashForGood(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put("a.txt", "first life")
	if err := w.s.trashFile(ctx, "p1", "a.txt", -1); err != nil {
		t.Fatal(err)
	}
	w.put("a.txt", "second life")
	w.put("a.txt", "second life, edited")
	if err := w.s.trashFile(ctx, "p1", "a.txt", -1); err != nil {
		t.Fatal(err)
	}
	if got := w.content(".trash/a.txt"); got != "second life, edited" {
		t.Errorf("trash holds %q", got)
	}
	if n := w.blobCount(); n != 2 {
		t.Errorf("%d blobs, want 2: the deleted file and its earlier version", n)
	}
	if err := w.s.trashFile(ctx, "p1", ".trash/a.txt", -1); err != nil {
		t.Fatal(err)
	}
	if len(w.paths()) != 0 || w.blobCount() != 0 {
		t.Errorf("after emptying: paths %v, %d blobs", w.paths(), w.blobCount())
	}
	var n int
	if err := w.pool.QueryRow(ctx, `SELECT count(*) FROM project_file_versions`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d version rows left, %v", n, err)
	}
}
