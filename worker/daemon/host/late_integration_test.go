//go:build integration

package host

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/project/carry"
	"example.com/app/project/late"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// copyHere is the copy of project a computer whose records are s gives its standby, blobs included.
func copyHere(t *testing.T, s *Service, project string) []*pb.HostFrame {
	t.Helper()
	head, _ := json.Marshal(tunnel.CopyBegin{Project: project})
	out := []*pb.HostFrame{{Kind: tunnel.KindCopyHead, Body: head}}
	err := pgx.BeginFunc(t.Context(), s.pool, func(tx pgx.Tx) error {
		if err := carry.Export(t.Context(), tx, project, func(table string, rows []byte) error {
			out = append(out, &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: table, Body: rows})
			return nil
		}); err != nil {
			return err
		}
		names, err := carry.Blobs(t.Context(), tx, project, s.blobs)
		for _, n := range names {
			var b bytes.Buffer
			if err := s.blobs.Get(project, n, &b); err != nil {
				return err
			}
			out = append(out, &pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: n, Body: b.Bytes()}, &pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: n})
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func ask(t *testing.T, s *Service, kind string, body any) []byte {
	t.Helper()
	b, ok := body.([]byte)
	if !ok {
		b, _ = json.Marshal(body)
	}
	out, err := s.serve(t.Context(), &pb.HostFrame{Kind: kind, Body: b})
	if err != nil {
		t.Fatalf("%s: %v", kind, err)
	}
	return out
}

// carryReport does what the broker does with a report: from builds it against to's take, to keeps it.
func carryReport(t *testing.T, from, to *Service, project string) (tunnel.LateSummary, string) {
	t.Helper()
	heads := ask(t, to, tunnel.KindLateHeads, tunnel.LateHeads{Project: project, From: "mac_a"})
	var took late.Took
	if err := json.Unmarshal(heads, &took); err != nil {
		t.Fatal(err)
	}
	var sum tunnel.LateSummary
	if err := json.Unmarshal(ask(t, from, tunnel.KindLateOutBegin, tunnel.LateOut{Project: project, FromName: "linux-01", Took: heads}), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Empty {
		return sum, ""
	}
	have := ask(t, to, tunnel.KindLateBegin, tunnel.LateBegin{Project: project, From: "mac_a", FromName: "linux-01", TakenMs: took.TakenMs})
	if string(have) == "have" {
		return sum, "have"
	}
	for {
		body := ask(t, from, tunnel.KindLateOutNext, []byte(project))
		if len(body) == 0 {
			break
		}
		ask(t, to, tunnel.KindLatePiece, body)
	}
	ask(t, to, tunnel.KindLateCommit, []byte(project))
	return sum, "kept"
}

// A project is copied from mac_a to its standby, mac_a writes more (a chat line, a memory entry, a file), and the
// standby takes the copy over. Back, mac_a sets its rows aside, and its report becomes one thread on the standby,
// also when the answer to the commit is lost and the broker sends the report again.
func TestTheLateReportArrivesOnce(t *testing.T) {
	t.Parallel()
	a, b := records(t), records(t)
	ctx := t.Context()
	p := project{id: "p1", threads: []string{"Fix the build"}, chat: []string{"hello"}, memory: []string{"known before"}}
	// The seed writes mac_a itself.
	if _, err := a.pool.Exec(ctx, `DELETE FROM machines WHERE id = 'mac_a'`); err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error { return p.seed(ctx, tx) }); err != nil {
		t.Fatal(err)
	}
	keepAt(t, b, p.id, b.schema, copyHere(t, a, p.id))
	if _, err := a.elog().Append(ctx, "chat:p1", said("Ada", "The harbor word is marzipan")); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(ctx, `INSERT INTO memory_entries (id, project_id, kind, subject, body, actor, trust) VALUES ('m9', 'p1', 'fact', 'harbor word', 'marzipan', 'coordinator', 'coordinator')`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.blobs.Put("p1", "pf-late", strings.NewReader("written late"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(ctx, `INSERT INTO project_files (project_id, path, blob, sha256, size, actor) VALUES ('p1', 'notes/late.md', 'pf-late', 'x', 12, 'coordinator')`); err != nil {
		t.Fatal(err)
	}
	if err := takeCopy(t, b, p.id); err != nil {
		t.Fatal(err)
	}
	ask(t, a, tunnel.KindCopyAside, []byte(p.id))
	if !a.blobs.Has("pf-late") {
		t.Fatal("the late file's blob went with the aside (spike S4)")
	}

	sum, got := carryReport(t, a, b, p.id)
	if sum.Empty || sum.Files != 1 || got != "kept" {
		t.Fatalf("the report: %+v, %s", sum, got)
	}
	// The answer to the commit was lost: the broker sends the report again on its next pass.
	if _, again := carryReport(t, a, b, p.id); again != "have" {
		t.Fatalf("a report sent again is %q, not dropped", again)
	}
	ask(t, a, tunnel.KindLateOutEnd, []byte(p.id))

	var title, state, goal string
	var threads int
	if err := b.pool.QueryRow(ctx, `SELECT count(*) OVER (), title, state, goal FROM threads WHERE project_id = 'p1' AND title LIKE 'Work from%'`).Scan(&threads, &title, &state, &goal); err != nil {
		t.Fatal(err)
	}
	if threads != 1 || title != "Work from linux-01 after the takeover" || state != "review_ready" {
		t.Fatalf("%d threads, %q %q", threads, title, state)
	}
	var report, file string
	for path, into := range map[string]*string{late.ReportName: &report, late.FilesDir + "notes/late.md": &file} {
		var blob string
		if err := b.pool.QueryRow(ctx, `SELECT blob FROM project_files WHERE project_id = 'p1' AND path LIKE 'late/linux-01 %/'||$1`, path).Scan(&blob); err != nil {
			t.Fatalf("%s is not among the project's files: %v", path, err)
		}
		var buf bytes.Buffer
		if err := b.blobs.Get("p1", blob, &buf); err != nil {
			t.Fatal(err)
		}
		*into = buf.String()
	}
	if !strings.Contains(report, "The harbor word is marzipan") || !strings.Contains(report, `"harbor word"`) || strings.Contains(report, "known before") || file != "written late" {
		t.Fatalf("the report:\n%s\nthe file: %q", report, file)
	}
	if !strings.Contains(goal, "late-records.md") || !strings.Contains(goal, "files/notes/late.md") {
		t.Fatalf("the brief does not name the files: %s", goal)
	}
	var wakes int
	if err := b.pool.QueryRow(ctx, `SELECT count(*) FROM wakes WHERE project_id = 'p1' AND kind = 'late.records'`).Scan(&wakes); err != nil || wakes != 1 {
		t.Fatalf("%d late.records wakes: %v", wakes, err)
	}
	var line bool
	if err := b.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM events WHERE stream = 'chat:p1' AND body->'quietLine'->>'text' = $1)`,
		"linux-01 had work from after the takeover: Work from linux-01 after the takeover").Scan(&line); err != nil {
		t.Fatal(err)
	}
	if !line {
		t.Fatal("no line in the chat")
	}
	if body := ask(t, a, tunnel.KindLateList, []byte{}); string(body) != "[]" {
		t.Fatalf("the aside file stays after the report arrived: %s", body)
	}
}

// A report for a take the computer did not make is refused, and a piece with no report on its way too.
func TestALateReportForAnotherTakeIsRefused(t *testing.T) {
	t.Parallel()
	b := records(t)
	body, _ := json.Marshal(tunnel.LateBegin{Project: "p1", From: "mac_a", FromName: "linux-01", TakenMs: 1})
	_, err := b.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindLateBegin, Body: body})
	wantCode(t, err, "not_found")
	piece, _ := proto.Marshal(&pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: late.ReportName})
	_, err = b.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindLatePiece, Body: piece})
	wantCode(t, err, "failed_precondition")
	_, err = b.serve(t.Context(), frame(tunnel.KindLateHeads, `{"project":"p1","from":"mac_a"}`))
	wantCode(t, err, "not_found")
}
