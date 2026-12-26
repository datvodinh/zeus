//go:build integration

package db_test

import (
	"context"
	"maps"
	"strings"
	"testing"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// A thread at rest whose line an earlier version cut to the first piece of an answer says the answer's first line.
func TestALineThatWasCutIsWholeAgain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dsn := dbtest.New(t)
	if _, err := open(t, dsn).Exec(ctx, "CREATE SCHEMA second"); err != nil {
		t.Fatal(err)
	}
	if v, err := db.UpIn(dsn, "second", 67); err != nil || v != 67 {
		t.Fatalf("UpIn to 67 = %d, %v", v, err)
	}
	p := open(t, dsn+"&search_path=second")
	if _, err := p.Exec(ctx, "INSERT INTO projects (id, name) VALUES ('p', 'One')"); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("ề ", 100)
	want := map[string]string{}
	for id, th := range map[string]struct {
		line, want string
		works      bool
		pieces     []string // one that begins with "+" goes on with the one before it
	}{
		"cut":           {line: "Red is", want: "Red is **the** color.", pieces: []string{"You can", "+ go.", "\nRed is", "+ **the** ", "+\tcolor. \n\nThen", "+ more"}},
		"long":          {line: "ề", want: strings.Repeat("ề ", 69) + "ề…", pieces: []string{"ề", "+" + long[len("ề"):]}},
		"said again":    {line: "The", want: "The page is made.", pieces: []string{"The", "+ page", "=The page is made."}},
		"whole":         {line: "Done.", want: "Done.", pieces: []string{"Done.", "+\nAll of it."}},
		"works":         {line: "Red is", want: "Red is", works: true, pieces: []string{"Red is", "+ blue"}},
		"a step's name": {line: "Ran the tests", want: "Ran the tests", pieces: []string{"Red is", "+ blue"}},
		"said nothing":  {line: "Ran the tests", want: "Ran the tests"},
		"not begun":     {pieces: []string{"Red is", "+ blue"}},
	} {
		want[id] = th.want
		if _, err := p.Exec(ctx, "INSERT INTO threads (id, project_id, title, goal, state, in_turn, latest) VALUES ($1, 'p', '', '', 'working', $2, $3)", id, th.works, th.line); err != nil {
			t.Fatal(err)
		}
		of := ""
		for n, piece := range th.pieces {
			body := map[string]any{"text": strings.TrimLeft(piece, "+=")}
			switch piece[0] {
			case '+':
				body["append"] = true
			case '=':
			default:
				of = piece
			}
			if _, err := p.Exec(ctx, "INSERT INTO events (stream, seq, id, kind, body) VALUES ('thread:' || $1::text, $2, $3, 'agent_message', jsonb_build_object('agentMessage', $4::jsonb))", id, n+1, of, body); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v, err := db.UpIn(dsn, "second", 0); err != nil || v != newestRecords(t) {
		t.Fatalf("UpIn to the newest = %d, %v", v, err)
	}
	got := map[string]string{}
	rows, err := p.Query(ctx, "SELECT id, latest FROM threads")
	if err != nil {
		t.Fatal(err)
	}
	var id, line string
	for rows.Next() {
		if err := rows.Scan(&id, &line); err != nil {
			t.Fatal(err)
		}
		got[id] = line
	}
	if err := rows.Err(); err != nil || !maps.Equal(got, want) {
		t.Errorf("%v\n got %q\nwant %q", err, got, want)
	}
}
