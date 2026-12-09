package memory

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
)

func TestSlugIsTheSubjectThenTheIdsTail(t *testing.T) {
	t.Parallel()
	cases := []struct{ subject, id, want string }{
		{"Deploy: prod!", "mem_abcdef123456", "deploy-prod-123456"},
		{"deploy", "m1", "deploy-m1"},
		{"???", "mem_abcdef123456", "123456"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := slug(c.subject, c.id); got != c.want {
			t.Errorf("slug(%q, %q) = %q, want %q", c.subject, c.id, got, c.want)
		}
	}
	if a, b := slug("deploy", "mem_aaaaaa111111"), slug("deploy", "mem_aaaaaa222222"); a == b {
		t.Errorf("two entries on one subject share the file name %q", a)
	}
}

func TestFilePathIsUnderTheKindsFolder(t *testing.T) {
	t.Parallel()
	got := filePath(store.MemoryEntry{ID: "mem_abcdef123456", Kind: "decision", Subject: "Use Postgres"})
	if want := Folder + "decision/use-postgres-123456.md"; got != want {
		t.Errorf("filePath = %q, want %q", got, want)
	}
}

func TestRenderThenParseKeepsAnEntry(t *testing.T) {
	t.Parallel()
	when := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	cases := []store.MemoryEntry{
		{ID: "mem_abcdef123456", Kind: "fact", Subject: "deploy", Body: "Deploys go out on Friday.", Actor: "coordinator"},
		{
			ID: "mem_abcdef654321", Kind: "commitment", Subject: `say "hi": to #all`, Body: "Line one.\n\nLine three: with a colon.\n--- not a rule",
			Pinned: true, Env: "prod", ExpiresAt: ts(when.Add(48 * time.Hour)), DueAt: ts(when), Actor: "human", ThreadID: "thr_1", Cite: `she said "ok"`,
		},
		{ID: "mem_abcdef000001", Kind: "lesson", Subject: "ünïcödé", Body: "Tabs\tand accents é stay.", Actor: "thread"},
	}
	for _, e := range cases {
		t.Run(e.Subject, func(t *testing.T) {
			t.Parallel()
			f, err := parse(filePath(e), render(e))
			if err != nil {
				t.Fatalf("parse(render): %v\n%s", err, render(e))
			}
			if f.id != e.ID || f.kind != e.Kind || f.subject != e.Subject || f.env != e.Env || f.text != e.Body || f.pinned != e.Pinned {
				t.Errorf("round trip changed the entry: %+v", f)
			}
			if f.due.Valid != e.DueAt.Valid || !f.due.Time.Equal(e.DueAt.Time) || f.expires.Valid != e.ExpiresAt.Valid || !f.expires.Time.Equal(e.ExpiresAt.Time) {
				t.Errorf("due = %v, expires = %v, want %v, %v", f.due, f.expires, e.DueAt, e.ExpiresAt)
			}
		})
	}
}

func TestRenderLeavesOutEmptyFieldsAndTrimsTheText(t *testing.T) {
	t.Parallel()
	got := string(render(store.MemoryEntry{ID: "mem_1", Kind: "fact", Subject: "deploy", Body: "\n  Ship.  \n\n", Actor: "coordinator"}))
	want := "---\nid: mem_1\nkind: fact\nsubject: \"deploy\"\nby: coordinator\n---\n\nShip.\n"
	if got != want {
		t.Errorf("render =\n%q\nwant\n%q", got, want)
	}
}

func TestParseAFileWithoutFrontMatterIsAllText(t *testing.T) {
	t.Parallel()
	f, err := parse(Folder+"pointer/where-logs-live.md", []byte("  Logs are in /var/log/app.\r\nRotate weekly.\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if f.kind != "pointer" || f.subject != "where-logs-live" || f.id != "" || f.text != "Logs are in /var/log/app.\nRotate weekly." {
		t.Errorf("parsed = %+v", f)
	}
}

func TestParseTheFolderIsTheKindWhateverTheFileSays(t *testing.T) {
	t.Parallel()
	f, err := parse(Folder+"decision/x.md", []byte("---\nkind: rule\nid: mem_1\nunknown: field\nno colon here\npinned: yes\n---\nUse Postgres.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if f.kind != "decision" || f.id != "mem_1" || f.pinned || f.subject != "x" {
		t.Errorf("parsed = %+v", f)
	}
}

func TestParseRefusals(t *testing.T) {
	t.Parallel()
	token := "ghp_" + strings.Repeat("a", 20)
	cases := []struct{ name, path, body, want string }{
		{"front matter never closed", Folder + "fact/a.md", "---\nid: mem_1\nsubject: a\n\nText.\n", "no closing ---"},
		{"front matter cut mid-line", Folder + "fact/a.md", "---\nid: mem", "no closing ---"},
		{"only the opening", Folder + "fact/a.md", "---\n", "no closing ---"},
		{"a folder that is no kind", Folder + "notes/a.md", "Text.", "not a kind of memory"},
		{"a file right under the folder", Folder + "a.md", "Text.", "not a kind of memory"},
		{"no folder at all", "a.md", "Text.", "not a kind of memory"},
		{"empty", Folder + "fact/a.md", "", "empty"},
		{"only spaces", Folder + "fact/a.md", " \n\t\n", "empty"},
		{"front matter and no text", Folder + "fact/a.md", "---\nid: mem_1\n---\n\n", "empty"},
		{"a secret in the text", Folder + "fact/a.md", "The token is " + token, "secret"},
		{"a due date that is no date", Folder + "commitment/a.md", "---\ndue: friday\n---\nShip.", "due"},
		{"an expiry that is no date", Folder + "fact/a.md", "---\nexpires: 2026-03-01\n---\nShip.", "expires"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := parse(c.path, []byte(c.body))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to say %q", err, c.want)
			}
		})
	}
}

func TestParseAHugeFileIsReadWithoutPanic(t *testing.T) {
	t.Parallel()
	var head strings.Builder
	head.WriteString("---\n")
	for range 50000 {
		head.WriteString("unknown: value: with: colons\n")
	}
	head.WriteString("id: mem_big\n---\n")
	text := strings.Repeat("word ", 400000)
	f, err := parse(Folder+"fact/big.md", []byte(head.String()+text))
	if err != nil {
		t.Fatal(err)
	}
	if f.id != "mem_big" || len(f.text) != len(text)-1 {
		t.Errorf("id = %q, text = %d bytes", f.id, len(f.text))
	}
	if _, err := parse(Folder+"fact/bin.md", []byte{0xff, 0xfe, 0x00, '-', '-', '-', '\n'}); err != nil {
		t.Errorf("bytes that are not text were refused: %v", err)
	}
}

func TestMemoryGoneSaysWhyAnEntrysFileGoes(t *testing.T) {
	t.Parallel()
	cases := map[string]string{"active": "moved or expired", "superseded": "superseded", "retired": "retired", "done": "done"}
	for status, want := range cases {
		if got := memoryGone(store.MemoryEntry{Status: status}); got != want {
			t.Errorf("memoryGone(%s) = %q, want %q", status, got, want)
		}
	}
}

func TestWithoutAStateWriterSyncDoesNothing(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	// With no state writer there is nothing to bring together: the store (nil here) is never asked.
	s.Sync(context.Background(), "p1")
	s.syncAt(context.Background(), "p1", false)
}
